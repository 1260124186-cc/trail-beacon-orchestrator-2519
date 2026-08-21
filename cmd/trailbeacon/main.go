package main

import (
	"example.com/trailbeacon/internal/config"
	"example.com/trailbeacon/internal/runtime"
	"log"
)

func main() {
	cfg := config.Load()
	if !cfg.IsValid() {
		log.Fatal("invalid configuration")
	}
	server := runtime.BuildServer(cfg)
	log.Printf("trail-beacon listening on %s", cfg.Address)
	if err := server.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}
