package scheduler

import (
	"context"
	"fmt"
	"os/exec"
	"runtime"
	"strings"
	"time"

	"zoom-scheduler/internal/config"
	"zoom-scheduler/internal/logger"
	"zoom-scheduler/internal/zoom"
)

// Import specific types we need
type RequestQueue struct {
	ID          string    `bson:"_id,omitempty" json:"_id,omitempty"`
	RequestType string    `bson:"requestType" json:"requestType"`
	Status      string    `bson:"status" json:"status"`
	CreatedAt   time.Time `bson:"createdAt" json:"createdAt"`
}

// MongoClient interface for dependency injection
type MongoClient interface {
	GetPendingRequests() ([]RequestQueue, error)
	UpdateRequestStatus(requestID, status, errorMsg string) error
	RemoveCompletedRequest(requestID string) error
}

// Manager handles the scheduling logic
type Manager struct {
	config      config.Config
	ticker      *time.Ticker
	ctx         context.Context
	cancel      context.CancelFunc
	statusChan  chan string
	zoomClient  *zoom.Client
	mongoClient MongoClient
}

// NewManager creates a new scheduler manager
func NewManager(cfg config.Config, statusChan chan string) *Manager {
	var zoomClient *zoom.Client
	if cfg.ZoomAPI.Enabled && cfg.ZoomAPI.ClientID != "" && cfg.ZoomAPI.ClientSecret != "" && cfg.ZoomAPI.AccountID != "" {
		zoomClient = zoom.NewClient(cfg.ZoomAPI.ClientID, cfg.ZoomAPI.ClientSecret, cfg.ZoomAPI.AccountID)

		// Load saved tokens if available
		if cfg.ZoomAPI.OAuthTokens != nil {
			zoomClient.LoadTokens(cfg.ZoomAPI.OAuthTokens)
		}

		// Initialize OAuth tokens
		if err := zoomClient.GetAccessToken(); err != nil {
			logger.Verbose("Failed to get Zoom OAuth token: %v", err)
		} else {
			logger.Verbose("Zoom OAuth client initialized successfully")
		}
	}

	return &Manager{
		config:     cfg,
		statusChan: statusChan,
		zoomClient: zoomClient,
	}
}

// NewManagerWithMongoDB creates a new scheduler manager with MongoDB support for request queue
func NewManagerWithMongoDB(cfg config.Config, statusChan chan string, mongoClient MongoClient) *Manager {
	manager := NewManager(cfg, statusChan)
	manager.mongoClient = mongoClient
	return manager
}

// Start begins the scheduling process
func (sm *Manager) Start() {
	logger.Verbose("Starting scheduler with mongoClient nil: %v", sm.mongoClient == nil)
	sm.ctx, sm.cancel = context.WithCancel(context.Background())
	sm.ticker = time.NewTicker(30 * time.Second) // Check every 30 seconds

	go func() {
		logger.Verbose("Scheduler goroutine started - will check every 30 seconds")
		for {
			select {
			case <-sm.ctx.Done():
				logger.Verbose("Scheduler context done - stopping")
				return
			case <-sm.ticker.C:
				logger.Verbose("Scheduler tick - checking schedule and request queue")
				sm.checkSchedule()
				sm.processRequestQueue()
			}
		}
	}()

	logger.Verbose("Scheduler start method completed")
}

// Stop halts the scheduling process
func (sm *Manager) Stop() {
	if sm.cancel != nil {
		sm.cancel()
	}
	if sm.ticker != nil {
		sm.ticker.Stop()
	}
	sm.statusChan <- "Scheduler stopped"
}

