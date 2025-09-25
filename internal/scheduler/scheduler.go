package scheduler

import (
	"context"
	"fmt"
	"log"
	"os/exec"
	"runtime"
	"strings"
	"time"

	"zoom-scheduler/internal/config"
	"zoom-scheduler/internal/zoom"
)

// Manager handles the scheduling logic
type Manager struct {
	config     config.Config
	ticker     *time.Ticker
	ctx        context.Context
	cancel     context.CancelFunc
	statusChan chan string
	zoomClient *zoom.Client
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
			log.Printf("Failed to get Zoom OAuth token: %v", err)
		} else {
			log.Println("Zoom OAuth client initialized successfully")
		}
	}

	return &Manager{
		config:     cfg,
		statusChan: statusChan,
		zoomClient: zoomClient,
	}
}

// Start begins the scheduling process
func (sm *Manager) Start() {
	sm.ctx, sm.cancel = context.WithCancel(context.Background())
	sm.ticker = time.NewTicker(30 * time.Second) // Check every 30 seconds

	go func() {
		for {
			select {
			case <-sm.ctx.Done():
				return
			case <-sm.ticker.C:
				sm.checkSchedule()
			}
		}
	}()

	sm.statusChan <- "Scheduler started"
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
			log.Printf("Failed to get Zoom OAuth token: %v", err)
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

// handleClassTime handles class scheduling with smart meeting detection
func (sm *Manager) handleClassTime(class config.ClassSchedule) {
	// If Zoom API is not enabled, use the old behavior
	if !sm.config.ZoomAPI.Enabled || sm.zoomClient == nil {
		sm.openClassLink(class)
		sm.statusChan <- fmt.Sprintf("Opened: %s", class.Subject)
		return
	}

	// Check if currently in a meeting using Zoom API
	sm.statusChan <- fmt.Sprintf("Checking meeting status for %s...", class.Subject)
	log.Printf("Class time for %s - checking if currently in a meeting", class.Subject)

	inMeeting, err := sm.checkIfInMeeting()
	if err != nil {
		log.Printf("Error checking meeting status: %v", err)
		sm.statusChan <- fmt.Sprintf("Error checking meeting status: %v", err)
		// Fallback to old behavior if API fails
		sm.openClassLink(class)
		sm.statusChan <- fmt.Sprintf("Opened: %s (API check failed)", class.Subject)
		return
	}

	if !inMeeting {
		// Not in a meeting, join the new class immediately
		sm.openClassLink(class)
		sm.statusChan <- fmt.Sprintf("Opened: %s", class.Subject)
		log.Printf("Not in meeting, joined %s immediately", class.Subject)
	} else {
		// Currently in a meeting, wait and retry
		sm.statusChan <- fmt.Sprintf("Currently in meeting, will retry %s in 2 minutes", class.Subject)
		log.Printf("Currently in meeting, delaying %s for 2 minutes", class.Subject)

		go sm.delayedClassJoin(class, 2*time.Minute)
	}
}

// delayedClassJoin waits for the specified duration and then tries to join the class
func (sm *Manager) delayedClassJoin(class config.ClassSchedule, delay time.Duration) {
	time.Sleep(delay)

	// Check again if still in a meeting
	inMeeting, err := sm.checkIfInMeeting()
	if err != nil {
		log.Printf("Error checking meeting status after delay: %v", err)
		sm.statusChan <- fmt.Sprintf("Error during delayed check: %v", err)
		// Join anyway if API fails
		sm.openClassLink(class)
		sm.statusChan <- fmt.Sprintf("Opened: %s (delayed, API check failed)", class.Subject)
		return
	}

	if !inMeeting {
		// No longer in meeting, join the new class
		sm.openClassLink(class)
		sm.statusChan <- fmt.Sprintf("Opened: %s (delayed)", class.Subject)
		log.Printf("Meeting ended, joined %s after delay", class.Subject)
	} else {
		// Still in meeting, but join anyway (class is important)
		sm.statusChan <- fmt.Sprintf("Still in meeting, but joining %s anyway", class.Subject)
		log.Printf("Still in meeting after delay, but joining %s anyway", class.Subject)
		sm.openClassLink(class)
		sm.statusChan <- fmt.Sprintf("Opened: %s (forced after delay)", class.Subject)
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
		log.Printf("Currently in a Zoom meeting")
	}

	return inMeeting, nil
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
		log.Printf("Automatically joined current class: %s (started at %s)", currentClass.Subject, currentClass.Time)
	} else {
		sm.statusChan <- "No current class in session"
		log.Println("No current class found - scheduler will wait for next class")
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
		log.Printf("No link configured for class: %s", class.Subject)
		return
	}

	openURL(link)
	log.Printf("Opened class: %s at %s", class.Subject, class.Time)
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
	log.Println("Attempting to close all Zoom windows...")
	sm.statusChan <- "Closing all Zoom windows..."

	switch runtime.GOOS {
	case "windows":
		sm.closeZoomWindows()
	case "darwin":
		sm.closeZoomWindowsMac()
	default: // Linux and other Unix-like systems
		sm.closeZoomWindowsLinux()
	}

	log.Println("Zoom window close commands executed")
	sm.statusChan <- "Zoom window close commands completed"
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

// closeZoomWindowsMac closes Zoom on macOS
func (sm *Manager) closeZoomWindowsMac() {
	// Close Zoom application
	exec.Command("pkill", "-f", "zoom.us").Run()
	exec.Command("pkill", "-f", "ZoomLauncher").Run()

	// Close via AppleScript (graceful close)
	exec.Command("osascript", "-e", "tell application \"zoom.us\" to quit").Run()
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

// SetupZoomOAuth initializes Zoom OAuth and saves tokens
func (sm *Manager) SetupZoomOAuth() error {
	// Check if Zoom credentials are configured
	if sm.config.ZoomAPI.ClientID == "" || sm.config.ZoomAPI.ClientSecret == "" || sm.config.ZoomAPI.AccountID == "" {
		sm.statusChan <- "❌ Zoom credentials not configured"
		return fmt.Errorf("zoom credentials not configured - please add your Client ID, Client Secret, and Account ID")
	}

	if sm.zoomClient == nil {
		sm.statusChan <- "Initializing Zoom client..."
		sm.zoomClient = zoom.NewClient(sm.config.ZoomAPI.ClientID, sm.config.ZoomAPI.ClientSecret, sm.config.ZoomAPI.AccountID)
	}

	sm.statusChan <- "Setting up Zoom OAuth..."

	// Get OAuth token
	if err := sm.zoomClient.GetAccessToken(); err != nil {
		sm.statusChan <- fmt.Sprintf("❌ OAuth setup failed: %v", err)
		return fmt.Errorf("failed to get OAuth token: %w", err)
	}

	// Get user information
	if err := sm.zoomClient.GetUserID(); err != nil {
		sm.statusChan <- fmt.Sprintf("❌ Failed to get user info: %v", err)
		return fmt.Errorf("failed to get user ID: %w", err)
	}

	// Save tokens (this would need MongoDB integration)
	tokens := sm.zoomClient.SaveTokens()
	log.Printf("OAuth tokens obtained: %+v", tokens)

	sm.statusChan <- "✅ Zoom OAuth setup completed successfully!"
	return nil
}
