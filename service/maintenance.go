package service

import (
	"context"
	"database/sql"
	"log"
	"time"

	"ups-monitor/repository"
)

// StartMaintenance launches a background goroutine that periodically cleans
// old data and vacuums the SQLite database to reclaim disk space.
func StartMaintenance(ctx context.Context, db *sql.DB) {
	if db == nil {
		return
	}
	go func() {
		// Defer the first maintenance pass so it does not block startup.
		time.Sleep(30 * time.Second)
		runMaintenance(db)

		ticker := time.NewTicker(24 * time.Hour)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				runMaintenance(db)
			}
		}
	}()
}

func runMaintenance(db *sql.DB) {
	if err := repository.CleanOldData(db); err != nil {
		log.Printf("maintenance: clean old data failed: %v", err)
		return
	}
	log.Println("maintenance: old data cleaned")

	if err := repository.VacuumDB(db); err != nil {
		log.Printf("maintenance: vacuum failed: %v", err)
		return
	}
	log.Println("maintenance: database vacuumed")
}
