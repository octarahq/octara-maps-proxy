package main

import (
	"fmt"
	"log"
	"octara-maps-proxy/internal/api"
	"octara-maps-proxy/internal/config"
)

func main() {
	cfg, err := config.Parse()
	if err != nil {
		fmt.Println("Cannot parse .env")
		return
	}

	r := api.NewRouter(cfg)

	if err := r.Run(fmt.Sprintf(":%d", cfg.Port)); err != nil {
		log.Fatalf("failed to run server: %v", err)
	}
}
