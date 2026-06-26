package service

import (
	"context"
	"database/sql"
	"log"
	"sync"
	"time"

	"ups-monitor/driver/hid"
	"ups-monitor/protocol"
)

type HIDPoller struct {
	driver           hid.Driver
	db               *sql.DB
	alerter          *Alerter
	mu               sync.RWMutex
	latest           *protocol.UPSStatus
	connected        bool
	consecutiveFails int
	stopCh           chan struct{}
	stopOnce         sync.Once
}

func NewHIDPoller(d hid.Driver, db *sql.DB) *HIDPoller {
	p := &HIDPoller{
		driver: d,
		db:     db,
		stopCh: make(chan struct{}),
	}
	if db != nil {
		p.alerter = NewAlerter(db)
	}
	return p
}

func (p *HIDPoller) Start(ctx context.Context) {
	go func() {
		// Initial poll
		s, err := p.driver.Read()
		if err != nil {
			log.Printf("HID initial read error: %v", err)
			p.recordFailure()
		} else if s != nil {
			p.mu.Lock()
			p.latest = s
			p.connected = true
			p.consecutiveFails = 0
			p.mu.Unlock()
			if p.alerter != nil {
				p.alerter.Evaluate(s, true, 0)
			}
		}

		ticker := time.NewTicker(3 * time.Second)
		defer ticker.Stop()

		for {
			select {
			case <-ctx.Done():
				p.cleanup()
				return
			case <-p.stopCh:
				p.cleanup()
				return
			case <-ticker.C:
				p.poll()
			}
		}
	}()
}

func (p *HIDPoller) poll() {
	s, err := p.driver.Read()
	if err != nil {
		log.Printf("HID read error: %v", err)
		p.recordFailure()
		return
	}
	if s == nil {
		p.recordFailure()
		return
	}

	p.mu.Lock()
	p.latest = s
	p.connected = true
	p.consecutiveFails = 0
	p.mu.Unlock()

	if p.alerter != nil {
		p.alerter.Evaluate(s, true, 0)
	}
}

func (p *HIDPoller) recordFailure() {
	p.mu.Lock()
	p.connected = false
	p.consecutiveFails++
	fails := p.consecutiveFails
	p.mu.Unlock()
	if p.alerter != nil {
		p.alerter.Evaluate(nil, false, fails)
	}
}

func (p *HIDPoller) cleanup() {
	p.stopOnce.Do(func() {
		p.mu.Lock()
		p.connected = false
		p.mu.Unlock()
		p.driver.Close()
	})
}

func (p *HIDPoller) Stop() {
	p.stopOnce.Do(func() { close(p.stopCh) })
}

func (p *HIDPoller) LatestStatus() *protocol.UPSStatus {
	p.mu.RLock()
	defer p.mu.RUnlock()
	if p.latest == nil {
		return nil
	}
	cp := *p.latest
	return &cp
}

func (p *HIDPoller) Connected() bool {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.connected
}

func (p *HIDPoller) PortName() string {
	return "USB HID UPS"
}