// UpdateConfig updates the configuration and reinitializes Zoom client if needed
func (sm *Manager) UpdateConfig(cfg config.Config) {
	sm.config = cfg

	// Reinitialize Zoom client if API configuration changed
	if cfg.ZoomAPI.Enabled && cfg.ZoomAPI.ClientID != "" && cfg.ZoomAPI.ClientSecret != "" && cfg.ZoomAPI.AccountID != "" {
		sm.zoomClient = zoom.NewClient(cfg.ZoomAPI.ClientID, cfg.ZoomAPI.ClientSecret, cfg.ZoomAPI.AccountID)

		// Load saved tokens if available
		if cfg.ZoomAPI.OAuthTokens != nil {
			sm.zoomClient.LoadTokens(cfg.ZoomAPI.OAuthTokens)
		}

		// Initialize OAuth tokens
		if err := sm.zoomClient.GetAccessToken(); err != nil {
			logger.Verbose("Failed to get Zoom OAuth token: %v", err)
		}
	} else {
		sm.zoomClient = nil
	}
}

// GetConfig returns the current configuration
func (sm *Manager) GetConfig() config.Config {
	return sm.config
}

// checkSchedule checks if it's time for any class with smart meeting detection
func (sm *Manager) checkSchedule() {
	now := time.Now()
	currentDay := now.Weekday().String()
	currentTime := now.Format("15:04")

	for _, class := range sm.config.Classes {
		if !class.IsEnabled {
			continue
		}

		if class.Day == currentDay {
			classTime, err := time.Parse("15:04", class.Time)
			if err != nil {
				continue
			}

			nowTime, err := time.Parse("15:04", currentTime)
			if err != nil {
				continue
			}

			// Check if it's time for class (within 1 minute window)
			diff := nowTime.Sub(classTime)
			if diff >= 0 && diff < time.Minute {
				sm.handleClassTime(class)
			}
		}
	}
}

// handleClassTime handles class scheduling with smart meeting detection and enhanced logging
func (sm *Manager) handleClassTime(class config.ClassSchedule) {
	logger.Verbose("[!] Class time triggered: %s at %s", class.Subject, class.Time)

	// If Zoom API is not enabled, use the old behavior
	if !sm.config.ZoomAPI.Enabled || sm.zoomClient == nil {
		logger.Verbose("[!] Zoom API disabled or not available, opening class immediately")
		sm.openClassLinkWithLogging(class, "immediate - no API")
		return
	}

	// Check if currently in a meeting using Zoom API
	logger.Verbose("[-] Checking meeting status before joining %s...", class.Subject)
	sm.statusChan <- fmt.Sprintf("[-] Checking meeting status for %s...", class.Subject)

	inMeeting, err := sm.checkIfInMeetingWithLogging()
	if err != nil {
		logger.Verbose("[x] Error checking meeting status for %s: %v", class.Subject, err)
		sm.statusChan <- fmt.Sprintf("[x] API error for %s: %v", class.Subject, err)
		// Fallback to old behavior if API fails
		logger.Verbose("[!] Falling back to immediate join due to API error")
		sm.openClassLinkWithLogging(class, "immediate - API failed")
		return
	}

	if !inMeeting {
		// Not in a meeting, join the new class immediately
		logger.Verbose("[+] User is free, joining %s immediately", class.Subject)
		sm.openClassLinkWithLogging(class, "immediate - user free")
	} else {
		// Currently in a meeting, start delayed join process
		logger.Verbose("[>] User is in a meeting, starting delayed join process for %s", class.Subject)
		sm.statusChan <- fmt.Sprintf("[>] In meeting, will monitor and retry %s every 2min", class.Subject)

		go sm.delayedClassJoin(class, 2*time.Minute)
	}
}

