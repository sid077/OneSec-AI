package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"onesec-ai/backend/internal/api"
	"onesec-ai/backend/internal/db"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	// Initialise the in-memory store (DB connection is a stub for MVP)
	store := db.NewStore()

	// Build the HTTP router
	router := api.NewRouter(store)

	addr := fmt.Sprintf(":%s", port)
	log.Printf("OneSec AI backend listening on %s", addr)
	if err := http.ListenAndServe(addr, router); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
