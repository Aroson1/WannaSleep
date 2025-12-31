package tui

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"time"

	"zoom-scheduler/internal/config"
	"zoom-scheduler/internal/logger"
	"zoom-scheduler/internal/mongodb"
	"zoom-scheduler/internal/scheduler"
	"zoom-scheduler/internal/storage"
)

// Colors for terminal output
const (
	Reset      = "\033[0m"
	Bold       = "\033[1m"
	Dim        = "\033[2m"
	Italic     = "\033[3m"
	Underline  = "\033[4m"
	
	// Colors
	Black   = "\033[30m"
	Red     = "\033[31m"
	Green   = "\033[32m"
	Yellow  = "\033[33m"
	Blue    = "\033[34m"
	Magenta = "\033[35m"
	Cyan    = "\033[36m"
	White   = "\033[37m"
	
	// Bright colors
	BrightBlack   = "\033[90m"
	BrightRed     = "\033[91m"
	BrightGreen   = "\033[92m"
	BrightYellow  = "\033[93m"
	BrightBlue    = "\033[94m"
	BrightMagenta = "\033[95m"
	BrightCyan    = "\033[96m"
	BrightWhite   = "\033[97m"
	
	// Background colors
	BgBlue    = "\033[44m"
	BgMagenta = "\033[45m"
	BgCyan    = "\033[46m"
)

// ASCII Art banner for WannaSleep
const banner = `
%s╭─────────────────────────────────────────────────────────────────╮%s
%s│%s                                                                 %s│%s
%s│%s  %s██╗    ██╗ █████╗ ███╗   ██╗███╗   ██╗ █████╗ %s                %s│%s
%s│%s  %s██║    ██║██╔══██╗████╗  ██║████╗  ██║██╔══██╗%s                %s│%s
%s│%s  %s██║ █╗ ██║███████║██╔██╗ ██║██╔██╗ ██║███████║%s                %s│%s
%s│%s  %s██║███╗██║██╔══██║██║╚██╗██║██║╚██╗██║██╔══██║%s                %s│%s
%s│%s  %s╚███╔███╔╝██║  ██║██║ ╚████║██║ ╚████║██║  ██║%s                %s│%s
%s│%s  %s ╚══╝╚══╝ ╚═╝  ╚═╝╚═╝  ╚═══╝╚═╝  ╚═══╝╚═╝  ╚═╝%s                %s│%s
%s│%s                                                                 %s│%s
%s│%s       %s███████╗██╗     ███████╗███████╗██████╗ %s                 %s│%s
%s│%s       %s██╔════╝██║     ██╔════╝██╔════╝██╔══██╗%s                 %s│%s
%s│%s       %s███████╗██║     █████╗  █████╗  ██████╔╝%s                 %s│%s
%s│%s       %s╚════██║██║     ██╔══╝  ██╔══╝  ██╔═══╝ %s                 %s│%s
%s│%s       %s███████║███████╗███████╗███████╗██║     %s                 %s│%s
%s│%s       %s╚══════╝╚══════╝╚══════╝╚══════╝╚═╝     %s                 %s│%s
%s│%s                                                                 %s│%s
%s│%s  %sWhen waking up for classes is just too much...%s              %s│%s
%s│%s                                                                 %s│%s
%s╰─────────────────────────────────────────────────────────────────╯%s
`

// TerminalApp represents the terminal-based application
type TerminalApp struct {
	scheduler   *scheduler.Manager
	mongoClient *mongodb.Client
	statusChan  chan string
	running     bool
	reader      *bufio.Reader
	verbose     bool
	store       *storage.Storage
}

// NewTerminalApp creates a new terminal application
func NewTerminalApp() *TerminalApp {
	return &TerminalApp{
		statusChan: make(chan string, 10),
		reader:     bufio.NewReader(os.Stdin),
		store:      storage.GetStorage(),
	}
}

// SetVerbose enables or disables verbose logging
func (t *TerminalApp) SetVerbose(verbose bool) {
	t.verbose = verbose
	logger.SetVerbose(verbose)
}