// delayedClassJoin continuously waits and checks if user is still in meeting, then joins when free
func (sm *Manager) delayedClassJoin(class config.ClassSchedule, initialDelay time.Duration) {
	logger.Verbose("[-] Starting delayed join process for %s with %v initial delay", class.Subject, initialDelay)

	// Wait for initial delay
	time.Sleep(initialDelay)

	attemptCount := 1
	maxAttempts := 15 // Maximum 30 minutes of waiting (15 attempts * 2 minutes)

	for attemptCount <= maxAttempts {
		logger.Verbose("[>] Delayed join attempt #%d for %s", attemptCount, class.Subject)

		// Check if still in a meeting
		inMeeting, err := sm.checkIfInMeetingWithLogging()
		if err != nil {
			logger.Verbose("[x] Error checking meeting status on attempt #%d: %v", attemptCount, err)
			sm.statusChan <- fmt.Sprintf("[!] API error on attempt #%d for %s", attemptCount, class.Subject)

			// If we can't check meeting status and it's been a while, join anyway
			if attemptCount >= 5 {
				logger.Verbose("[!] API errors persist, joining %s anyway after %d attempts", class.Subject, attemptCount)
				sm.openClassLinkWithLogging(class, fmt.Sprintf("forced after %d attempts (API errors)", attemptCount))
				return
			}
		} else if !inMeeting {
			// No longer in meeting, join the new class
			logger.Verbose("[+] User is now free from meeting, joining %s after %d attempts", class.Subject, attemptCount)
			sm.openClassLinkWithLogging(class, fmt.Sprintf("delayed after %d attempts", attemptCount))
			return
		} else {
			// Still in meeting, log and wait more
			logger.Verbose("[.] Still in meeting on attempt #%d, will retry in 2 minutes for %s", attemptCount, class.Subject)
			sm.statusChan <- fmt.Sprintf("[.] Still busy, retry #%d in 2min for %s", attemptCount, class.Subject)
		}

		// Check if we've reached max attempts
		if attemptCount >= maxAttempts {
			logger.Verbose("[t] Reached maximum waiting time for %s (%d attempts), joining anyway", class.Subject, attemptCount)
			sm.openClassLinkWithLogging(class, fmt.Sprintf("forced after max attempts (%d)", attemptCount))
			return
		}

		// Wait 2 minutes before next attempt
		logger.Verbose("[t] Waiting 2 minutes before attempt #%d for %s", attemptCount+1, class.Subject)
		time.Sleep(2 * time.Minute)
		attemptCount++
	}
}

// checkIfInMeeting checks if the user is currently in a Zoom meeting using OAuth
func (sm *Manager) checkIfInMeeting() (bool, error) {
	if sm.zoomClient == nil {
		return false, fmt.Errorf("zoom client not initialized")
	}

	inMeeting, err := sm.zoomClient.IsUserInMeeting()
	if err != nil {
		return false, fmt.Errorf("failed to check meeting status: %w", err)
	}

	if inMeeting {
		logger.Verbose("Currently in a Zoom meeting")
	}

	return inMeeting, nil
}

// checkIfInMeetingWithLogging checks meeting status with enhanced logging
func (sm *Manager) checkIfInMeetingWithLogging() (bool, error) {
	if sm.zoomClient == nil {
		logger.Verbose("[x] Zoom API: Client not initialized")
		return false, fmt.Errorf("zoom client not initialized")
	}

	logger.Verbose("[-] Zoom API: Checking current meeting status...")

	inMeeting, err := sm.zoomClient.IsUserInMeeting()
	if err != nil {
		logger.Verbose("[x] Zoom API: Failed to check meeting status: %v", err)
		logger.Verbose("[!] Zoom API: Assuming user is not in a meeting due to API error")
		// Instead of failing, assume user is not in meeting when API fails
		return false, nil
	}

	if inMeeting {
		logger.Verbose("[>] Zoom API: User is currently in a meeting")
	} else {
		logger.Verbose("[+] Zoom API: User is not in a meeting")
	}

	return inMeeting, nil
}

