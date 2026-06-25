package service

import (
	"context"
	"database/sql"
	"log"
	"sync"
	"time"

	"ups-monitor/protocol"
	"ups-monitor/repository"
	"ups-monitor/serial"
)

type Poller struct {
	port             serial.SerialPort
	db               *sql.DB
	alerter          *Alerter
	mu               sync.RWMutex
	latest           *protocol.UPSStatus
	connected        bool
	portName         string
	pollCount        int
	consecutiveFails int
	stopCh           chan struct{}
}

func NewPoller(port serial.SerialPort, db *sql.DB, portName string) *Poller {
	return &Poller{
		port:     port,
		db:       db,
		alerter:  NewAlerter(db),
		portName: portName,
		stopCh:   make(chan struct{}),
	}
}

func (p *Poller) Start(ctx context.Context) {
	repository.CleanOldData(p.db)

	go func() {
		// Initial batch: read static info
		p.doCommand(protocol.BuildCommandF(), func(raw []byte) {
			mfr, model, ver, err := protocol.ParseF(raw)
			if err == nil {
				p.mu.Lock()
				if p.latest == nil {
					p.latest = &protocol.UPSStatus{}
				}
				p.latest.Manufacturer = mfr
				p.latest.Model = model
				p.latest.Version = ver
				p.mu.Unlock()
			}
		})
		p.doCommand(protocol.BuildCommandQF(), func(raw []byte) {
			rc, rf, rp, err := protocol.ParseQF(raw)
			if err == nil {
				p.mu.Lock()
				if p.latest == nil {
					p.latest = &protocol.UPSStatus{}
				}
				p.latest.RatedCurrent = rc
				p.latest.RatedFrequency = rf
				p.latest.RatedPowerVA = rp
				p.mu.Unlock()
			}
		})
		p.doCommand(protocol.BuildCommandQV(), func(raw []byte) {
			rv, rf, err := protocol.ParseQV(raw)
			if err == nil {
				p.mu.Lock()
				if p.latest == nil {
					p.latest = &protocol.UPSStatus{}
				}
				p.latest.RatedVoltage = rv
				if p.latest.RatedFrequency == 0 {
					p.latest.RatedFrequency = rf
				}
				p.mu.Unlock()
			}
		})

		ticker := time.NewTicker(3 * time.Second)
		defer ticker.Stop()

		for {
			select {
			case <-ctx.Done():
				return
			case <-p.stopCh:
				return
			case <-ticker.C:
				p.poll()
			}
		}
	}()
}

func (p *Poller) poll() {
	// Q1 every poll
	var status *protocol.UPSStatus
	ok := p.doCommand(protocol.BuildCommandQ1(), func(raw []byte) {
		var err error
		status, err = protocol.ParseQ1(raw)
		if err != nil {
			log.Printf("Q1 parse error: %v", err)
			return
		}
		p.mu.Lock()
		p.latest = status
		p.connected = true
		p.consecutiveFails = 0
		p.pollCount++
		p.mu.Unlock()

		repository.InsertSnapshot(p.db, status)
		p.alerter.Evaluate(status, true, 0)
	})

	if !ok {
		p.mu.Lock()
		p.consecutiveFails++
		fails := p.consecutiveFails
		p.mu.Unlock()
		p.alerter.Evaluate(nil, false, fails)
		return
	}

	// Every 10 polls, refresh QF+QV
	if p.pollCount%10 == 0 {
		p.doCommand(protocol.BuildCommandQF(), func(raw []byte) {
			rc, rf, rp, err := protocol.ParseQF(raw)
			if err == nil {
				p.mu.Lock()
				if p.latest != nil {
					p.latest.RatedCurrent = rc
					p.latest.RatedFrequency = rf
					p.latest.RatedPowerVA = rp
				}
				p.mu.Unlock()
			}
		})
		p.doCommand(protocol.BuildCommandQV(), func(raw []byte) {
			rv, rf, err := protocol.ParseQV(raw)
			if err == nil {
				p.mu.Lock()
				if p.latest != nil {
					p.latest.RatedVoltage = rv
					if p.latest.RatedFrequency == 0 {
						p.latest.RatedFrequency = rf
					}
				}
				p.mu.Unlock()
			}
		})
	}

	// Hourly F refresh
	if p.pollCount > 0 && p.pollCount%(20*60) == 0 { // ~1 hour at 3s intervals
		p.doCommand(protocol.BuildCommandF(), func(raw []byte) {
			mfr, model, ver, err := protocol.ParseF(raw)
			if err == nil {
				p.mu.Lock()
				if p.latest != nil {
					p.latest.Manufacturer = mfr
					p.latest.Model = model
					p.latest.Version = ver
				}
				p.mu.Unlock()
			}
		})
	}
}

func (p *Poller) doCommand(cmd []byte, callback func([]byte)) bool {
	p.port.Flush()
	_, err := p.port.Write(cmd)
	if err != nil {
		log.Printf("serial write error: %v", err)
		return false
	}
	time.Sleep(200 * time.Millisecond)

	buf := make([]byte, 256)
	n, err := p.port.Read(buf)
	if err != nil {
		log.Printf("serial read error: %v", err)
		return false
	}
	if n == 0 {
		return false
	}
	callback(buf[:n])
	return true
}

func (p *Poller) Stop() {
	close(p.stopCh)
}

func (p *Poller) LatestStatus() *protocol.UPSStatus {
	p.mu.RLock()
	defer p.mu.RUnlock()
	if p.latest == nil {
		return nil
	}
	cp := *p.latest
	return &cp
}

func (p *Poller) Connected() bool {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.connected
}

func (p *Poller) PortName() string {
	return p.portName
}
