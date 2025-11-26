package ui

import (
	"fmt"
	"log"
	"os/exec"
	"runtime"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"

	"zoom-scheduler/internal/config"
	"zoom-scheduler/internal/mongodb"
	"zoom-scheduler/internal/scheduler"
)

// MongoDBAdapter adapts MongoDB client to scheduler interface
type MongoDBAdapter struct {
	client *mongodb.Client
}

// GetPendingRequests adapts MongoDB requests to scheduler interface
func (m *MongoDBAdapter) GetPendingRequests() ([]scheduler.RequestQueue, error) {
	log.Printf("MongoDBAdapter: Fetching pending requests from MongoDB...")
	mongoRequests, err := m.client.GetPendingRequests()
	if err != nil {
		log.Printf("MongoDBAdapter: Error fetching requests: %v", err)
		return nil, err
	}

	log.Printf("MongoDBAdapter: Found %d MongoDB requests", len(mongoRequests))

	// Convert from MongoDB RequestQueue to scheduler RequestQueue
	result := make([]scheduler.RequestQueue, len(mongoRequests))
	for i, req := range mongoRequests {
		log.Printf("MongoDBAdapter: Converting request %d: ID=%s, Type=%s, Status=%s", i, req.ID, req.RequestType, req.Status)
		result[i] = scheduler.RequestQueue{
			ID:          req.ID,
			RequestType: req.RequestType,
			Status:      req.Status,
			CreatedAt:   req.CreatedAt,
		}
	}

	log.Printf("MongoDBAdapter: Returning %d converted requests", len(result))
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

// Application represents the main UI application
type Application struct {
	app         fyne.App
	mainWindow  fyne.Window
	scheduler   *scheduler.Manager
	statusChan  chan string
	statusLabel *widget.Label
	mongoClient *mongodb.Client
}

// NewApplication creates a new UI application
func NewApplication() *Application {
	myApp := app.NewWithID("com.student.zooomscheduler")

	// Load configuration
	cfg := config.LoadConfig()

	// Create status channel
	statusChan := make(chan string, 10)

	// Create schedule manager
	manager := scheduler.NewManager(cfg, statusChan)

	// Create the main window
	mainWindow := myApp.NewWindow("Zooom Class Scheduler")
	resourceIconPng, _ := fyne.LoadResourceFromPath("icon.png")
	mainWindow.SetIcon(resourceIconPng)
	mainWindow.Show()

	return &Application{
		app:         myApp,
		mainWindow:  mainWindow,
		mongoClient: nil,
		scheduler:   manager,
		statusChan:  statusChan,
	}
}

// NewApplicationWithMongoDB creates a new UI application with MongoDB support
func NewApplicationWithMongoDB(mongoClient *mongodb.Client) *Application {
	myApp := app.NewWithID("com.student.zooomscheduler")

	// Load configuration from MongoDB
	cfg := mongoClient.LoadConfig()

	// Create status channel
	statusChan := make(chan string, 10)

	// Create schedule manager with MongoDB support
	mongoAdapter := &MongoDBAdapter{client: mongoClient}
	manager := scheduler.NewManagerWithMongoDB(cfg, statusChan, mongoAdapter)

	// Create the main window
	mainWindow := myApp.NewWindow("Zooom Class Scheduler")
	resourceIconPng, _ := fyne.LoadResourceFromPath("icon.png")
	mainWindow.SetIcon(resourceIconPng)
	mainWindow.Show()

	return &Application{
		app:         myApp,
		mainWindow:  mainWindow,
		mongoClient: mongoClient,
		scheduler:   manager,
		statusChan:  statusChan,
	}
}

// Run starts the UI application
func (a *Application) Run() {
	a.setupUI()
	a.startStatusMonitor()

	// Start the scheduler automatically
	a.scheduler.Start()

	// Check for current class and join if one is in session
	go func() {
		time.Sleep(1 * time.Second) // Give the app time to initialize
		a.scheduler.JoinCurrentClass()
	}()

	// Show next few classes
	go func() {
		time.Sleep(2 * time.Second)
		a.scheduler.ShowUpcomingClasses()
	}()

	a.app.Run()
}

// setupUI creates and configures the user interface
func (a *Application) setupUI() {
	// Create status widget
	a.statusLabel = widget.NewLabel("Status: Ready")

	// Create buttons
	startBtn := widget.NewButton("Start Scheduler", func() {
		a.scheduler.Start()
	})

	stopBtn := widget.NewButton("Stop Scheduler", func() {
		a.scheduler.Stop()
	})

	joinCurrentBtn := widget.NewButton("Join Current Class", func() {
		a.scheduler.JoinCurrentClass()
	})

	showScheduleBtn := widget.NewButton("Show Schedule", func() {
		a.scheduler.ShowUpcomingClasses()
	})

	// Manual override button to close all Zoom windows
	closeZoomBtn := widget.NewButton("🚫 Close All Zoom Windows", func() {
		a.scheduler.CloseAllZoomWindows()
		a.statusChan <- "Attempted to close all Zoom windows"
	})

	// Setup button for MongoDB and OAuth
	setupBtn := widget.NewButton("⚙️ Setup Everything", func() {
		a.showSetupDialog()
	})

	// Create Zoom API status indicator
	cfg := a.scheduler.GetConfig()
	zoomStatus := "Zoom API: Disabled"
	if cfg.ZoomAPI.Enabled {
		zoomStatus = "Zoom API: Enabled ✓"
	}
	zoomStatusLabel := widget.NewLabel(zoomStatus)

	// Layout
	content := container.NewVBox(
		widget.NewLabel("Zoom Class Scheduler"),
		widget.NewSeparator(),
		a.statusLabel,
		zoomStatusLabel,
		widget.NewSeparator(),
		joinCurrentBtn,
		showScheduleBtn,
		widget.NewSeparator(),
		closeZoomBtn,
		setupBtn,
		widget.NewSeparator(),
		startBtn,
		stopBtn,
	)

	a.mainWindow.SetContent(content)
	a.mainWindow.Resize(fyne.NewSize(350, 500))
	a.mainWindow.CenterOnScreen()
}

// showSetupDialog displays a dialog for configuring Zoom credentials
func (a *Application) showSetupDialog() {
	if a.mongoClient == nil {
		a.statusChan <- "❌ MongoDB not available - cannot setup"
		return
	}

	// Instructions
	instructions := widget.NewRichTextFromMarkdown(`
**Get your Zoom OAuth credentials:**

1. Go to [Zoom Marketplace](https://marketplace.zoom.us/)
2. Click "Develop" → "Build App"
3. Choose "Server-to-Server OAuth" app type
4. Fill in app details and get your credentials below
5. Add these scopes: user:read, meeting:read

**Required Information:**`)

	// Create form fields
	clientIDEntry := widget.NewEntry()
	clientIDEntry.SetPlaceHolder("Your Zoom Client ID")

	clientSecretEntry := widget.NewPasswordEntry()
	clientSecretEntry.SetPlaceHolder("Your Zoom Client Secret")

	accountIDEntry := widget.NewEntry()
	accountIDEntry.SetPlaceHolder("Your Zoom Account ID")

	// Form
	form := container.NewVBox(
		instructions,
		widget.NewSeparator(),
		&widget.Form{
			Items: []*widget.FormItem{
				{Text: "Client ID:", Widget: clientIDEntry},
				{Text: "Client Secret:", Widget: clientSecretEntry},
				{Text: "Account ID:", Widget: accountIDEntry},
			},
		},
	)

	// Dialog
	dialog := dialog.NewCustomConfirm("Zoom OAuth Setup", "Setup", "Cancel", form, func(confirmed bool) {
		if !confirmed {
			return
		}

		clientID := strings.TrimSpace(clientIDEntry.Text)
		clientSecret := strings.TrimSpace(clientSecretEntry.Text)
		accountID := strings.TrimSpace(accountIDEntry.Text)

		if clientID == "" || clientSecret == "" || accountID == "" {
			a.statusChan <- "❌ All fields are required"
			return
		}

		go func() {
			a.statusChan <- "Setting up Zoom configuration..."

			// Setup Zoom config in MongoDB
			if err := a.mongoClient.SetupZoomConfig(clientID, clientSecret, accountID); err != nil {
				a.statusChan <- fmt.Sprintf("❌ Failed to save Zoom config: %v", err)
				return
			}

			// Setup MongoDB with default timetable
			if err := a.mongoClient.SetupDefaultTimetable(); err != nil {
				a.statusChan <- fmt.Sprintf("❌ MongoDB setup failed: %v", err)
			} else {
				a.statusChan <- "✅ Default timetable uploaded to MongoDB"
			}

			// Reload config and update scheduler
			cfg := a.mongoClient.LoadConfig()
			a.scheduler.UpdateConfig(cfg)

			// Setup Zoom OAuth
			if err := a.scheduler.SetupZoomOAuth(); err != nil {
				a.statusChan <- fmt.Sprintf("❌ Zoom OAuth setup failed: %v", err)
			}

			a.statusChan <- "✅ Setup completed! Check frontend at http://localhost:3000"
		}()

	}, a.mainWindow)

	dialog.Resize(fyne.NewSize(500, 400))
	dialog.Show()
}

// startStatusMonitor starts monitoring status updates
func (a *Application) startStatusMonitor() {
	go func() {
		for msg := range a.statusChan {
			a.statusLabel.SetText(fmt.Sprintf("Status: %s", msg))
		}
	}()
}

// openConfigFile opens the configuration file with the default editor
func (a *Application) openConfigFile() {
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
