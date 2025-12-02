package main

import (
    "fmt"
    "log"
    "math"
    "os"
    "sync"
    "time"

    "csv-workerpool-failover/config"
    "csv-workerpool-failover/database"
    "csv-workerpool-failover/helper"
    "csv-workerpool-failover/services"
)

func main() {
    start := time.Now()
    cfg := config.LoadConfig()

    db, err := database.OpenDBConnection()
    if err != nil {
        // Allow running without DB if the user set SKIP_DB=true
        if os.Getenv("SKIP_DB") == "true" {
            log.Println("DB connection failed, continuing in dry-run mode:", err)
            db = nil
        } else {
            log.Fatal(err)
        }
    }
    if db != nil {
        defer func() {
            if err := db.Close(); err != nil {
                log.Println("error closing db:", err)
            }
        }()
    }

    csvReader, csvFile, err := helper.OpenCSVFile()
    if err != nil {
        log.Fatal(err)
    }
    defer csvFile.Close()

    jobs := make(chan []interface{}, cfg.TotalWorker)
    wg := new(sync.WaitGroup)

    go services.DispatchWorkers(db, jobs, wg, cfg.TotalWorker)

    if err := services.ReadCSVFilePerLineThenSendToWorker(csvReader, jobs, wg); err != nil {
        log.Fatal(err)
    }

    wg.Wait()

    duration := time.Since(start)
    fmt.Println("done in", int(math.Ceil(duration.Seconds())), "seconds")
}