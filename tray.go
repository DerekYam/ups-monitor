//go:build windows

package main

import (
	"context"
	_ "embed"
	"runtime"
	"time"

	"github.com/getlantern/systray"
	wailsRuntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

//go:embed build/windows/icon.ico
var trayIcon []byte

// startTray launches the system tray icon in a background goroutine.
func startTray(ctxFn func() context.Context) {
	go func() {
		runtime.LockOSThread()
		systray.Run(func() {
			systray.SetIcon(trayIcon)
			systray.SetTooltip("UPS Monitor")

			showItem := systray.AddMenuItem("Show", "Show UPS Monitor window")
			systray.AddSeparator()
			quitItem := systray.AddMenuItem("Quit", "Quit UPS Monitor")

			go func() {
				for range showItem.ClickedCh {
					if ctx := ctxFn(); ctx != nil {
						wailsRuntime.WindowShow(ctx)
					}
				}
			}()
			go func() {
				for range quitItem.ClickedCh {
					if ctx := ctxFn(); ctx != nil {
						wailsRuntime.Quit(ctx)
					}
				}
			}()
		}, nil)
	}()
	time.Sleep(200 * time.Millisecond)
}
