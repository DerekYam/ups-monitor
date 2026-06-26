package main

import (
	"context"
	"ups-monitor/api"
)

type App struct {
	ctx     context.Context
	handler *api.Handler
}

func NewApp() *App {
	return &App{
		handler: api.NewHandler(),
	}
}

func (a *App) Startup(ctx context.Context) {
	a.ctx = ctx
	a.handler.Startup(ctx)
}

func (a *App) Shutdown(ctx context.Context) {
	a.handler.Shutdown()
}

// Bindings — expose to frontend
func (a *App) GetDashboard() *api.DashboardResponse { return a.handler.GetDashboard() }
func (a *App) GetHistory(hours int) interface{}     { return a.handler.GetHistory(hours) }
func (a *App) GetAlerts(level string, page, pageSize int) *api.AlertPage {
	return a.handler.GetAlerts(level, page, pageSize)
}
func (a *App) GetSerialPorts() []string            { return a.handler.GetSerialPorts() }
func (a *App) Connect(port string, baud int) error     { return a.handler.Connect(port, baud) }
func (a *App) ConnectHID() error                       { return a.handler.ConnectHID() }
func (a *App) Disconnect() error                       { return a.handler.Disconnect() }
