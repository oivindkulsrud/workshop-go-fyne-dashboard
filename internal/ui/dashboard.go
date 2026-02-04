package ui

import (
	"workshop-go-fyne-dashboard/internal/config"
	"workshop-go-fyne-dashboard/internal/services"
	"workshop-go-fyne-dashboard/internal/widgets"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
)

// Dashboard holds all widgets and the main UI structure
type Dashboard struct {
	timeWidget    *widgets.TimeWidget
	weatherWidget *widgets.WeatherWidget
	rssWidget     *widgets.RSSWidget
	container     *fyne.Container
}

// NewDashboard creates a new dashboard with all widgets
func NewDashboard(cfg *config.Config) *Dashboard {
	// Create services
	weatherService := services.NewWeatherService(cfg.WeatherLatitude, cfg.WeatherLongitude)
	rssService := services.NewRSSService(cfg.RSSFeedURL)

	// Create widgets
	timeWidget := widgets.NewTimeWidget()
	weatherWidget := widgets.NewWeatherWidget(weatherService, cfg.WeatherRefreshInterval)
	rssWidget := widgets.NewRSSWidget(rssService, cfg.RSSRefreshInterval)

	// Create left column with time and weather
	leftColumn := container.NewVBox(
		timeWidget,
		container.NewPadded(container.NewVBox()), // Spacer
		weatherWidget,
	)

	// Create right column with RSS feed (use NewMax to expand to fill available space)
	rightColumn := container.NewMax(
		rssWidget,
	)

	// Create two-column layout with split
	split := container.NewHSplit(
		container.NewPadded(leftColumn),
		container.NewPadded(rightColumn),
	)
	split.Offset = 0.35 // 35% left, 65% right

	// Add padding around the entire dashboard
	mainContainer := container.NewPadded(split)

	return &Dashboard{
		timeWidget:    timeWidget,
		weatherWidget: weatherWidget,
		rssWidget:     rssWidget,
		container:     mainContainer,
	}
}

// GetContainer returns the dashboard container
func (d *Dashboard) GetContainer() *fyne.Container {
	return d.container
}

// Stop stops all widgets' background tasks
func (d *Dashboard) Stop() {
	d.timeWidget.Stop()
	d.weatherWidget.Stop()
	d.rssWidget.Stop()
}

// MinSize returns the minimum size for the dashboard
func (d *Dashboard) MinSize() fyne.Size {
	return fyne.NewSize(800, 600)
}

// GetTheme returns the theme for the dashboard
func GetTheme() fyne.Theme {
	return theme.DefaultTheme()
}
