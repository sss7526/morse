package store

import (
	"database/sql"
	"time"
)

// UpdateCheck returns the time of the last update check that got an answer and
// the release it named, or zero values before the first.
func (db *DB) UpdateCheck() (checked time.Time, latest string, err error) {
	err = db.each("SELECT checked, latest FROM update_check", nil, func(rows *sql.Rows) error {
		var at string
		if err := rows.Scan(&at, &latest); err != nil {
			return err
		}
		var err error
		checked, err = time.Parse(time.RFC3339, at)
		return err
	})
	if err != nil {
		return time.Time{}, "", db.fail(err)
	}
	return checked, latest, nil
}

// SaveUpdateCheck saves what UpdateCheck returns.
func (db *DB) SaveUpdateCheck(checked time.Time, latest string) error {
	return db.change(func(tx *sql.Tx) error {
		_, err := tx.Exec("INSERT OR REPLACE INTO update_check (id, checked, latest) VALUES (1, ?, ?)",
			checked.UTC().Format(time.RFC3339), latest)
		return err
	})
}
