package services

import (
    "database/sql"
    "log"
    "sync"
)

// DispatchWorkers spawns `totalWorker` worker goroutines and consumes jobs from the jobs channel.
func DispatchWorkers(db *sql.DB, jobs <-chan []interface{}, wg *sync.WaitGroup, totalWorker int) {
    for workerIndex := 0; workerIndex < totalWorker; workerIndex++ {
        go func(workerIndex int, db *sql.DB, jobs <-chan []interface{}, wg *sync.WaitGroup) {
            counter := 0

            for job := range jobs {
                doTheJob(workerIndex, counter, db, job)
                wg.Done()
                counter++
            }
        }(workerIndex, db, jobs, wg)
        log.Printf("started worker %d", workerIndex)
    }
}