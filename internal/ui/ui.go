package ui

import (
	"fmt"
	"os/exec"
	"runtime"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"zoom-scheduler/internal/config"
	"zoom-scheduler/internal/logger"
	"zoom-scheduler/internal/mongodb"
	"zoom-scheduler/internal/scheduler"
)

// MongoDBAdapter adapts MongoDB client to scheduler interface
type MongoDBAdapter struct {
	client *mongodb.Client
}

// GetPendingRequests adapts MongoDB requests to scheduler interface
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

// UpdateRequestStatus passes through to MongoDB client
func (m *MongoDBAdapter) UpdateRequestStatus(requestID, status, errorMsg string) error {
	return m.client.UpdateRequestStatus(requestID, status, errorMsg)
}

// RemoveCompletedRequest passes through to MongoDB client
func (m *MongoDBAdapter) RemoveCompletedRequest(requestID string) error {
	return m.client.RemoveCompletedRequest(requestID)
}

// WindowApplication represents the window-based UI application (no tray)
type WindowApplication struct {
	app         fyne.App
	mainWindow  fyne.Window
	scheduler   *scheduler.Manager
	statusChan  chan string
	statusLabel *widget.Label
	mongoClient *mongodb.Client
}

// NewWindowApplication creates a new window application (called from terminal with -w flag)
func NewWindowApplication() *WindowApplication {
	myApp := app.NewWithID("com.wannasleep.scheduler")

	// Create status channel
	statusChan := make(chan string, 10)

	// Try to connect to MongoDB
	mongoClient, err := mongodb.NewClient()
	var manager *scheduler.Manager
	var cfg config.Config

	if err != nil {
		logger.Verbose("MongoDB not available: %v", err)
		cfg = config.LoadConfig()
		manager = scheduler.NewManager(cfg, statusChan)
	} else {
		cfg = mongoClient.LoadConfig()
		mongoAdapter := &MongoDBAdapter{client: mongoClient}
		manager = scheduler.NewManagerWithMongoDB(cfg, statusChan, mongoAdapter)
	}

	// Create the main window
	mainWindow := myApp.NewWindow("WannaSleep - Zoom Class Scheduler")
	mainWindow.SetMaster() // Close app when this window closes

	return &WindowApplication{
		app:         myApp,
		mainWindow:  mainWindow,
		mongoClient: mongoClient,
		scheduler:   manager,
		statusChan:  statusChan,
	}
}

// Run starts the window application
func (a *WindowApplication) Run() {
	a.setupUI()
	a.startStatusMonitor()

	// Start the scheduler automatically
	a.scheduler.Start()

	// Check for current class
	go func() {
		time.Sleep(1 * time.Second)
		a.scheduler.JoinCurrentClass()
	}()

	// Handle window close - cleanup
	a.mainWindow.SetOnClosed(func() {
		a.scheduler.Stop()
		if a.mongoClient != nil {
			a.mongoClient.Close()
		}
	})

	a.mainWindow.ShowAndRun()
}