// openClassLinkWithLogging opens a class link with enhanced logging
func (sm *Manager) openClassLinkWithLogging(class config.ClassSchedule, reason string) {
	logger.Verbose("[>] Opening class: %s (%s)", class.Subject, reason)

	link := class.Link
	if link == "" {
		// Use quantum link if subject contains "quantum" (case insensitive)
		if strings.Contains(strings.ToLower(class.Subject), "quantum") {
			link = sm.config.QuantumLink
			logger.Verbose("[-] Using quantum link for %s: %s", class.Subject, link)
		} else {
			link = sm.config.DefaultLink
			logger.Verbose("[-] Using default link for %s: %s", class.Subject, link)
		}
	} else {
		logger.Verbose("[-] Using class-specific link for %s: %s", class.Subject, link)
	}

	if link == "" {
		logger.Verbose("[x] No link configured for class: %s", class.Subject)
		sm.statusChan <- fmt.Sprintf("[x] No link configured for %s", class.Subject)
		return
	}

	openURL(link)
	logger.Verbose("[+] Successfully opened class: %s at %s (%s)", class.Subject, class.Time, reason)
	sm.statusChan <- fmt.Sprintf("[+] Opened: %s (%s)", class.Subject, reason)
}

// CheckCurrentClass returns the currently active class if any
func (sm *Manager) CheckCurrentClass() *config.ClassSchedule {
	now := time.Now()
	currentDay := now.Weekday().String()
	currentTime := now.Format("15:04")

	for _, class := range sm.config.Classes {
		if !class.IsEnabled {
			continue
		}

		if class.Day == currentDay {
			classTime, err := time.Parse("15:04", class.Time)
			if err != nil {
				continue
			}

			nowTime, err := time.Parse("15:04", currentTime)
			if err != nil {
				continue
			}

			// Calculate duration based on whether it's a lab session
			duration := 60 * time.Minute // Default 1 hour
			if strings.Contains(strings.ToLower(class.Subject), "lab") && strings.Contains(class.Subject, "2 hrs") {
				duration = 120 * time.Minute // 2 hours for lab sessions
			}

			// Check if class is currently in session
			diff := nowTime.Sub(classTime)
			if diff >= 0 && diff < duration {
				return &class
			}
		}
	}
	return nil
}

// JoinCurrentClass joins the current class if one is in session
func (sm *Manager) JoinCurrentClass() {
	currentClass := sm.CheckCurrentClass()
	if currentClass != nil {
		sm.openClassLink(*currentClass)
		sm.statusChan <- fmt.Sprintf("Joined current class: %s", currentClass.Subject)
		logger.Verbose("Automatically joined current class: %s (started at %s)", currentClass.Subject, currentClass.Time)
	} else {
		sm.statusChan <- "No current class in session"
		logger.Verbose("No current class found - scheduler will wait for next class")
	}
}

// openClassLink opens the appropriate link for a class
func (sm *Manager) openClassLink(class config.ClassSchedule) {
	link := class.Link
	if link == "" {
		// Use quantum link if subject contains "quantum" (case insensitive)
		if strings.Contains(strings.ToLower(class.Subject), "quantum") {
			link = sm.config.QuantumLink
		} else {
			link = sm.config.DefaultLink
		}
	}

	if link == "" {
		logger.Verbose("No link configured for class: %s", class.Subject)
		return
	}

	openURL(link)
	logger.Verbose("Opened class: %s at %s", class.Subject, class.Time)
}

// openURL opens a URL using the system's default handler
func openURL(url string) {
	var cmd string
	var args []string

	switch runtime.GOOS {
	case "windows":
		cmd = "rundll32"
		args = []string{"url.dll,FileProtocolHandler", url}
	case "darwin":
		cmd = "open"
		args = []string{url}
	default: // "linux", "freebsd", "openbsd", "netbsd"
		cmd = "xdg-open"
		args = []string{url}
	}

	exec.Command(cmd, args...).Start()
}

// ShowUpcomingClasses displays the upcoming classes for the next 7 days
func (sm *Manager) ShowUpcomingClasses() {
	now := time.Now()
	fmt.Println("\n=== UPCOMING CLASSES ===")

	for i := 0; i < 7; i++ {
		checkDay := now.AddDate(0, 0, i)
		dayName := checkDay.Weekday().String()

		var todaysClasses []config.ClassSchedule
		for _, class := range sm.config.Classes {
			if class.Day == dayName && class.IsEnabled {
				todaysClasses = append(todaysClasses, class)
			}
		}

		if len(todaysClasses) > 0 {
			fmt.Printf("\n%s (%s):\n", dayName, checkDay.Format("Jan 2"))
			for _, class := range todaysClasses {
				fmt.Printf("  %s - %s\n", class.Time, class.Subject)
			}
		}
	}
	fmt.Println("\n========================")
}

