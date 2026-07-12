package services

import (
	"fmt"
	"octara-maps-proxy/internal/db"
	"octara-maps-proxy/internal/services/trafic"
	"time"
)

type Service struct {
	Value   string
	Timeout time.Duration
	Init    func(db *db.DB)
}

var services = []Service{
	{
		Value:   "trafic-bisonfute",
		Timeout: 2 * time.Minute,
		Init:    trafic.Init,
	},
}

func RunServices(db *db.DB) {
	for _, s := range services {
		fmt.Printf("Starting service : %s\n", s.Value)
		ticker := time.NewTicker(s.Timeout)
		s.Init(db)
		go func(service Service, t *time.Ticker) {
			defer t.Stop()
			for range t.C {
				service.Init(db)
			}
		}(s, ticker)
	}
}
