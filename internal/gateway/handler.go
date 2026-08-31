package gateway

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/VladimirSharipov/shortener/internal/shortenerpb"
)

// Handler holds the dependencies for the HTTP API.
type Handler struct {
	client shortenerpb.ShortenerClient
}

// NewHandler builds a Handler around a gRPC client to the shortener service.
func NewHandler(client shortenerpb.ShortenerClient) *Handler {
	return &Handler{client: client}
}

type createRequest struct {
	URL string `json:"url"`
}

type createResponse struct {
	ShortCode string `json:"short_code"`
}

// CreateShortURL handles POST /shorten.
func (h *Handler) CreateShortURL(w http.ResponseWriter, r *http.Request) {
	var req createRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.URL == "" {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	resp, err := h.client.CreateShortURL(ctx, &shortenerpb.CreateRequest{OriginalUrl: req.URL})
	if err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(createResponse{ShortCode: resp.GetShortCode()})
}

// ResolveShortURL handles GET /{code} and redirects to the original URL.
func (h *Handler) ResolveShortURL(w http.ResponseWriter, r *http.Request, code string) {
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	resp, err := h.client.ResolveShortURL(ctx, &shortenerpb.ResolveRequest{ShortCode: code})
	if err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	if !resp.GetFound() {
		http.Error(w, "short code not found", http.StatusNotFound)
		return
	}

	http.Redirect(w, r, resp.GetOriginalUrl(), http.StatusFound)
}