// CloseAllZoomWindows closes all running Zoom windows/processes
func (sm *Manager) CloseAllZoomWindows() {
	logger.Verbose("Closing all Zoom windows...")
	sm.statusChan <- "Closing all Zoom windows..."

	// Use the enhanced logging version for consistency
	success := sm.CloseAllZoomWindowsWithLogging()
	
	if success {
		sm.statusChan <- "All Zoom windows closed successfully"
	} else {
		sm.statusChan <- "Zoom window closure completed with warnings"
	}
}

// CloseAllZoomWindowsWithLogging closes all running Zoom windows/processes with enhanced logging
func (sm *Manager) CloseAllZoomWindowsWithLogging() bool {
	logger.Verbose("[x] Initiating Zoom window closure process...")
	sm.statusChan <- "[x] Closing all Zoom windows..."

	// Check if in meeting before closing
	if sm.config.ZoomAPI.Enabled && sm.zoomClient != nil {
		if inMeeting, err := sm.checkIfInMeetingWithLogging(); err == nil && inMeeting {
			logger.Verbose("[!] User is currently in a meeting - proceeding with forced closure")
			sm.statusChan <- "[!] Forcing close (user in meeting)"
		}
	}

	logger.Verbose("[-] Operating System: %s", runtime.GOOS)

	var success bool
	switch runtime.GOOS {
	case "windows":
		logger.Verbose("[-] Executing Windows Zoom closure commands...")
		success = sm.closeZoomWindowsWithLogging()
	case "darwin":
		logger.Verbose("[-] Executing macOS Zoom closure commands...")
		success = sm.closeZoomWindowsMacWithLogging()
	default: // Linux and other Unix-like systems
		logger.Verbose("[-] Executing Linux Zoom closure commands...")
		success = sm.closeZoomWindowsLinuxWithLogging()
	}

	if success {
		logger.Verbose("[+] Zoom window closure process completed")
		sm.statusChan <- "[+] Zoom closure completed"
	} else {
		logger.Verbose("[x] Zoom window closure process failed")
		sm.statusChan <- "[x] Zoom closure failed"
	}

	return success
}

// closeZoomWindows closes Zoom on Windows
func (sm *Manager) closeZoomWindows() {
	// Close Zoom application
	exec.Command("taskkill", "/F", "/IM", "Zoom.exe").Run()
	exec.Command("taskkill", "/F", "/IM", "ZoomLauncher.exe").Run()

	// Also try to close any browser-based Zoom sessions
	exec.Command("taskkill", "/F", "/IM", "chrome.exe", "/FI", "WINDOWTITLE eq Zoom*").Run()
	exec.Command("taskkill", "/F", "/IM", "firefox.exe", "/FI", "WINDOWTITLE eq Zoom*").Run()
}

// closeZoomWindowsWithLogging closes Zoom on Windows with logging
func (sm *Manager) closeZoomWindowsWithLogging() bool {
	success := true
	logger.Verbose("[-] Terminating Zoom.exe processes...")
	if err := exec.Command("taskkill", "/F", "/IM", "Zoom.exe").Run(); err != nil {
		logger.Verbose("[!] Warning: Failed to kill Zoom.exe: %v", err)
		success = false
	} else {
		logger.Verbose("[+] Zoom.exe terminated")
	}

	logger.Verbose("[-] Terminating ZoomLauncher.exe processes...")
	if err := exec.Command("taskkill", "/F", "/IM", "ZoomLauncher.exe").Run(); err != nil {
		logger.Verbose("[!] Warning: Failed to kill ZoomLauncher.exe: %v", err)
		success = false
	} else {
		logger.Verbose("[+] ZoomLauncher.exe terminated")
	}

	logger.Verbose("[-] Closing browser-based Zoom sessions...")
	exec.Command("taskkill", "/F", "/IM", "chrome.exe", "/FI", "WINDOWTITLE eq Zoom*").Run()
	exec.Command("taskkill", "/F", "/IM", "firefox.exe", "/FI", "WINDOWTITLE eq Zoom*").Run()
	logger.Verbose("[+] Browser Zoom sessions cleanup completed")
	
	return success
}

