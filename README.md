# Fyne Dashboard

A desktop dashboard application built with Fyne that displays current time, weather, and NRK news feed in a clean two-column layout.

## Features

- **Current Time Display**: Auto-updating clock showing time and date (updates every second)
- **Weather**: Real-time weather information from Open-Meteo API (temperature, wind speed, and condition, updates every 10 minutes)
- **NRK News Feed**: Latest 20 news headlines from NRK's RSS feed with clickable headlines (updates every 5 minutes)
- **Two-Column Layout**: Time and weather on the left, news feed on the right

## Quick Start

The easiest way to build and run the dashboard:

```bash
# First time setup (installs dependencies)
make setup

# Build and run
make run
```

**Note**: The app works out of the box with default weather location (Oslo). To customize the location, see the Configuration section below.

## Makefile Targets

```bash
make help                # Show all available commands
make build               # Build the dashboard application
make run                 # Build and run the dashboard
make deps                # Install Go dependencies
make install-system-deps # Install system dependencies (requires sudo)
make setup               # Complete setup (system + Go deps)
make clean               # Remove build artifacts
```

## Prerequisites

### Go
This project uses Go 1.25.6 (managed via mise). If you don't have Go installed:

**Using mise (recommended)**:
```bash
mise use go
```

**Manual installation**:
- Download from https://go.dev/dl/
- Or on Ubuntu/Debian: `sudo apt install golang-go`

### System Dependencies (Linux)
Fyne requires X11 development libraries:

```bash
sudo apt-get install libgl1-mesa-dev xorg-dev
```

For other Linux distributions, you may need equivalent packages:
- Fedora/RHEL: `sudo dnf install libX11-devel libXcursor-devel libXrandr-devel libXinerama-devel libXi-devel mesa-libGL-devel libXxf86vm-devel`
- Arch: `sudo pacman -S xorg-server-devel libxi libxcursor libxrandr libxinerama`

### Weather Location (Optional)
The app uses Open-Meteo API (no API key required) and defaults to Oslo coordinates. To change the location:

1. Find your coordinates at https://www.latlong.net/
2. Create `.env` file: `cp .env.example .env`
3. Update `WEATHER_LATITUDE` and `WEATHER_LONGITUDE` in `.env`

## Installation

### Using Makefile (Recommended)

```bash
# Complete setup in one command
make setup
```

This will:
1. Install system dependencies (requires sudo)
2. Install Go dependencies

### Manual Installation

If you prefer to install manually:

1. **Install system dependencies**:
```bash
sudo apt-get update
sudo apt-get install -y libgl1-mesa-dev xorg-dev
```

2. **Install Go dependencies**:
```bash
go mod download
go mod tidy
```

3. **Configure weather location (optional)**:
```bash
# Copy the example environment file
cp .env.example .env

# Edit .env and update the coordinates for your location
nano .env  # or use your preferred editor
```

Your `.env` file should look like:
```
WEATHER_LATITUDE=59.91
WEATHER_LONGITUDE=10.75
```

## Building

### Using Makefile (Recommended)

```bash
make build
```

### Manual Build

```bash
go build -o dashboard
```

This will create an executable named `dashboard` in the current directory.

## Running

### Using Makefile (Recommended)

```bash
make run
```

This will build and run the dashboard in one command.

### Manual Run

```bash
./dashboard
```

The application window will open with:
- **Left side**: Current time and Oslo weather
- **Right side**: NRK news feed with clickable links

## Project Structure

```
workshop-go-fyne-dashboard/
├── main.go                          # Application entry point
├── Makefile                         # Build automation
├── go.mod                           # Go module definition
├── go.sum                           # Go dependencies checksums
├── .env                             # Environment variables (not in git)
├── .env.example                     # Environment template
├── .gitignore                       # Git ignore rules
├── mise.toml                        # Go version configuration
├── README.md                        # This file
└── internal/
    ├── config/
    │   └── config.go                # Configuration management
    ├── services/
    │   ├── weather_service.go       # OpenWeatherMap API client
    │   └── rss_service.go           # RSS feed parser (using gofeed)
    ├── widgets/
    │   ├── time_widget.go           # Time display widget
    │   ├── weather_widget.go        # Weather display widget
    │   └── rss_widget.go            # RSS feed list widget
    └── ui/
        └── dashboard.go             # Main dashboard layout
```

## Dependencies

- **fyne.io/fyne/v2** - Cross-platform GUI framework
- **github.com/mmcdole/gofeed** - RSS/Atom feed parser
- **github.com/joho/godotenv** - Environment variable loader

## Configuration

The application uses these refresh intervals (configurable in `internal/config/config.go`):
- Time: 1 second
- Weather: 10 minutes
- RSS Feed: 5 minutes

To change the weather location, either:
1. Set `WEATHER_LATITUDE` and `WEATHER_LONGITUDE` in `.env` file, or
2. Edit the default values in `internal/config/config.go`:
```go
latitude := 59.91   // Your latitude
longitude := 10.75  // Your longitude
```

## Troubleshooting

### Build fails with "X11/Xcursor/Xcursor.h: No such file or directory"
- Install the required X11 development libraries (see Prerequisites section)

### Weather shows "Unable to fetch weather"
- Check your internet connection
- Verify the coordinates in your `.env` file are valid (latitude: -90 to 90, longitude: -180 to 180)
- Check Open-Meteo service status at https://open-meteo.com/

### RSS feed shows "Unable to load RSS feed"
- Check your internet connection
- The NRK RSS feed URL may have changed - verify at https://www.nrk.no/nyheter/siste.rss

### Window doesn't open or crashes on startup
- Ensure you have a working X11 display server
- Try running with `DISPLAY=:0 ./dashboard` if needed

## Development

### Running in development mode
```bash
go run main.go
```

### Running tests
```bash
go test ./...
```

### Code formatting
```bash
go fmt ./...
```

## License

This is a workshop project for learning Fyne and Go development.

## Credits

- Built with [Fyne](https://fyne.io/) - A cross-platform GUI framework
- Weather data from [Open-Meteo](https://open-meteo.com/) - Free weather API
- News feed from [NRK](https://www.nrk.no/)