// Run starts the terminal application
func (t *TerminalApp) Run() {
	t.clearScreen()
	t.printBanner()
	
	// Show device info
	t.printInfo(fmt.Sprintf("Device ID: %s%s%s", BrightCyan, t.store.GetUniqueID(), Reset))
	
	// Update last started
	t.store.SetLastStarted(time.Now().Format(time.RFC3339))
	
	// Try to connect to MongoDB
	mongoClient, err := mongodb.NewClient()
	if err != nil {
		logger.Verbose("MongoDB connection error: %v", err)
		t.printWarning("MongoDB not available - using local config")
		cfg := config.LoadConfigFromPath(t.store.GetConfigPath())
		t.scheduler = scheduler.NewManager(cfg, t.statusChan)
	} else {
		t.mongoClient = mongoClient
		t.printSuccess("Connected to MongoDB")
		cfg := mongoClient.LoadConfigForDevice(t.store.GetUniqueID())
		mongoAdapter := &MongoDBAdapter{client: mongoClient}
		t.scheduler = scheduler.NewManagerWithMongoDB(cfg, t.statusChan, mongoAdapter)
	}
	
	// Start status monitor
	go t.monitorStatus()
	
	// Handle graceful shutdown
	t.setupSignalHandler()
	
	// Start scheduler automatically
	t.scheduler.Start()
	t.store.SetSchedulerState("running")
	t.printSuccess("Scheduler started - checking every 30 seconds")
	
	// Show quick status
	t.showQuickStatus()
	
	// Check for current class
	go func() {
		time.Sleep(1 * time.Second)
		t.scheduler.JoinCurrentClass()
	}()
	
	// Main menu loop
	t.mainLoop()
}

func (t *TerminalApp) printBanner() {
	// Print the fancy banner with colors
	fmt.Printf(banner,
		BrightMagenta, Reset,
		BrightMagenta, Reset, BrightMagenta, Reset,
		BrightMagenta, Reset, BrightCyan, Reset, BrightMagenta, Reset,
		BrightMagenta, Reset, BrightCyan, Reset, BrightMagenta, Reset,
		BrightMagenta, Reset, BrightCyan, Reset, BrightMagenta, Reset,
		BrightMagenta, Reset, BrightCyan, Reset, BrightMagenta, Reset,
		BrightMagenta, Reset, BrightCyan, Reset, BrightMagenta, Reset,
		BrightMagenta, Reset, BrightCyan, Reset, BrightMagenta, Reset,
		BrightMagenta, Reset, BrightMagenta, Reset,
		BrightMagenta, Reset, BrightMagenta, Reset, BrightMagenta, Reset,
		BrightMagenta, Reset, BrightMagenta, Reset, BrightMagenta, Reset,
		BrightMagenta, Reset, BrightMagenta, Reset, BrightMagenta, Reset,
		BrightMagenta, Reset, BrightMagenta, Reset, BrightMagenta, Reset,
		BrightMagenta, Reset, BrightMagenta, Reset, BrightMagenta, Reset,
		BrightMagenta, Reset, BrightMagenta, Reset, BrightMagenta, Reset,
		BrightMagenta, Reset, BrightMagenta, Reset,
		BrightMagenta, Reset, Yellow+Italic, Reset, BrightMagenta, Reset,
		BrightMagenta, Reset, BrightMagenta, Reset,
		BrightMagenta, Reset,
	)
	fmt.Println()
}

func (t *TerminalApp) clearScreen() {
	switch runtime.GOOS {
	case "windows":
		cmd := exec.Command("cmd", "/c", "cls")
		cmd.Stdout = os.Stdout
		cmd.Run()
	default:
		fmt.Print("\033[2J\033[H")
	}
}

