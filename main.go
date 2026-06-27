package main

import (
	"context"
	"embed"
	"flag"
	"log"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
)

//go:embed all:frontend/dist
var assets embed.FS

const version = "1.0.0"

func main() {
	minimized := flag.Bool("minimized", false, "Start with the main window hidden")
	flag.Parse()

	app := NewApp(version, *minimized)

	startTray(func() context.Context { return app.Ctx() })

	err := wails.Run(&options.App{
		Title:             "UPS Monitor",
		Width:             1280,
		Height:            960,
		MinWidth:          1024,
		MinHeight:         720,
		HideWindowOnClose: true,
		AssetServer: &assetserver.Options{
			Assets: assets,
		},
		OnStartup:  app.Startup,
		OnShutdown: app.Shutdown,
		Bind: []interface{}{
			app,
		},
	})
	if err != nil {
		log.Fatal(err)
	}
}
