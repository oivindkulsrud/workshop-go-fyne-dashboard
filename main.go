package main

import (
	"log"

	"workshop-go-fyne-dashboard/internal/config"
	"workshop-go-fyne-dashboard/internal/ui"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
)

func main() {
	// Load configuration
	cfg, _ := config.Load()

	// Create Fyne application
	myApp := app.New()
	myApp.Settings().SetTheme(ui.GetTheme())

	// Create main window
	myWindow := myApp.NewWindow("Dashboard")
	myWindow.Resize(fyne.NewSize(1024, 768))
	myWindow.CenterOnScreen()

	// Create dashboard
	dashboard := ui.NewDashboard(cfg)

	// Set content
	myWindow.SetContent(dashboard.GetContainer())

	// Handle window close
	myWindow.SetOnClosed(func() {
		log.Println("Stopping dashboard widgets...")
		dashboard.Stop()
	})

	// Show window and run
	myWindow.ShowAndRun()
}
