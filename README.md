# WannaSleep

Automatic Zoom class scheduler that joins your online classes on time.

## Overview

WannaSleep is a cross-platform application that automatically joins Zoom meetings based on your class schedule. It supports smart meeting detection via the Zoom API, allowing it to wait if you're already in a meeting before joining a new class.

## Features

- **Automatic Class Joining** - Opens Zoom links at scheduled times
- **Smart Meeting Detection** - Uses Zoom API to check if you're in a meeting before joining another
- **Delayed Join** - If busy, retries every 2 minutes until you're free
- **Web Dashboard** - Manage your schedule from a Next.js web interface
- **Remote Control** - Queue actions from your phone via the web interface
- **Cross-Platform** - Works on Windows, macOS, and Linux
- **Multi-Device Support** - Unique device IDs allow multiple devices with separate configurations

## Requirements

- Go 1.21 or higher
- MongoDB 4.4 or higher (local or Atlas)
- Node.js 18 or higher (for the web frontend)

## Installation

### Build from Source

```bash
git clone https://github.com/yourusername/wannasleep.git
cd wannasleep
go build -o wannasleep .
```

### Run

```bash
# Terminal mode (default)
./wannasleep

# Window/GUI mode
./wannasleep -w

# Show all options
./wannasleep --help
```

## Usage

### Command Line Options

| Flag | Description |
|------|-------------|
| (none) | Run in terminal mode with interactive menu |
| `-w, --window` | Run in window/GUI mode |
| `-v, --verbose` | Enable verbose logging |
| `--set-config PATH` | Set custom config file path |
| `--set-zoom` | Configure Zoom API credentials |
| `--id` | Display unique device ID |
| `--version` | Show version information |
| `--help` | Show help message |

### Terminal Mode

The default mode provides an interactive terminal interface with options to:

- Join current class
- View today's or the week's schedule
- Close all Zoom windows
- Check Zoom API status
- Configure Zoom credentials
- Restart the scheduler

### Device ID

Each installation generates a unique device ID used to sync with the web dashboard:

```bash
./wannasleep --id
# Output: ws-abc123def456
```

Use this ID in the web dashboard to manage your device's schedule.

## Web Dashboard Setup

```bash
cd frontend
npm install
```

Create `.env.local`:

```env
MONGODB_URI=mongodb://localhost:27017/zoomlogger
```

Start the development server:

```bash
npm run dev
```

Access the dashboard at `http://localhost:3000`

## MongoDB Setup

### Local Installation

```bash
# Ubuntu/Debian
sudo apt update
sudo apt install mongodb
sudo systemctl start mongodb
```

### Docker

```bash
docker run -d -p 27017:27017 --name mongodb mongo:latest
```

### MongoDB Atlas

1. Create an account at [MongoDB Atlas](https://www.mongodb.com/atlas)
2. Create a free cluster
3. Get your connection string and set it as `MONGODB_URI`

## Zoom API Integration

For smart meeting detection, configure a Server-to-Server OAuth app:

1. Go to [Zoom Marketplace](https://marketplace.zoom.us/)
2. Click Develop > Build App
3. Choose Server-to-Server OAuth
4. Add scopes: `user:read`, `meeting:read`
5. Copy Client ID, Client Secret, and Account ID
6. Run `./wannasleep --set-zoom` to configure

## Project Structure

```
wannasleep/
├── main.go                 # Application entry point
├── class_config.json       # Local configuration fallback
├── internal/
│   ├── config/             # Configuration management
│   ├── logger/             # Logging utilities
│   ├── mongodb/            # Database client
│   ├── scheduler/          # Class scheduling logic
│   ├── storage/            # Persistent local storage
│   ├── tui/                # Terminal user interface
│   ├── ui/                 # Window/GUI interface
│   └── zoom/               # Zoom API client
└── frontend/               # Next.js web dashboard
    ├── src/
    │   ├── app/            # Next.js app router
    │   ├── components/     # React components
    │   ├── contexts/       # React contexts
    │   └── lib/            # Database utilities
    └── package.json
```

## Configuration

### Environment Variables

| Variable | Description | Default |
|----------|-------------|---------|
| `MONGODB_URI` | MongoDB connection string | `mongodb://localhost:27017` |

### Local Config File

If MongoDB is unavailable, the application falls back to `class_config.json`:

```json
{
  "classes": [
    {
      "day": "Monday",
      "time": "09:00",
      "subject": "Mathematics",
      "link": "https://zoom.us/j/123456789",
      "is_enabled": true
    }
  ],
  "default_link": "https://zoom.us/j/default",
  "zoom_api": {
    "enabled": false,
    "client_id": "",
    "client_secret": "",
    "account_id": ""
  }
}
```

## Request Queue

The web dashboard allows you to queue remote commands:

- **Close Zoom** - Closes all Zoom windows on the device
- **Join Current Class** - Joins the class currently in session

The desktop application polls for pending requests every 30 seconds.

## Data Storage

Application data is stored in:

- **Linux**: `~/.local/share/wannasleep/`
- **macOS**: `~/Library/Application Support/wannasleep/`
- **Windows**: `%APPDATA%\wannasleep\`

## License

MIT License
