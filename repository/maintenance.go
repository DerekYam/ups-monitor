package repository

import "database/sql"

// VacuumDB reclaims free pages and shrinks the database file.
func VacuumDB(db *sql.DB) error {
	_, err := db.Exec(`VACUUM`)
	return err
}