// closeZoomWindowsMac closes Zoom on macOS
func (sm *Manager) closeZoomWindowsMac() {
	// Close Zoom application
	exec.Command("pkill", "-f", "zoom.us").Run()
	exec.Command("pkill", "-f", "ZoomLauncher").Run()

	// Close via AppleScript (graceful close)
	exec.Command("osascript", "-e", "tell application \"zoom.us\" to quit").Run()
}

// closeZoomWindowsMacWithLogging closes Zoom on macOS with logging
func (sm *Manager) closeZoomWindowsMacWithLogging() bool {
	success := true
	logger.Verbose("[-] Terminating zoom.us processes...")
	if err := exec.Command("pkill", "-f", "zoom.us").Run(); err != nil {
		logger.Verbose("[!] Warning: pkill zoom.us failed: %v", err)
		success = false
	} else {
		logger.Verbose("[+] zoom.us processes terminated")
	}

	logger.Verbose("[-] Terminating ZoomLauncher processes...")
	if err := exec.Command("pkill", "-f", "ZoomLauncher").Run(); err != nil {
		logger.Verbose("[!] Warning: pkill ZoomLauncher failed: %v", err)
		success = false
	} else {
		logger.Verbose("[+] ZoomLauncher processes terminated")
	}

	logger.Verbose("[-] Attempting graceful quit via AppleScript...")
	if err := exec.Command("osascript", "-e", "tell application \"zoom.us\" to quit").Run(); err != nil {
		logger.Verbose("[!] Warning: AppleScript quit failed: %v", err)
		success = false
	} else {
		logger.Verbose("[+] Graceful quit via AppleScript completed")
	}
	
	return success
}

// closeZoomWindowsLinux closes Zoom on Linux
func (sm *Manager) closeZoomWindowsLinux() {
	// Close Zoom application processes
	exec.Command("pkill", "-f", "zoom").Run()
	exec.Command("pkill", "-f", "Zoom").Run()
	exec.Command("killall", "zoom").Run()
	exec.Command("killall", "Zoom").Run()

	// Close browser-based Zoom sessions
	exec.Command("pkill", "-f", "chrome.*zoom").Run()
	exec.Command("pkill", "-f", "firefox.*zoom").Run()

	// Also try to close any Zoom-related windows using wmctrl if available
	exec.Command("wmctrl", "-c", "Zoom").Run()
	exec.Command("wmctrl", "-c", "Zoom Meeting").Run()
}

