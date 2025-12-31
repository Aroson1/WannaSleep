package main

import (
	"fmt"
	"os"
	"strings"

	"zoom-scheduler/internal/logger"
	"zoom-scheduler/internal/storage"
	"zoom-scheduler/internal/tui"
	"zoom-scheduler/internal/ui"
)

func main() {
	// Initialize storage first
	store := storage.GetStorage()

	// Parse command line arguments
	args := os.Args[1:]
	
	// Check for flags
	var (
		windowMode  = false
		verboseMode = false
		showHelp    = false
		showVersion = false
		showID      = false
		setConfig   = ""
		setZoomAPI  = false
	)

	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch arg {
		case "-w", "--window", "-window":
			windowMode = true
		case "-v", "--verbose", "-verbose":
			verboseMode = true
		case "-h", "--help", "-help", "help":
			showHelp = true
		case "--version":
			showVersion = true
		case "--id", "-id", "--show-id":
			showID = true
		case "--set-config", "-set-config":
			if i+1 < len(args) {
				setConfig = args[i+1]
				i++
			} else {
				fmt.Println("Error: --set-config requires a path argument")
				os.Exit(1)
			}
		case "--set-zoom", "-set-zoom", "--setup-zoom":
			setZoomAPI = true
		default:
			if strings.HasPrefix(arg, "--set-config=") {
				setConfig = strings.TrimPrefix(arg, "--set-config=")
			}
		}
	}

	// Set verbose mode
	logger.SetVerbose(verboseMode)
	if verboseMode {
		store.SetVerboseMode(true)
	}

	// Handle simple commands
	if showVersion {
		tui.ShowVersion()
		return
	}

	if showHelp {
		showFullHelp()
		return
	}

	if showID {
		fmt.Printf("Unique ID: %s\n", store.GetUniqueID())
		fmt.Printf("Data Path: %s\n", store.GetDataPath())
		return
	}

	if setConfig != "" {
		if err := store.SetConfigPath(setConfig); err != nil {
			fmt.Printf("Error setting config path: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("Config path set to: %s\n", setConfig)
		return
	}

	if setZoomAPI {
		runZoomSetup()
		return
	}

	// Run the appropriate mode
	if windowMode {
		runWindowMode()
	} else {
		runTerminalMode(verboseMode)
	}
}

func runTerminalMode(verbose bool) {
	app := tui.NewTerminalApp()
	app.SetVerbose(verbose)
	app.Run()
}

func runWindowMode() {
	app := ui.NewWindowApplication()
	app.Run()
}

func runZoomSetup() {
	store := storage.GetStorage()
	
	fmt.Println("\n[>]  Zoom OAuth Setup")
	fmt.Println("─────────────────────────────────────")
	fmt.Println("Get your credentials from: https://marketplace.zoom.us/")
	fmt.Println("Create a Server-to-Server OAuth app with scopes: user:read, meeting:read")
	fmt.Println()

	var clientID, clientSecret, accountID string

	fmt.Print("Client ID: ")
	fmt.Scanln(&clientID)

	fmt.Print("Client Secret: ")
	fmt.Scanln(&clientSecret)

	fmt.Print("Account ID: ")
	fmt.Scanln(&accountID)

	if clientID == "" || clientSecret == "" || accountID == "" {
		fmt.Println("Error: All fields are required")
		os.Exit(1)
	}

	if err := store.SetZoomAPI(clientID, clientSecret, accountID); err != nil {
		fmt.Printf("Error saving Zoom config: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("[+] Zoom API credentials saved successfully!")
}

func showFullHelp() {
	fmt.Println()
	fmt.Println("\033[1;36mWannaSleep\033[0m - Automatic Zoom Class Scheduler")
	fmt.Println("\033[2mWhen waking up for classes is just too much...\033[0m")
	fmt.Println()
	fmt.Println("\033[1mUSAGE:\033[0m")
	fmt.Println("  wannasleep [flags]")
	fmt.Println()
	fmt.Println("\033[1mMODES:\033[0m")
	fmt.Println("  \033[32m(default)\033[0m         Run in terminal mode with interactive menu")
	fmt.Println("  \033[32m-w, --window\033[0m      Run in window/GUI mode")
	fmt.Println()
	fmt.Println("\033[1mSETTINGS:\033[0m")
	fmt.Println("  \033[32m--set-config PATH\033[0m Set the path to class_config.json")
	fmt.Println("  \033[32m--set-zoom\033[0m        Configure Zoom API credentials")
	fmt.Println("  \033[32m--id\033[0m              Show your unique device ID")
	fmt.Println()
	fmt.Println("\033[1mOPTIONS:\033[0m")
	fmt.Println("  \033[32m-v, --verbose\033[0m     Enable verbose logging (shows all debug messages)")
	fmt.Println("  \033[32m--version\033[0m         Show version information")
	fmt.Println("  \033[32m-h, --help\033[0m        Show this help message")
	fmt.Println()
	fmt.Println("\033[1mEXAMPLES:\033[0m")
	fmt.Println("  wannasleep                        Run in terminal mode")
	fmt.Println("  wannasleep -w                     Run in window mode")
	fmt.Println("  wannasleep --verbose              Run with debug logging")
	fmt.Println("  wannasleep --set-config ~/my.json Set config file path")
	fmt.Println("  wannasleep --set-zoom             Configure Zoom API")
	fmt.Println("  wannasleep --id                   Show unique device ID")
	fmt.Println()
	fmt.Println("\033[1mDATA LOCATION:\033[0m")
	fmt.Printf("  %s\n", storage.GetStorage().GetAppDataDir())
	fmt.Println()
}
