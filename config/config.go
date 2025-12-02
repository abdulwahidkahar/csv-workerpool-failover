package config

import (
	"os"
	"strconv"
)

type Config struct {
	DBConnString   string
	DBMaxIdleConns int
	DBMaxConns     int
	TotalWorker    int
	CSVFile        string
	DataHeaders    []string
}

// LoadConfig returns a configuration with defaults. Environment variables can override defaults:
// DB_CONN_STRING, DB_MAX_IDLE_CONNS, DB_MAX_CONNS, TOTAL_WORKER, CSV_FILE
func LoadConfig() *Config {
	cfg := &Config{
		// default to a common MySQL DSN; user should override via DB_CONN_STRING env var.
		DBConnString:   "root:cG!ijT@ybB5Mxp.F@tcp(127.0.0.1:3306)/test",
		DBMaxIdleConns: 4,
		DBMaxConns:     100,
		TotalWorker:    100,
		CSVFile:        "majestic_million.csv",
		DataHeaders:    make([]string, 0),
	}

	if v := os.Getenv("DB_CONN_STRING"); v != "" {
		cfg.DBConnString = v
	}
	if v := os.Getenv("DB_MAX_IDLE_CONNS"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			cfg.DBMaxIdleConns = n
		}
	}
	if v := os.Getenv("DB_MAX_CONNS"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			cfg.DBMaxConns = n
		}
	}
	if v := os.Getenv("TOTAL_WORKER"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			cfg.TotalWorker = n
		}
	}
	if v := os.Getenv("CSV_FILE"); v != "" {
		cfg.CSVFile = v
	}

	return cfg
}