// closeZoomWindowsLinuxWithLogging closes Zoom on Linux with logging - improved version
func (sm *Manager) closeZoomWindowsLinuxWithLogging() bool {
	logger.Verbose("[-] Starting comprehensive Zoom process termination...")
	
	// First, find all Zoom-related processes using pgrep for more accurate detection
	zoomProcesses := []string{"zoom", "ZoomLauncher", "zoom_helper", "CptHost"}
	foundAny := false
	
	for _, procName := range zoomProcesses {
		// Check if process exists first
		output, err := exec.Command("pgrep", "-f", procName).Output()
		if err == nil && len(output) > 0 {
			foundAny = true
			pids := strings.TrimSpace(string(output))
			logger.Verbose("[-] Found %s processes with PIDs: %s", procName, pids)
			
			// Kill each PID
			for _, pid := range strings.Split(pids, "\n") {
				pid = strings.TrimSpace(pid)
				if pid != "" {
					logger.Verbose("[-] Terminating PID %s (%s)...", pid, procName)
					// Try SIGTERM first (graceful)
					if err := exec.Command("kill", "-15", pid).Run(); err != nil {
						logger.Verbose("[!] SIGTERM failed for PID %s, trying SIGKILL...", pid)
						// If SIGTERM fails, use SIGKILL
						if err := exec.Command("kill", "-9", pid).Run(); err != nil {
							logger.Verbose("[x] Failed to kill PID %s: %v", pid, err)
						} else {
							logger.Verbose("[+] Force killed PID %s", pid)
						}
					} else {
						logger.Verbose("[+] Terminated PID %s gracefully", pid)
					}
				}
			}
		}
	}
	
	if !foundAny {
		logger.Verbose("ℹ️ No Zoom processes found running")
	}
	
	// Also try pkill as fallback
	logger.Verbose("[-] Running pkill fallback...")
	exec.Command("pkill", "-9", "-f", "[Zz]oom").Run()
	
	// Browser cleanup
	logger.Verbose("[-] Closing browser-based Zoom sessions...")
	exec.Command("pkill", "-f", "chrome.*zoom").Run()
	exec.Command("pkill", "-f", "firefox.*zoom").Run()
	logger.Verbose("[+] Browser Zoom cleanup completed")

	// Window manager cleanup using wmctrl if available
	logger.Verbose("[-] Attempting window manager cleanup...")
	if _, err := exec.LookPath("wmctrl"); err == nil {
		exec.Command("wmctrl", "-c", "Zoom").Run()
		exec.Command("wmctrl", "-c", "Zoom Meeting").Run()
		exec.Command("wmctrl", "-c", "zoom").Run()
		logger.Verbose("[+] Window manager cleanup completed")
	} else {
		logger.Verbose("ℹ️ wmctrl not available, skipping window manager cleanup")
	}
	
	// Verify closure by checking if any Zoom processes remain
	time.Sleep(500 * time.Millisecond) // Brief wait for processes to terminate
	output, _ := exec.Command("pgrep", "-f", "[Zz]oom").Output()
	if len(output) > 0 {
		logger.Verbose("[!] Some Zoom processes may still be running")
		return false
	}
	
	logger.Verbose("[+] All Zoom processes terminated successfully")
	return true
}

// SetupZoomOAuth initializes Zoom OAuth and saves tokens
func (sm *Manager) SetupZoomOAuth() error {
	// Check if Zoom credentials are configured
	if sm.config.ZoomAPI.ClientID == "" || sm.config.ZoomAPI.ClientSecret == "" || sm.config.ZoomAPI.AccountID == "" {
		sm.statusChan <- "[x] Zoom credentials not configured"
		return fmt.Errorf("zoom credentials not configured - please add your Client ID, Client Secret, and Account ID")
	}

	if sm.zoomClient == nil {
		sm.statusChan <- "Initializing Zoom client..."
		sm.zoomClient = zoom.NewClient(sm.config.ZoomAPI.ClientID, sm.config.ZoomAPI.ClientSecret, sm.config.ZoomAPI.AccountID)
	}

	sm.statusChan <- "Setting up Zoom OAuth..."

	// Get OAuth token
	if err := sm.zoomClient.GetAccessToken(); err != nil {
		sm.statusChan <- fmt.Sprintf("[x] OAuth setup failed: %v", err)
		return fmt.Errorf("failed to get OAuth token: %w", err)
	}

	// Get user information
	if err := sm.zoomClient.GetUserID(); err != nil {
		sm.statusChan <- fmt.Sprintf("[x] Failed to get user info: %v", err)
		return fmt.Errorf("failed to get user ID: %w", err)
	}

	// Save tokens (this would need MongoDB integration)
	tokens := sm.zoomClient.SaveTokens()
	logger.Verbose("OAuth tokens obtained: %+v", tokens)

	sm.statusChan <- "[+] Zoom OAuth setup completed successfully!"
	return nil
}

