package database

import (
	"database/sql"
	"errors"
	"log"

	"csv-workerpool-failover/config"
	_ "github.com/go-sql-driver/mysql"
)

// OpenDBConnection opens a database connection with configuration provided in config
// and verifies the connection by pinging the database.
func OpenDBConnection() (*sql.DB, error) {
	log.Println("=> open db connection")

	cfg := config.LoadConfig()
	db, err := sql.Open("mysql", cfg.DBConnString)
	if err != nil {
		return nil, err
	}

	db.SetMaxOpenConns(cfg.DBMaxConns)
	db.SetMaxIdleConns(cfg.DBMaxIdleConns)

	if err := db.Ping(); err != nil {
		// Close to avoid leaking fds
		_ = db.Close()
		// include more context in the returned error
		return nil, errors.New("cannot connect to DB: " + err.Error())
	}

	return db, nil
}