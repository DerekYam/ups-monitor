package api

import (
	"context"
	"database/sql"
	"time"

	"ups-monitor/driver/hid"
	"ups-monitor/protocol"
	"ups-monitor/repository"
	"ups-monitor/serial"
	"ups-monitor/service"
)

type DashboardResponse struct {
	Status       *protocol.UPSStatus    `json:"status"`
	ActiveAlerts []repository.AlertEvent `json:"activeAlerts"`
	RecentEvents []repository.AlertEvent `json:"recentEvents"`
	Connected    bool                   `json:"connected"`
	PortName     string                 `json:"portName"`
}

type AlertPage struct {
	Alerts   []repository.AlertEvent `json:"alerts"`
	Total    int                     `json:"total"`
	Page     int                     `json:"page"`
	PageSize int                     `json:"pageSize"`
}

type Handler struct {
	ctx       context.Context
	poller    *service.Poller
	hidPoller *service.HIDPoller
	db        *sql.DB
	cancel    context.CancelFunc
}

func NewHandler() *Handler {
	return &Handler{}
}

func (h *Handler) Startup(ctx context.Context) {
	h.ctx, h.cancel = context.WithCancel(ctx)
	// DB and poller initialized by app, bound via SetPoller
}

func (h *Handler) SetDB(db *sql.DB) {
	h.db = db
}

func (h *Handler) GetDashboard() *DashboardResponse {
	if h.db == nil {
		return &DashboardResponse{Connected: false}
	}

	alerts, _ := repository.GetActiveAlerts(h.db)
	events, _ := repository.GetRecentAlerts(h.db, 5)

	// Try HID poller first, then serial poller
	if h.hidPoller != nil {
		return &DashboardResponse{
			Status:       h.hidPoller.LatestStatus(),
			ActiveAlerts: alerts,
			RecentEvents: events,
			Connected:    h.hidPoller.Connected(),
			PortName:     h.hidPoller.PortName(),
		}
	}

	if h.poller != nil {
		return &DashboardResponse{
			Status:       h.poller.LatestStatus(),
			ActiveAlerts: alerts,
			RecentEvents: events,
			Connected:    h.poller.Connected(),
			PortName:     h.poller.PortName(),
		}
	}

	return &DashboardResponse{Connected: false}
}

func (h *Handler) GetHistory(hours int) []protocol.UPSStatus {
	if h.db == nil {
		return nil
	}
	since := time.Now().Add(-time.Duration(hours) * time.Hour)
	snapshots, _ := repository.GetSnapshots(h.db, since)
	return snapshots
}

func (h *Handler) GetAlerts(level string, page, pageSize int) *AlertPage {
	if h.db == nil {
		return &AlertPage{Page: page, PageSize: pageSize}
	}
	alerts, total, _ := repository.GetAlerts(h.db, level, page, pageSize)
	return &AlertPage{
		Alerts:   alerts,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	}
}

func (h *Handler) GetSerialPorts() []string {
	ports, _ := serial.ListPorts()
	if ports == nil {
		return []string{}
	}
	return ports
}

func (h *Handler) Connect(port string, baud int) error {
	if h.poller != nil {
		h.poller.Stop()
	}

	sp := serial.New(port, baud)
	if err := sp.Open(); err != nil {
		return err
	}

	// Re-open DB if needed
	if h.db == nil {
		db, err := repository.NewDB("ups_monitor.db")
		if err != nil {
			sp.Close()
			return err
		}
		h.db = db
	}

	// Create fresh context if previous was canceled
	if h.ctx.Err() != nil {
		h.ctx, h.cancel = context.WithCancel(context.Background())
	}

	h.poller = service.NewPoller(sp, h.db, port)
	h.poller.Start(h.ctx)
	return nil
}

func (h *Handler) Disconnect() error {
	if h.hidPoller != nil {
		h.hidPoller.Stop()
		h.hidPoller = nil
	}
	if h.poller != nil {
		h.poller.Stop()
		h.poller = nil
	}
	return nil
}

func (h *Handler) ConnectHID() error {
	// Stop any existing connection
	if h.hidPoller != nil {
		h.hidPoller.Stop()
		h.hidPoller = nil
	}
	if h.poller != nil {
		h.poller.Stop()
		h.poller = nil
	}

	d, err := hid.OpenUPS()
	if err != nil {
		return err
	}

	// Re-open DB if needed
	if h.db == nil {
		db, err := repository.NewDB("ups_monitor.db")
		if err != nil {
			d.Close()
			return err
		}
		h.db = db
	}

	// Create fresh context if previous was canceled
	if h.ctx.Err() != nil {
		h.ctx, h.cancel = context.WithCancel(context.Background())
	}

	h.hidPoller = service.NewHIDPoller(d)
	h.hidPoller.Start(h.ctx)
	return nil
}

func (h *Handler) Shutdown() {
	if h.poller != nil {
		h.poller.Stop()
	}
	if h.cancel != nil {
		h.cancel()
	}
	if h.db != nil {
		h.db.Close()
	}
}