// setupUI creates and configures the user interface
func (a *WindowApplication) setupUI() {
	// Title
	titleLabel := widget.NewLabelWithStyle(
		"WannaSleep",
		fyne.TextAlignCenter,
		fyne.TextStyle{Bold: true},
	)
	subtitleLabel := widget.NewLabelWithStyle(
		"When waking up for classes is just too much...",
		fyne.TextAlignCenter,
		fyne.TextStyle{Italic: true},
	)

	// Status widget
	a.statusLabel = widget.NewLabel("Status: Ready")
	a.statusLabel.Wrapping = fyne.TextWrapWord

	// MongoDB status
	mongoStatus := "[x] MongoDB: Disconnected"
	if a.mongoClient != nil {
		mongoStatus = "[+] MongoDB: Connected"
	}
	mongoLabel := widget.NewLabel(mongoStatus)

	// Zoom API status
	cfg := a.scheduler.GetConfig()
	zoomStatus := "[x] Zoom API: Disabled"
	if cfg.ZoomAPI.Enabled {
		zoomStatus = "[+] Zoom API: Enabled"
	}
	zoomLabel := widget.NewLabel(zoomStatus)

	// Create buttons with icons
	joinBtn := widget.NewButtonWithIcon("Join Current Class", theme.MediaPlayIcon(), func() {
		a.scheduler.JoinCurrentClass()
	})

	scheduleBtn := widget.NewButtonWithIcon("Show Schedule", theme.ListIcon(), func() {
		a.showScheduleDialog()
	})

	closeZoomBtn := widget.NewButtonWithIcon("Close All Zoom", theme.CancelIcon(), func() {
		a.scheduler.CloseAllZoomWindows()
		a.statusChan <- "Closed all Zoom windows"
	})

	setupBtn := widget.NewButtonWithIcon("Setup Zoom API", theme.SettingsIcon(), func() {
		a.showSetupDialog()
	})

	restartBtn := widget.NewButtonWithIcon("Restart Scheduler", theme.ViewRefreshIcon(), func() {
		a.scheduler.Stop()
		time.Sleep(500 * time.Millisecond)
		a.scheduler.Start()
		a.statusChan <- "Scheduler restarted"
	})

	// Current class info
	currentClassLabel := widget.NewLabel("")
	go func() {
		for {
			currentClass := a.scheduler.CheckCurrentClass()
			if currentClass != nil {
				currentClassLabel.SetText(fmt.Sprintf("> Current: %s", currentClass.Subject))
			} else {
				currentClassLabel.SetText("No class in session")
			}
			time.Sleep(30 * time.Second)
		}
	}()

	// Layout
	header := container.NewVBox(
		titleLabel,
		subtitleLabel,
		widget.NewSeparator(),
	)

	statusBox := container.NewVBox(
		mongoLabel,
		zoomLabel,
		currentClassLabel,
		widget.NewSeparator(),
		a.statusLabel,
	)

	buttonGrid := container.NewGridWithColumns(2,
		joinBtn,
		scheduleBtn,
		closeZoomBtn,
		setupBtn,
	)

	content := container.NewVBox(
		header,
		statusBox,
		widget.NewSeparator(),
		buttonGrid,
		widget.NewSeparator(),
		restartBtn,
	)

	// Add padding
	paddedContent := container.NewPadded(content)

	a.mainWindow.SetContent(paddedContent)
	a.mainWindow.Resize(fyne.NewSize(400, 450))
	a.mainWindow.CenterOnScreen()
}

// showScheduleDialog shows the weekly schedule in a dialog
func (a *WindowApplication) showScheduleDialog() {
	cfg := a.scheduler.GetConfig()
	days := []string{"Monday", "Tuesday", "Wednesday", "Thursday", "Friday"}

	var scheduleText strings.Builder
	for _, day := range days {
		scheduleText.WriteString(fmt.Sprintf("\n%s:\n", day))
		hasClasses := false
		for _, class := range cfg.Classes {
			if class.Day == day && class.IsEnabled {
				hasClasses = true
				scheduleText.WriteString(fmt.Sprintf("  %s - %s\n", class.Time, class.Subject))
			}
		}
		if !hasClasses {
			scheduleText.WriteString("  (no classes)\n")
		}
	}

	content := widget.NewLabel(scheduleText.String())
	content.Wrapping = fyne.TextWrapWord

	scroll := container.NewVScroll(content)
	scroll.SetMinSize(fyne.NewSize(350, 400))

	dialog.ShowCustom("Weekly Schedule", "Close", scroll, a.mainWindow)
}

// showSetupDialog displays a dialog for configuring Zoom credentials
func (a *WindowApplication) showSetupDialog() {
	if a.mongoClient == nil {
		dialog.ShowError(fmt.Errorf("MongoDB connection required for Zoom setup"), a.mainWindow)
		return
	}

	// Create form fields
	clientIDEntry := widget.NewEntry()
	clientIDEntry.SetPlaceHolder("Your Zoom Client ID")

	clientSecretEntry := widget.NewPasswordEntry()
	clientSecretEntry.SetPlaceHolder("Your Zoom Client Secret")

	accountIDEntry := widget.NewEntry()
	accountIDEntry.SetPlaceHolder("Your Zoom Account ID")

	instructions := widget.NewLabel("Get credentials from marketplace.zoom.us\nCreate a Server-to-Server OAuth app\nAdd scopes: user:read, meeting:read")
	instructions.Wrapping = fyne.TextWrapWord

	form := container.NewVBox(
		instructions,
		widget.NewSeparator(),
		widget.NewLabel("Client ID:"),
		clientIDEntry,
		widget.NewLabel("Client Secret:"),
		clientSecretEntry,
		widget.NewLabel("Account ID:"),
		accountIDEntry,
	)

	dialog.ShowCustomConfirm("Zoom OAuth Setup", "Save", "Cancel", form, func(confirmed bool) {
		if !confirmed {
			return
		}

		clientID := strings.TrimSpace(clientIDEntry.Text)
		clientSecret := strings.TrimSpace(clientSecretEntry.Text)
		accountID := strings.TrimSpace(accountIDEntry.Text)

		if clientID == "" || clientSecret == "" || accountID == "" {
			a.statusChan <- "Error: All fields are required"
			return
		}

		go func() {
			a.statusChan <- "Saving Zoom configuration..."

			if err := a.mongoClient.SetupZoomConfig(clientID, clientSecret, accountID); err != nil {
				a.statusChan <- fmt.Sprintf("Failed: %v", err)
				return
			}

			if err := a.mongoClient.SetupDefaultTimetable(); err != nil {
				a.statusChan <- fmt.Sprintf("Timetable: %v", err)
			}

			cfg := a.mongoClient.LoadConfig()
			a.scheduler.UpdateConfig(cfg)

			if err := a.scheduler.SetupZoomOAuth(); err != nil {
				a.statusChan <- fmt.Sprintf("OAuth: %v", err)
			} else {
				a.statusChan <- "Zoom configured successfully!"
			}
		}()
	}, a.mainWindow)
}

