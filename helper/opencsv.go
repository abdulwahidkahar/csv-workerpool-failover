package helper

import (
	"encoding/csv"
	"log"
	"os"

	"csv-workerpool-failover/config"
)

// OpenCSVFile returns a CSV reader along with the underlying file. Caller must close the file.
func OpenCSVFile() (*csv.Reader, *os.File, error) {
	log.Println("=> open csv file")

	f, err := os.Open(config.LoadConfig().CSVFile)
	if err != nil {
		return nil, nil, err
	}

	reader := csv.NewReader(f)

	return reader, f, nil
}