func (t *TerminalApp) printMenu() {
	fmt.Println()
	fmt.Printf("%s┌─────────────────────────────────────────┐%s\n", BrightBlue, Reset)
	fmt.Printf("%s│%s            %sMAIN MENU%s                   %s│%s\n", BrightBlue, Reset, Bold+White, Reset, BrightBlue, Reset)
	fmt.Printf("%s├─────────────────────────────────────────┤%s\n", BrightBlue, Reset)
	fmt.Printf("%s│%s  %s[1]%s  Join Current Class                %s│%s\n", BrightBlue, Reset, BrightGreen, Reset, BrightBlue, Reset)
	fmt.Printf("%s│%s  %s[2]%s  Show Today's Schedule             %s│%s\n", BrightBlue, Reset, BrightGreen, Reset, BrightBlue, Reset)
	fmt.Printf("%s│%s  %s[3]%s  Show Week's Schedule              %s│%s\n", BrightBlue, Reset, BrightGreen, Reset, BrightBlue, Reset)
	fmt.Printf("%s│%s  %s[4]%s  Close All Zoom Windows            %s│%s\n", BrightBlue, Reset, BrightYellow, Reset, BrightBlue, Reset)
	fmt.Printf("%s│%s  %s[5]%s  Check Zoom API Status             %s│%s\n", BrightBlue, Reset, BrightCyan, Reset, BrightBlue, Reset)
	fmt.Printf("%s│%s  %s[6]%s  Setup Zoom Credentials            %s│%s\n", BrightBlue, Reset, BrightCyan, Reset, BrightBlue, Reset)
	fmt.Printf("%s│%s  %s[7]%s  Restart Scheduler                 %s│%s\n", BrightBlue, Reset, BrightMagenta, Reset, BrightBlue, Reset)
	fmt.Printf("%s│%s  %s[8]%s  View Status / Settings            %s│%s\n", BrightBlue, Reset, BrightMagenta, Reset, BrightBlue, Reset)
	fmt.Printf("%s│%s  %s[9]%s  Set Config Path                   %s│%s\n", BrightBlue, Reset, BrightMagenta, Reset, BrightBlue, Reset)
	fmt.Printf("%s│%s  %s[0]%s  Exit                              %s│%s\n", BrightBlue, Reset, BrightRed, Reset, BrightBlue, Reset)
	fmt.Printf("%s└─────────────────────────────────────────┘%s\n", BrightBlue, Reset)
	fmt.Printf("\n%s>%s Enter choice: ", BrightGreen, Reset)
}

// showQuickStatus displays a quick status summary on startup
func (t *TerminalApp) showQuickStatus() {
	cfg := t.scheduler.GetConfig()
	
	// Count enabled classes
	enabledCount := 0
	for _, class := range cfg.Classes {
		if class.IsEnabled {
			enabledCount++
		}
	}
	
	fmt.Println()
	fmt.Printf("  %sStatus%s\n", Bold, Reset)
	fmt.Printf("  %s─────────────────────────────────────%s\n", Dim, Reset)
	
	// MongoDB
	if t.mongoClient != nil {
		fmt.Printf("  %s●%s MongoDB: Connected\n", BrightGreen, Reset)
	} else {
		fmt.Printf("  %s●%s MongoDB: Offline (using local config)\n", BrightYellow, Reset)
	}
	
	// Zoom API
	if cfg.ZoomAPI.Enabled {
		fmt.Printf("  %s●%s Zoom API: Enabled\n", BrightGreen, Reset)
	} else {
		fmt.Printf("  %s●%s Zoom API: Disabled\n", Dim, Reset)
	}
	
	// Classes
	fmt.Printf("  %s●%s Classes: %d active\n", BrightCyan, Reset, enabledCount)
	
	// Config path
	fmt.Printf("  %s●%s Config: %s\n", Dim, Reset, t.store.GetConfigPath())
}

func (t *TerminalApp) mainLoop() {
	t.running = true
	for t.running {
		t.printMenu()
		
		input, err := t.reader.ReadString('\n')
		if err != nil {
			continue
		}
		
		choice := strings.TrimSpace(input)
		fmt.Println()
		
		switch choice {
		case "1":
			t.joinCurrentClass()
		case "2":
			t.showTodaySchedule()
		case "3":
			t.showWeekSchedule()
		case "4":
			t.closeZoomWindows()
		case "5":
			t.checkZoomStatus()
		case "6":
			t.setupZoomCredentials()
		case "7":
			t.restartScheduler()
		case "8":
			t.viewStatus()
		case "9":
			t.setConfigPath()
		case "0", "q", "quit", "exit":
			t.shutdown()
		default:
			t.printError("Invalid choice. Please try again.")
		}
	}
}

func (t *TerminalApp) joinCurrentClass() {
	t.printInfo("Checking for current class...")
	currentClass := t.scheduler.CheckCurrentClass()
	if currentClass != nil {
		t.printSuccess(fmt.Sprintf("Found class: %s at %s", currentClass.Subject, currentClass.Time))
		t.printInfo("Joining class...")
		t.scheduler.JoinCurrentClass()
	} else {
		t.printWarning("No class is currently in session")
		t.showNextClass()
	}
}

