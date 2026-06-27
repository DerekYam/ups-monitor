package main

import (
	"context"
	"ups-monitor/api"

	wailsRuntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

type App struct {
	ctx       context.Context
	handler   *api.Handler
	version   string
	minimized bool
}

func NewApp(version string, minimized bool) *App {
	return &App{
		handler:   api.NewHandler(),
		version:   version,
		minimized: minimized,
	}
}

func (a *App) Startup(ctx context.Context) {
	a.ctx = ctx
	a.handler.Startup(ctx, a.version)
	if a.minimized {
		wailsRuntime.WindowHide(ctx)
	}
}

func (a *App) Shutdown(ctx context.Context) {
	a.handler.Shutdown()
}

// Ctx returns the app context, used by the system tray.
func (a *App) Ctx() context.Context { return a.ctx }

// Bindings — expose to frontend
func (a *App) GetDashboard() *api.DashboardResponse { return a.handler.GetDashboard() }
func (a *App) GetHistory(hours int) interface{}     { return a.handler.GetHistory(hours) }
func (a *App) GetAlerts(level string, page, pageSize int) *api.AlertPage {
	return a.handler.GetAlerts(level, page, pageSize)
}
func (a *App) AutoConnect() error { return a.handler.AutoConnect() }
