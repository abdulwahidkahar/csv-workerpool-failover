package services

import (
    "encoding/csv"
    "io"
    "log"
    "sync"
)

var dataHeaders []string

// ReadCSVFilePerLineThenSendToWorker reads csv rows, sets headers if present and sends rows to the jobs channel.
func ReadCSVFilePerLineThenSendToWorker(reader *csv.Reader, jobs chan<- []interface{}, wg *sync.WaitGroup) error {
    log.Println("=> start reading csv file")

    first := true
    for {
        record, err := reader.Read()
        if err == io.EOF {
            close(jobs)
            break
        }
        if err != nil {
            return err
        }

        if first {
            dataHeaders = record
            first = false
            continue
        }

        // convert record to []interface{}
        values := make([]interface{}, len(record))
        for i, v := range record {
            values[i] = v
        }

        wg.Add(1)
        jobs <- values
    }

    return nil
}