func (t *TerminalApp) showNextClass() {
	now := time.Now()
	cfg := t.scheduler.GetConfig()
	
	var nextClass *config.ClassSchedule
	var nextTime time.Time
	minDiff := time.Hour * 24 * 8 // Start with a week
	
	for i := 0; i < 7; i++ {
		checkDay := now.AddDate(0, 0, i)
		dayName := checkDay.Weekday().String()
		
		for _, class := range cfg.Classes {
			if !class.IsEnabled || class.Day != dayName {
				continue
			}
			
			classTime, err := time.Parse("15:04", class.Time)
			if err != nil {
				continue
			}
			
			fullTime := time.Date(checkDay.Year(), checkDay.Month(), checkDay.Day(),
				classTime.Hour(), classTime.Minute(), 0, 0, now.Location())
			
			if fullTime.After(now) {
				diff := fullTime.Sub(now)
				if diff < minDiff {
					minDiff = diff
					nextClass = &class
					nextTime = fullTime
				}
			}
		}
	}
	
	if nextClass != nil {
		t.printInfo(fmt.Sprintf("Next class: %s%s%s at %s%s%s (%s)",
			Bold+White, nextClass.Subject, Reset,
			BrightCyan, nextTime.Format("Mon 15:04"), Reset,
			formatDuration(minDiff)))
	}
}

func formatDuration(d time.Duration) string {
	if d < time.Hour {
		return fmt.Sprintf("in %d minutes", int(d.Minutes()))
	} else if d < 24*time.Hour {
		hours := int(d.Hours())
		mins := int(d.Minutes()) % 60
		if mins > 0 {
			return fmt.Sprintf("in %dh %dm", hours, mins)
		}
		return fmt.Sprintf("in %d hours", hours)
	} else {
		days := int(d.Hours()) / 24
		return fmt.Sprintf("in %d days", days)
	}
}

func (t *TerminalApp) showTodaySchedule() {
	now := time.Now()
	dayName := now.Weekday().String()
	cfg := t.scheduler.GetConfig()
	
	fmt.Printf("\n%sToday's Schedule (%s)%s\n", Bold+BrightCyan, dayName, Reset)
	fmt.Printf("%s─────────────────────────────────────%s\n", Dim, Reset)
	
	found := false
	for _, class := range cfg.Classes {
		if class.Day == dayName && class.IsEnabled {
			found = true
			status := "  "
			currentClass := t.scheduler.CheckCurrentClass()
			if currentClass != nil && currentClass.Subject == class.Subject && currentClass.Time == class.Time {
				status = ">"
			}
			
			classTime, _ := time.Parse("15:04", class.Time)
			nowTime, _ := time.Parse("15:04", now.Format("15:04"))
			
			color := BrightWhite
			if classTime.Before(nowTime) {
				color = Dim
			}
			
			fmt.Printf("  %s %s%s%s  %s%s%s\n", status, BrightGreen, class.Time, Reset, color, class.Subject, Reset)
		}
	}
	
	if !found {
		t.printInfo("No classes scheduled for today!")
	}
	fmt.Println()
}

func (t *TerminalApp) showWeekSchedule() {
	cfg := t.scheduler.GetConfig()
	days := []string{"Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday", "Sunday"}
	
	fmt.Printf("\n%sWeekly Schedule%s\n", Bold+BrightCyan, Reset)
	fmt.Printf("%s═══════════════════════════════════════════════%s\n\n", Dim, Reset)
	
	for _, day := range days {
		var dayClasses []config.ClassSchedule
		for _, class := range cfg.Classes {
			if class.Day == day && class.IsEnabled {
				dayClasses = append(dayClasses, class)
			}
		}
		
		if len(dayClasses) > 0 {
			fmt.Printf("%s%s%s\n", Bold+BrightMagenta, day, Reset)
			fmt.Printf("%s───────────────────────────%s\n", Dim, Reset)
			for _, class := range dayClasses {
				fmt.Printf("  %s%s%s  %s\n", BrightGreen, class.Time, Reset, class.Subject)
			}
			fmt.Println()
		}
	}
}

