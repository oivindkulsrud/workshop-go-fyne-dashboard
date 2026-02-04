package widgets

import (
	"fmt"
	"net/url"
	"time"

	"workshop-go-fyne-dashboard/internal/services"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

// RSSWidget displays RSS feed items with auto-update
type RSSWidget struct {
	widget.BaseWidget
	service     *services.RSSService
	items       []services.RSSItem
	list        *widget.List
	statusLabel *widget.Label
	ticker      *time.Ticker
	container   *fyne.Container
	refreshRate time.Duration
}

// NewRSSWidget creates a new RSS widget
func NewRSSWidget(service *services.RSSService, refreshRate time.Duration) *RSSWidget {
	w := &RSSWidget{
		service:     service,
		items:       []services.RSSItem{},
		statusLabel: widget.NewLabel("Loading..."),
		refreshRate: refreshRate,
	}
	w.ExtendBaseWidget(w)

	// Create list widget
	w.list = widget.NewList(
		func() int {
			return len(w.items)
		},
		func() fyne.CanvasObject {
			return widget.NewHyperlink("", nil)
		},
		func(id widget.ListItemID, item fyne.CanvasObject) {
			link := item.(*widget.Hyperlink)
			if id < len(w.items) {
				rssItem := w.items[id]
				link.SetText(rssItem.Title)
				if parsedURL, err := url.Parse(rssItem.Link); err == nil {
					link.SetURL(parsedURL)
				}
			}
		},
	)

	// Create container with title
	titleLabel := widget.NewLabelWithStyle("NRK News Feed", fyne.TextAlignCenter, fyne.TextStyle{Bold: true})

	w.container = container.NewBorder(
		container.NewVBox(titleLabel, widget.NewSeparator(), w.statusLabel),
		nil,
		nil,
		nil,
		container.NewScroll(w.list),
	)

	// Initial fetch
	go w.fetchFeed()

	// Start ticker for periodic updates
	w.ticker = time.NewTicker(refreshRate)
	go func() {
		for range w.ticker.C {
			w.fetchFeed()
		}
	}()

	return w
}

func (w *RSSWidget) fetchFeed() {
	items, err := w.service.FetchFeed()
	if err != nil {
		fyne.Do(func() {
			w.statusLabel.SetText("Unable to load RSS feed")
		})
		return
	}

	fyne.Do(func() {
		w.items = items
		w.statusLabel.SetText(fmt.Sprintf("Last updated: %s", time.Now().Format("15:04:05")))
		w.list.Refresh()
	})
}

// CreateRenderer returns the widget renderer
func (w *RSSWidget) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(w.container)
}

// Stop stops the ticker
func (w *RSSWidget) Stop() {
	if w.ticker != nil {
		w.ticker.Stop()
	}
}
