package main

import (
	"fmt"
	"log"
	"octara-maps-proxy/internal/api"
	"octara-maps-proxy/internal/config"
	"octara-maps-proxy/internal/db"
	"octara-maps-proxy/internal/services"
)

func main() {
	cfg, err := config.Parse()
	if err != nil {
		fmt.Println("Cannot parse .env")
		return
	}

	db := db.New()

	services.RunServices(db)

	r := api.NewRouter(cfg, db)

	if err := r.Run(fmt.Sprintf(":%d", cfg.Port)); err != nil {
		log.Fatalf("failed to run server: %v", err)
	}
}