func (t *TerminalApp) closeZoomWindows() {
	t.printWarning("Closing all Zoom windows...")
	success := t.scheduler.CloseAllZoomWindowsWithLogging()
	if success {
		t.printSuccess("All Zoom windows closed!")
	} else {
		t.printWarning("Zoom closure completed (some processes may not have been running)")
	}
}

func (t *TerminalApp) checkZoomStatus() {
	cfg := t.scheduler.GetConfig()
	
	fmt.Printf("\n%sZoom API Status%s\n", Bold+BrightCyan, Reset)
	fmt.Printf("%s─────────────────────────────────────%s\n", Dim, Reset)
	
	if cfg.ZoomAPI.Enabled {
		t.printSuccess("Zoom API: Enabled")
		if cfg.ZoomAPI.ClientID != "" {
			masked := cfg.ZoomAPI.ClientID[:4] + "****"
			fmt.Printf("  Client ID: %s%s%s\n", Dim, masked, Reset)
		}
		if cfg.ZoomAPI.AccountID != "" {
			masked := cfg.ZoomAPI.AccountID[:4] + "****"
			fmt.Printf("  Account ID: %s%s%s\n", Dim, masked, Reset)
		}
	} else {
		t.printWarning("Zoom API: Disabled")
		t.printInfo("Run option [6] to set up Zoom credentials")
	}
	fmt.Println()
}

func (t *TerminalApp) setupZoomCredentials() {
	if t.mongoClient == nil {
		t.printError("MongoDB is required for Zoom setup. Please ensure MongoDB is running.")
		return
	}
	
	fmt.Printf("\n%sZoom OAuth Setup%s\n", Bold+BrightCyan, Reset)
	fmt.Printf("%s─────────────────────────────────────%s\n", Dim, Reset)
	fmt.Println("Get your credentials from: https://marketplace.zoom.us/")
	fmt.Println("Create a Server-to-Server OAuth app with scopes: user:read, meeting:read")
	fmt.Println()
	
	fmt.Printf("%sClient ID:%s ", BrightYellow, Reset)
	clientID, _ := t.reader.ReadString('\n')
	clientID = strings.TrimSpace(clientID)
	
	fmt.Printf("%sClient Secret:%s ", BrightYellow, Reset)
	clientSecret, _ := t.reader.ReadString('\n')
	clientSecret = strings.TrimSpace(clientSecret)
	
	fmt.Printf("%sAccount ID:%s ", BrightYellow, Reset)
	accountID, _ := t.reader.ReadString('\n')
	accountID = strings.TrimSpace(accountID)
	
	if clientID == "" || clientSecret == "" || accountID == "" {
		t.printError("All fields are required!")
		return
	}
	
	t.printInfo("Saving Zoom configuration...")
	if err := t.mongoClient.SetupZoomConfig(clientID, clientSecret, accountID); err != nil {
		t.printError(fmt.Sprintf("Failed to save config: %v", err))
		return
	}
	
	// Reload config
	cfg := t.mongoClient.LoadConfig()
	t.scheduler.UpdateConfig(cfg)
	
	// Try OAuth
	t.printInfo("Testing OAuth connection...")
	if err := t.scheduler.SetupZoomOAuth(); err != nil {
		t.printWarning(fmt.Sprintf("OAuth test failed: %v", err))
		t.printInfo("Credentials saved - OAuth will retry on next check")
	} else {
		t.printSuccess("Zoom OAuth configured successfully!")
	}
}

func (t *TerminalApp) restartScheduler() {
	t.printInfo("Restarting scheduler...")
	t.scheduler.Stop()
	time.Sleep(500 * time.Millisecond)
	t.scheduler.Start()
	t.printSuccess("Scheduler restarted!")
}

