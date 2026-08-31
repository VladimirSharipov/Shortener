package shortener

import (
	"context"
	"log"

	"github.com/VladimirSharipov/shortener/internal/shortenerpb"
)

const codeLength = 7

// Server implements the gRPC Shortener service defined in shortener.proto.
type Server struct {
	shortenerpb.UnimplementedShortenerServer
	store *Store
	cache *Cache
}

// NewServer wires up a Server with its storage and cache dependencies.
func NewServer(store *Store, cache *Cache) *Server {
	return &Server{store: store, cache: cache}
}

// CreateShortURL generates a short code for the given URL, persists it in
// MongoDB and warms the Redis cache.
func (s *Server) CreateShortURL(ctx context.Context, req *shortenerpb.CreateRequest) (*shortenerpb.CreateResponse, error) {
	code, err := GenerateCode(codeLength)
	if err != nil {
		return nil, err
	}

	if err := s.store.Save(ctx, code, req.GetOriginalUrl()); err != nil {
		return nil, err
	}

	if err := s.cache.Set(ctx, code, req.GetOriginalUrl()); err != nil {
		log.Printf("cache set failed for %s: %v", code, err)
	}

	return &shortenerpb.CreateResponse{ShortCode: code}, nil
}

// ResolveShortURL returns the original URL for a short code, checking Redis
// before falling back to MongoDB.
func (s *Server) ResolveShortURL(ctx context.Context, req *shortenerpb.ResolveRequest) (*shortenerpb.ResolveResponse, error) {
	code := req.GetShortCode()

	if url, found, err := s.cache.Get(ctx, code); err == nil && found {
		return &shortenerpb.ResolveResponse{OriginalUrl: url, Found: true}, nil
	}

	url, found, err := s.store.Find(ctx, code)
	if err != nil {
		return nil, err
	}
	if !found {
		return &shortenerpb.ResolveResponse{Found: false}, nil
	}

	if err := s.cache.Set(ctx, code, url); err != nil {
		log.Printf("cache set failed for %s: %v", code, err)
	}

	return &shortenerpb.ResolveResponse{OriginalUrl: url, Found: true}, nil
}
