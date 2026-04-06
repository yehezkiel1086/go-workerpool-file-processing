package main

import (
	"fmt"
	"log"
	"math"
	"sync"
	"time"

	"github.com/yehezkiel1086/go-workerpool-file-processing/config"
	"github.com/yehezkiel1086/go-workerpool-file-processing/db"
	"github.com/yehezkiel1086/go-workerpool-file-processing/service"
	"github.com/yehezkiel1086/go-workerpool-file-processing/util"
)

func main() {
	start := time.Now()

	cfg := config.LoadConfig()

	d, err := db.OpenDbConnection(cfg)
	if err != nil {
		log.Fatal(err.Error())
	}

	if err = db.AutoMigrate(d); err != nil {
		log.Fatal(err.Error())
	}

	csvReader, csvFile, err := util.OpenCsvFile(cfg)
	if err != nil {
		log.Fatal(err.Error())
	}
	defer csvFile.Close()

	jobs := make(chan []interface{}, 0)
	wg := new(sync.WaitGroup)

	go service.DispatchWorkers(d, jobs, wg, cfg.TotalWorker)
	service.ReadCsvFilePerLineThenSendToWorker(csvReader, jobs, wg)

	wg.Wait()

	duration := time.Since(start)
	fmt.Println("done in", int(math.Ceil(duration.Seconds())), "seconds")
}