// processRequestQueue processes pending requests from the queue
func (sm *Manager) processRequestQueue() {
	logger.Verbose("processRequestQueue called - mongoClient is nil: %v", sm.mongoClient == nil)

	if sm.mongoClient == nil {
		logger.Verbose("MongoDB client is nil - skipping request queue processing")
		return // No MongoDB client available
	}

	requests, err := sm.mongoClient.GetPendingRequests()
	if err != nil {
		logger.Verbose("Error fetching pending requests: %v", err)
		return
	}

	if len(requests) == 0 {
		return // No pending requests
	}

	logger.Verbose("Processing %d pending requests", len(requests))

	for _, request := range requests {
		sm.executeRequest(request)
	}
}

// executeRequest executes a specific request from the queue with enhanced logging
func (sm *Manager) executeRequest(request RequestQueue) {
	logger.Verbose("[>] Executing queued request: %s (ID: %s)", request.RequestType, request.ID)

	// Mark as processing
	if err := sm.mongoClient.UpdateRequestStatus(request.ID, "processing", ""); err != nil {
		logger.Verbose("[x] Failed to update request status to processing: %v", err)
		return
	}

	var success bool
	var errorMsg string

	switch request.RequestType {
	case "close_zoom_windows":
		logger.Verbose("[x] Executing: Close All Zoom Windows")
		success = sm.CloseAllZoomWindowsWithLogging()
		if success {
			sm.statusChan <- "[+] Executed request: Close All Zoom Windows"
		} else {
			errorMsg = "Failed to close Zoom windows"
			sm.statusChan <- "[x] Failed to close Zoom windows"
		}

	case "join_current_class":
		logger.Verbose("[-] Executing: Join Current Class")
		currentClass := sm.CheckCurrentClass()
		if currentClass != nil {
			logger.Verbose("[-] Found current class: %s", currentClass.Subject)

			// Check if in meeting before joining
			if sm.config.ZoomAPI.Enabled && sm.zoomClient != nil {
				if inMeeting, err := sm.checkIfInMeetingWithLogging(); err == nil && inMeeting {
					logger.Verbose("[>] User is in a meeting, starting delayed join for current class: %s", currentClass.Subject)
					go sm.delayedClassJoin(*currentClass, 30*time.Second) // Shorter delay for manual requests
					success = true
					sm.statusChan <- fmt.Sprintf("[+] Queued delayed join: %s (user in meeting)", currentClass.Subject)
				} else {
					sm.openClassLinkWithLogging(*currentClass, "requested via queue")
					success = true
					sm.statusChan <- fmt.Sprintf("[+] Executed request: Joined current class: %s", currentClass.Subject)
				}
			} else {
				sm.openClassLinkWithLogging(*currentClass, "requested via queue")
				success = true
				sm.statusChan <- fmt.Sprintf("[+] Executed request: Joined current class: %s", currentClass.Subject)
			}
		} else {
			success = false
			errorMsg = "No current class in session"
			logger.Verbose("[x] No current class found")
			sm.statusChan <- "[x] Executed request: No current class to join"
		}

	default:
		success = false
		errorMsg = fmt.Sprintf("Unknown request type: %s", request.RequestType)
		logger.Verbose("[x] Unknown request type: %s", request.RequestType)
	}

	// Update status and remove if successful
	if success {
		logger.Verbose("[+] Request completed successfully: %s", request.RequestType)
		if err := sm.mongoClient.UpdateRequestStatus(request.ID, "completed", ""); err != nil {
			logger.Verbose("[x] Failed to update request status to completed: %v", err)
		}

		// Remove completed request from queue
		if err := sm.mongoClient.RemoveCompletedRequest(request.ID); err != nil {
			logger.Verbose("[x] Failed to remove completed request: %v", err)
		}
	} else {
		logger.Verbose("[x] Request failed: %s - %s", request.RequestType, errorMsg)
		if err := sm.mongoClient.UpdateRequestStatus(request.ID, "failed", errorMsg); err != nil {
			logger.Verbose("[x] Failed to update request status to failed: %v", err)
		}
	}
}
