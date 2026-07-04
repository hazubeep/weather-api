package main

import (
	"log"
	"net/http"
	"time"

	"github.com/hazubeep/weather-api/internal/config"
	"github.com/joho/godotenv"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	cfg := config.Load()

	mux := http.NewServeMux()

	server := &http.Server{
		Addr:           ":" + cfg.Port,
		Handler:        mux,
		ReadTimeout:    10 * time.Second,
		WriteTimeout:   10 * time.Second,
		MaxHeaderBytes: 1 << 20,
	}

	log.Printf("Application running at http://localhost/%s", cfg.Port)
	log.Fatal(server.ListenAndServe())
}