func (t *TerminalApp) viewStatus() {
	cfg := t.scheduler.GetConfig()
	
	fmt.Printf("\n%sCurrent Status%s\n", Bold+BrightCyan, Reset)
	fmt.Printf("%s─────────────────────────────────────%s\n", Dim, Reset)
	
	// MongoDB status
	if t.mongoClient != nil {
		t.printSuccess("MongoDB: Connected")
	} else {
		t.printWarning("MongoDB: Not connected (using JSON config)")
	}
	
	// Zoom API status
	if cfg.ZoomAPI.Enabled {
		t.printSuccess("Zoom API: Enabled")
	} else {
		t.printWarning("Zoom API: Disabled")
	}
	
	// Total classes
	enabledCount := 0
	for _, class := range cfg.Classes {
		if class.IsEnabled {
			enabledCount++
		}
	}
	fmt.Printf("  Classes loaded: %s%d enabled%s\n", BrightGreen, enabledCount, Reset)
	
	// Current class
	currentClass := t.scheduler.CheckCurrentClass()
	if currentClass != nil {
		fmt.Printf("  > Current class: %s%s%s\n", BrightYellow, currentClass.Subject, Reset)
	}

	// Device ID and paths
	fmt.Printf("\n  %sDevice Info%s\n", Bold, Reset)
	fmt.Printf("  Unique ID: %s%s%s\n", BrightCyan, t.store.GetUniqueID(), Reset)
	fmt.Printf("  Config Path: %s%s%s\n", Dim, t.store.GetConfigPath(), Reset)
	fmt.Printf("  Data Path: %s%s%s\n", Dim, t.store.GetDataPath(), Reset)
	
	// Frontend info
	fmt.Printf("\n  Frontend: %shttp://localhost:3000%s\n", BrightCyan+Underline, Reset)
	fmt.Println()
}

func (t *TerminalApp) setConfigPath() {
	fmt.Printf("\n%sSet Config Path%s\n", Bold+BrightCyan, Reset)
	fmt.Printf("%s─────────────────────────────────────%s\n", Dim, Reset)
	fmt.Printf("Current path: %s%s%s\n\n", BrightCyan, t.store.GetConfigPath(), Reset)
	
	fmt.Printf("%sNew path (or press Enter to cancel):%s ", BrightYellow, Reset)
	newPath, _ := t.reader.ReadString('\n')
	newPath = strings.TrimSpace(newPath)
	
	if newPath == "" {
		t.printInfo("Cancelled")
		return
	}
	
	// Check if file exists
	if _, err := os.Stat(newPath); os.IsNotExist(err) {
		t.printWarning(fmt.Sprintf("File not found: %s", newPath))
		fmt.Printf("Create new config at this path? (y/n): ")
		confirm, _ := t.reader.ReadString('\n')
		if strings.ToLower(strings.TrimSpace(confirm)) != "y" {
			t.printInfo("Cancelled")
			return
		}
	}
	
	if err := t.store.SetConfigPath(newPath); err != nil {
		t.printError(fmt.Sprintf("Failed to set path: %v", err))
		return
	}
	
	t.printSuccess(fmt.Sprintf("Config path set to: %s", newPath))
	t.printInfo("Restart the app to use the new config")
}

func (t *TerminalApp) shutdown() {
	t.printInfo("Shutting down...")
	t.scheduler.Stop()
	t.store.SetSchedulerState("stopped")
	if t.mongoClient != nil {
		t.mongoClient.Close()
	}
	t.running = false
	t.printSuccess("Goodbye!")
}

func (t *TerminalApp) setupSignalHandler() {
	c := make(chan os.Signal, 1)
	signal.Notify(c, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-c
		fmt.Println()
		t.shutdown()
		os.Exit(0)
	}()
}

func (t *TerminalApp) monitorStatus() {
	for msg := range t.statusChan {
		// Print status updates inline
		fmt.Printf("\r%s[STATUS]%s %s\n", BrightBlue, Reset, msg)
		fmt.Printf("%s>%s Enter choice: ", BrightGreen, Reset)
	}
}

// Helper print functions
func (t *TerminalApp) printSuccess(msg string) {
	fmt.Printf("%s[+]%s %s\n", BrightGreen, Reset, msg)
}

func (t *TerminalApp) printError(msg string) {
	fmt.Printf("%s[x]%s %s\n", BrightRed, Reset, msg)
}

func (t *TerminalApp) printWarning(msg string) {
	fmt.Printf("%s[!]%s %s\n", BrightYellow, Reset, msg)
}

func (t *TerminalApp) printInfo(msg string) {
	fmt.Printf("%sℹ%s %s\n", BrightCyan, Reset, msg)
}

// MongoDBAdapter adapts MongoDB client to scheduler interface
type MongoDBAdapter struct {
	client *mongodb.Client
}

