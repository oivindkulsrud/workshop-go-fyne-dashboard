package widgets

import (
	"fmt"
	"time"

	"workshop-go-fyne-dashboard/internal/services"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

// WeatherWidget displays weather information with auto-update
type WeatherWidget struct {
	widget.BaseWidget
	service        *services.WeatherService
	tempLabel      *widget.Label
	windLabel      *widget.Label
	conditionLabel *widget.Label
	statusLabel    *widget.Label
	lastUpdate     *widget.Label
	ticker         *time.Ticker
	container      *fyne.Container
	refreshRate    time.Duration
}

// NewWeatherWidget creates a new weather widget
func NewWeatherWidget(service *services.WeatherService, refreshRate time.Duration) *WeatherWidget {
	w := &WeatherWidget{
		service:        service,
		tempLabel:      widget.NewLabel("Loading..."),
		windLabel:      widget.NewLabel(""),
		conditionLabel: widget.NewLabel(""),
		statusLabel:    widget.NewLabel(""),
		lastUpdate:     widget.NewLabel(""),
		refreshRate:    refreshRate,
	}
	w.ExtendBaseWidget(w)

	// Style labels
	w.tempLabel.TextStyle = fyne.TextStyle{Bold: true}
	w.tempLabel.Alignment = fyne.TextAlignCenter

	w.windLabel.Alignment = fyne.TextAlignCenter

	w.conditionLabel.Alignment = fyne.TextAlignCenter

	w.statusLabel.Alignment = fyne.TextAlignCenter

	w.lastUpdate.Alignment = fyne.TextAlignCenter

	// Create container with title
	titleLabel := widget.NewLabelWithStyle("Weather", fyne.TextAlignCenter, fyne.TextStyle{Bold: true})

	w.container = container.NewVBox(
		titleLabel,
		widget.NewSeparator(),
		w.tempLabel,
		w.windLabel,
		w.conditionLabel,
		w.statusLabel,
		w.lastUpdate,
	)

	// Initial fetch
	go w.fetchWeather()

	// Start ticker for periodic updates
	w.ticker = time.NewTicker(refreshRate)
	go func() {
		for range w.ticker.C {
			w.fetchWeather()
		}
	}()

	return w
}

func (w *WeatherWidget) fetchWeather() {
	data, err := w.service.FetchWeather()
	if err != nil {
		fyne.Do(func() {
			w.tempLabel.SetText("N/A")
			w.windLabel.SetText("")
			w.conditionLabel.SetText("")
			w.statusLabel.SetText(err.Error())
			w.lastUpdate.SetText("")
		})
		return
	}

	fyne.Do(func() {
		w.tempLabel.SetText(fmt.Sprintf("%.1f°C", data.Temperature))
		w.windLabel.SetText(fmt.Sprintf("Wind: %.1f km/h", data.WindSpeed))
		w.conditionLabel.SetText(data.Condition)
		w.statusLabel.SetText("")
		w.lastUpdate.SetText(fmt.Sprintf("Updated: %s", time.Now().Format("15:04:05")))
	})
}

// CreateRenderer returns the widget renderer
func (w *WeatherWidget) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(w.container)
}

// Stop stops the ticker
func (w *WeatherWidget) Stop() {
	if w.ticker != nil {
		w.ticker.Stop()
	}
}
