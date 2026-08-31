package main

import (
	"log"
	"net/http"
	"os"

	"github.com/VladimirSharipov/shortener/internal/gateway"
	"github.com/go-chi/chi/v5"
)

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func main() {
	shortenerAddr := getenv("SHORTENER_ADDR", "localhost:50051")
	httpPort := getenv("HTTP_PORT", ":8080")

	client, closeConn, err := gateway.NewShortenerClient(shortenerAddr)
	if err != nil {
		log.Fatalf("connect to shortener service: %v", err)
	}
	defer closeConn()

	h := gateway.NewHandler(client)

	r := chi.NewRouter()
	r.Post("/shorten", h.CreateShortURL)
	r.Get("/{code}", func(w http.ResponseWriter, req *http.Request) {
		h.ResolveShortURL(w, req, chi.URLParam(req, "code"))
	})

	log.Printf("gateway HTTP server listening on %s", httpPort)
	if err := http.ListenAndServe(httpPort, r); err != nil {
		log.Fatalf("serve: %v", err)
	}
}
