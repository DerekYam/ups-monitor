package api

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"

	"ups-monitor/driver/hid"
	"ups-monitor/protocol"
	"ups-monitor/repository"
	"ups-monitor/service"
)

type DashboardResponse struct {
	Status       *protocol.UPSStatus     `json:"status"`
	ActiveAlerts []repository.AlertEvent `json:"activeAlerts"`
	RecentEvents []repository.AlertEvent `json:"recentEvents"`
	Connected    bool                    `json:"connected"`
	PortName     string                  `json:"portName"`
	ProtocolType string                  `json:"protocolType"`
	AutoDetected bool                    `json:"autoDetected"`
}

type AlertPage struct {
	Alerts   []repository.AlertEvent `json:"alerts"`
	Total    int                     `json:"total"`
	Page     int                     `json:"page"`
	PageSize int                     `json:"pageSize"`
}

type Handler struct {
	ctx          context.Context
	hidPoller    *service.HIDPoller
	db           *sql.DB
	cancel       context.CancelFunc
	protocolType string
	autoDetected bool
	version      string
}

// dbPath returns the platform-specific config directory path for the database.
//   Windows: %APPDATA%/ups-monitor/ups_monitor.db
//   Linux:   ~/.config/ups-monitor/ups_monitor.db
//   macOS:   ~/Library/Application Support/ups-monitor/ups_monitor.db
func dbPath() string {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "ups_monitor.db"
	}
	dir = filepath.Join(dir, "ups-monitor")
	if err := os.MkdirAll(dir, 0755); err != nil {
		return "ups_monitor.db"
	}
	return filepath.Join(dir, "ups_monitor.db")
}

func NewHandler() *Handler {
	return &Handler{}
}

func (h *Handler) Startup(ctx context.Context, version string) {
	h.ctx, h.cancel = context.WithCancel(ctx)
	h.version = version
	// Open DB early so auto-detect and alerts can be recorded.
	if h.db == nil {
		db, err := repository.NewDB(dbPath())
		if err != nil {
			log.Printf("failed to open database: %v", err)
			return
		}
		h.db = db
	}
	// Record application startup event.
	if _, err := repository.InsertEvent(h.db, "info", "APP_START", fmt.Sprintf("Application started (version: %s)", h.version)); err != nil {
		log.Printf("failed to record APP_START event: %v", err)
	}
	// Auto-detect UPS on startup.
	_ = h.AutoConnect()
	// Start background reconnect watchdog.
	go h.reconnectLoop()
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

	if h.hidPoller != nil {
		return &DashboardResponse{
			Status:       h.hidPoller.LatestStatus(),
			ActiveAlerts: alerts,
			RecentEvents: events,
			Connected:    h.hidPoller.Connected(),
			PortName:     h.hidPoller.PortName(),
			ProtocolType: h.protocolType,
			AutoDetected: h.autoDetected,
		}
	}

	return &DashboardResponse{
		Connected:    false,
		ProtocolType: h.protocolType,
		AutoDetected: h.autoDetected,
	}
}

func (h *Handler) GetHistory(hours int) []protocol.UPSStatus {
	if h.db == nil {
		return nil
	}
	since := time.Now().Add(-time.Duration(hours) * time.Hour)
	snapshots, _ := repository.GetSnapshots(h.db, since, hours)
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

// AutoConnect detects and connects to the HID-MegaUSB UPS.
// It is idempotent: if already connected, it returns immediately.
func (h *Handler) AutoConnect() error {
	if h.db == nil {
		db, err := repository.NewDB(dbPath())
		if err != nil {
			return err
		}
		h.db = db
	}

	// Ensure fresh context.
	if h.ctx.Err() != nil {
		h.ctx, h.cancel = context.WithCancel(context.Background())
	}

	// Already connected: nothing to do.
	if h.hidPoller != nil && h.hidPoller.Connected() {
		return nil
	}

	// Try to open the device first. Only replace the existing poller after a
	// successful open so that the current poller keeps counting consecutive
	// communication failures and can reliably raise COMM_LOST again on the
	// next USB disconnection. If open fails, the existing poller is left
	// running so its failure counter is not reset.
	d, err := hid.OpenUPS()
	if err != nil {
		log.Println("AutoConnect: no HID UPS detected")
		return err
	}

	// Close any previous failed attempt only after we have a new handle.
	h.disconnectInternal()

	h.hidPoller = service.NewHIDPoller(d, h.db)
	h.hidPoller.Start(h.ctx)
	h.protocolType = "HID-MegaUSB"
	h.autoDetected = true
	repository.InsertEvent(h.db, "info", "AUTO_DETECT_HID_OK", "HID UPS auto-detected and connected")
	log.Printf("AutoConnect: HID UPS connected (%s)", h.protocolType)
	return nil
}

// reconnectLoop watches the HID poller and retries AutoConnect when disconnected.
func (h *Handler) reconnectLoop() {
	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-h.ctx.Done():
			return
		case <-ticker.C:
			if h.hidPoller == nil || !h.hidPoller.Connected() {
				_ = h.AutoConnect()
			}
		}
	}
}

func (h *Handler) disconnectInternal() {
	if h.hidPoller != nil {
		h.hidPoller.Stop()
		h.hidPoller = nil
	}
	h.protocolType = ""
}

func (h *Handler) Shutdown() {
	// Record application shutdown event before closing resources.
	if h.db != nil {
		if _, err := repository.InsertEvent(h.db, "info", "APP_SHUTDOWN", "Application shutdown"); err != nil {
			log.Printf("failed to record APP_SHUTDOWN event: %v", err)
		}
	}
	if h.hidPoller != nil {
		h.hidPoller.Stop()
	}
	if h.cancel != nil {
		h.cancel()
	}
	if h.db != nil {
		h.db.Close()
	}
}
