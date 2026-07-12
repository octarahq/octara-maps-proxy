package trafic

import (
	"fmt"
	"octara-maps-proxy/internal/db"
	"time"
)

var lastProcessedTimestamp int

func Init(d *db.DB) {
	fmt.Println("Running service task: Trafic")
	timestamp := GetBFLastTimestamp()
	if timestamp == 0 {
		fmt.Println("Erreur: Cant load data of bison fute")
		return
	}

	if lastProcessedTimestamp == 0 {
		lastProcessedTimestamp = timestamp - 10

		err := d.GormDB.Where("created_at < ?", time.Now().Add(-24*time.Hour)).Delete(&db.TrafficEvent{}).Error
		if err != nil {
			fmt.Printf("Error while pruning event: %v\n", err)
		} else {
			fmt.Println("Trafic event pruned")
		}
	}

	if timestamp < lastProcessedTimestamp {
		lastProcessedTimestamp = timestamp
	}

	for i := lastProcessedTimestamp + 1; i <= timestamp; i++ {
		result, err := BFFetcher(i)
		if err != nil {
			continue
		}

		SaveEnvelope(d, result)
		lastProcessedTimestamp = i
	}

	fmt.Printf("Bison fute synced %d\n", lastProcessedTimestamp)
}