// startStatusMonitor starts monitoring status updates
func (a *WindowApplication) startStatusMonitor() {
	go func() {
		for msg := range a.statusChan {
			a.statusLabel.SetText(fmt.Sprintf("Status: %s", msg))
		}
	}()
}

// ============================================================================
// Legacy Application (kept for backward compatibility, but deprecated)
// ============================================================================

// Application represents the legacy UI application (deprecated)
type Application struct {
	app         fyne.App
	mainWindow  fyne.Window
	scheduler   *scheduler.Manager
	statusChan  chan string
	statusLabel *widget.Label
	mongoClient *mongodb.Client
}

// NewApplication creates a new UI application (deprecated - use NewWindowApplication)
func NewApplication() *Application {
	logger.Verbose("Warning: NewApplication is deprecated, use NewWindowApplication instead")
	myApp := app.NewWithID("com.student.zooomscheduler")
	cfg := config.LoadConfig()
	statusChan := make(chan string, 10)
	manager := scheduler.NewManager(cfg, statusChan)
	mainWindow := myApp.NewWindow("Zoom Class Scheduler (Legacy)")

	return &Application{
		app:         myApp,
		mainWindow:  mainWindow,
		mongoClient: nil,
		scheduler:   manager,
		statusChan:  statusChan,
	}
}

// NewApplicationWithMongoDB creates a new UI application with MongoDB support (deprecated)
func NewApplicationWithMongoDB(mongoClient *mongodb.Client) *Application {
	logger.Verbose("Warning: NewApplicationWithMongoDB is deprecated, use NewWindowApplication instead")
	myApp := app.NewWithID("com.student.zooomscheduler")
	cfg := mongoClient.LoadConfig()
	statusChan := make(chan string, 10)
	mongoAdapter := &MongoDBAdapter{client: mongoClient}
	manager := scheduler.NewManagerWithMongoDB(cfg, statusChan, mongoAdapter)
	mainWindow := myApp.NewWindow("Zoom Class Scheduler (Legacy)")

	return &Application{
		app:         myApp,
		mainWindow:  mainWindow,
		mongoClient: mongoClient,
		scheduler:   manager,
		statusChan:  statusChan,
	}
}

// Run starts the legacy UI application
func (a *Application) Run() {
	a.statusLabel = widget.NewLabel("Status: Ready")

	content := container.NewVBox(
		widget.NewLabel("[!] Legacy Mode - Use 'wannasleep -w' instead"),
		a.statusLabel,
		widget.NewButton("Join Current Class", func() {
			a.scheduler.JoinCurrentClass()
		}),
		widget.NewButton("Close Zoom", func() {
			a.scheduler.CloseAllZoomWindows()
		}),
	)

	a.mainWindow.SetContent(content)
	a.mainWindow.Resize(fyne.NewSize(300, 200))
	a.scheduler.Start()

	go func() {
		for msg := range a.statusChan {
			a.statusLabel.SetText(msg)
		}
	}()

	a.app.Run()
}

// openConfigFile opens the configuration file with the default editor
func openConfigFile() {
	configFile := "class_config.json"
	switch runtime.GOOS {
	case "windows":
		exec.Command("notepad", configFile).Start()
	case "darwin":
		exec.Command("open", "-t", configFile).Start()
	default:
		exec.Command("xdg-open", configFile).Start()
	}
}
