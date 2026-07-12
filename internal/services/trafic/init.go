package trafic

import (
	"fmt"
	"octara-maps-proxy/internal/db"
)

func Init(d *db.DB) {
	fmt.Println("Running service task: Trafic")
	timestamp := GetBFLastTimestamp()

	result, err := BFFetcher(timestamp - 2)
	if err != nil {
		fmt.Println(err)
		return
	}

	SaveEnvelope(d, result)
	fmt.Println("saved")
}
