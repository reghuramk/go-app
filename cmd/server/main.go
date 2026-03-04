package main

import (
	"log"
	"net/http"

	"github.com/joho/godotenv"
	"github.com/reghuramk/go-app/internal/handler"
)

func main() {
	godotenv.Load()

	mux := http.NewServeMux()

	mux.HandleFunc("/health", handler.HealthHandler)

	log.Println("Server running on :8080")
	err := http.ListenAndServe(":8080", mux)
	if err != nil {
		log.Fatal(err)
	}
}
