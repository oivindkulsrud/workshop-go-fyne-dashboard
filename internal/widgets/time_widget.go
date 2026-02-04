package widgets

import (
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

// TimeWidget displays the current time with auto-update
type TimeWidget struct {
	widget.BaseWidget
	timeLabel *widget.Label
	dateLabel *widget.Label
	ticker    *time.Ticker
	container *fyne.Container
}

// NewTimeWidget creates a new time widget
func NewTimeWidget() *TimeWidget {
	w := &TimeWidget{
		timeLabel: widget.NewLabel(""),
		dateLabel: widget.NewLabel(""),
	}
	w.ExtendBaseWidget(w)

	// Set initial time
	w.updateTime()

	// Start ticker for updates
	w.ticker = time.NewTicker(1 * time.Second)
	go func() {
		for range w.ticker.C {
			w.updateTime()
		}
	}()

	// Style labels
	w.timeLabel.TextStyle = fyne.TextStyle{Bold: true}
	w.timeLabel.Alignment = fyne.TextAlignCenter

	w.dateLabel.Alignment = fyne.TextAlignCenter

	// Create container with title
	titleLabel := widget.NewLabelWithStyle("Current Time", fyne.TextAlignCenter, fyne.TextStyle{Bold: true})

	w.container = container.NewVBox(
		titleLabel,
		widget.NewSeparator(),
		w.timeLabel,
		w.dateLabel,
	)

	return w
}

func (w *TimeWidget) updateTime() {
	now := time.Now()
	timeText := now.Format("15:04:05")
	dateText := now.Format("Monday, Jan 2, 2006")

	fyne.Do(func() {
		w.timeLabel.SetText(timeText)
		w.dateLabel.SetText(dateText)
	})
}

// CreateRenderer returns the widget renderer
func (w *TimeWidget) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(w.container)
}

// Stop stops the ticker
func (w *TimeWidget) Stop() {
	if w.ticker != nil {
		w.ticker.Stop()
	}
}