func (m *MongoDBAdapter) GetPendingRequests() ([]scheduler.RequestQueue, error) {
	mongoRequests, err := m.client.GetPendingRequests()
	if err != nil {
		return nil, err
	}

	result := make([]scheduler.RequestQueue, len(mongoRequests))
	for i, req := range mongoRequests {
		result[i] = scheduler.RequestQueue{
			ID:          req.ID,
			RequestType: req.RequestType,
			Status:      req.Status,
			CreatedAt:   req.CreatedAt,
		}
	}

	return result, nil
}

func (m *MongoDBAdapter) UpdateRequestStatus(requestID, status, errorMsg string) error {
	return m.client.UpdateRequestStatus(requestID, status, errorMsg)
}

func (m *MongoDBAdapter) RemoveCompletedRequest(requestID string) error {
	return m.client.RemoveCompletedRequest(requestID)
}

// PromptToContinue waits for user to press Enter
func PromptToContinue() {
	fmt.Printf("\n%s Login successful. Press %sEnter%s to continue%s", Dim, Bold+White, Reset+Dim, Reset)
	bufio.NewReader(os.Stdin).ReadBytes('\n')
}

// ShowVersion displays version info
func ShowVersion() {
	fmt.Printf("%sWannaSleep%s v1.0.0\n", Bold+BrightCyan, Reset)
	fmt.Printf("%sWhen waking up for classes is just too much...%s\n", Dim+Italic, Reset)
}

// ShowHelp displays help information
func ShowHelp() {
	fmt.Println()
	fmt.Printf("%sWannaSleep%s - Automatic Zoom Class Scheduler\n\n", Bold+BrightCyan, Reset)
	fmt.Printf("%sUSAGE:%s\n", Bold, Reset)
	fmt.Printf("  wannasleep [flags]\n\n")
	fmt.Printf("%sFLAGS:%s\n", Bold, Reset)
	fmt.Printf("  %s-w, --window%s    Run in window/GUI mode\n", BrightGreen, Reset)
	fmt.Printf("  %s-v, --version%s   Show version information\n", BrightGreen, Reset)
	fmt.Printf("  %s-h, --help%s      Show this help message\n", BrightGreen, Reset)
	fmt.Println()
	fmt.Printf("%sEXAMPLES:%s\n", Bold, Reset)
	fmt.Printf("  wannasleep              Run in terminal mode (default)\n")
	fmt.Printf("  wannasleep -w           Run in window/GUI mode\n")
	fmt.Printf("  wannasleep --help       Show help\n")
	fmt.Println()
}

// ParseArgs parses command line arguments and returns the mode
func ParseArgs(args []string) (mode string) {
	for _, arg := range args {
		switch arg {
		case "-w", "--window", "-window":
			return "window"
		case "-v", "--version", "-version":
			return "version"
		case "-h", "--help", "-help", "help":
			return "help"
		}
	}
	return "terminal"
}

// ValidateScheduleTime validates if a time string is properly formatted
func ValidateScheduleTime(timeStr string) bool {
	_, err := time.Parse("15:04", timeStr)
	return err == nil
}

// FormatClassInfo formats class information for display
func FormatClassInfo(subject, day, timeStr string, enabled bool) string {
	status := BrightGreen + "●" + Reset
	if !enabled {
		status = Dim + "○" + Reset
	}
	return fmt.Sprintf("%s %s%-10s%s %s%-6s%s %s", 
		status, BrightWhite, day, Reset, BrightCyan, timeStr, Reset, subject)
}

// GetTerminalSize returns the terminal width and height
func GetTerminalSize() (width, height int) {
	// Default fallback
	width, height = 80, 24
	
	// Try to get actual size on Unix systems
	if runtime.GOOS != "windows" {
		cmd := exec.Command("stty", "size")
		cmd.Stdin = os.Stdin
		out, err := cmd.Output()
		if err == nil {
			parts := strings.Split(strings.TrimSpace(string(out)), " ")
			if len(parts) == 2 {
				if h, err := strconv.Atoi(parts[0]); err == nil {
					height = h
				}
				if w, err := strconv.Atoi(parts[1]); err == nil {
					width = w
				}
			}
		}
	}
	
	return width, height
}
