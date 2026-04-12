package db

import (
	"database/sql"
	"fmt"
	"os"

	_ "modernc.org/sqlite"
)

const schema = `
		CREATE TABLE IF NOT EXISTS scheduler (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		date CHAR(8) NOT NULL,
		title VARCHAR(255) NOT NULL,
		comment TEXT,
		repeat VARCHAR(128));
		CREATE INDEX IF NOT EXISTS date_scheduler ON scheduler (date);`

var db *sql.DB

func InitDB(dbFile string) error {

	_, err := os.Stat(dbFile)

	createDB := os.IsNotExist(err)

	db, err = sql.Open("sqlite", dbFile)
	if err != nil {
		return fmt.Errorf("database opening error %s: %w", dbFile, err)
	}

	if err = db.Ping(); err != nil {
		return fmt.Errorf("database connection error: %w", err)
	}

	if createDB {

		if _, err = db.Exec(schema); err != nil {
			return fmt.Errorf("database table creation error: %w", err)
		}
	}

	return nil
}
