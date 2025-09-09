package database

import (
	"database/sql"
	"fmt"
	"time"

	"github.com/Hnampk/idm/internal/configs"
	"github.com/doug-martin/goqu/v9"
)

func InitializeDB(dbconf configs.Database) (*sql.DB, func(), error) {
	dsn := fmt.Sprintf(
		"host=%s port=%d user=%s password=%s dbname=%s sslmode=disable",
		dbconf.Host, dbconf.Port, dbconf.Username, dbconf.Password, dbconf.Database,
	)

	db, err := sql.Open("pgx", dsn)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to open DB: %w", err)
	}

	// Connection pool settings
	db.SetMaxOpenConns(25)                 // max open connections
	db.SetMaxIdleConns(25)                 // max idle connections
	db.SetConnMaxLifetime(5 * time.Minute) // recycle connections

	// Test connection
	if err = db.Ping(); err != nil {
		return nil, nil, fmt.Errorf("failed to ping DB: %w", err)
	}

	cleanup := func() {
		db.Close()
	}

	return db, cleanup, err
}

func InitializeGoquDB() (*goqu.Database, error) {

	return &goqu.Database{}, nil
}
