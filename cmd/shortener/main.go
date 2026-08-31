package main

import (
	"context"
	"log"
	"net"
	"os"
	"time"

	"github.com/VladimirSharipov/shortener/internal/shortener"
	"github.com/VladimirSharipov/shortener/internal/shortenerpb"
	"google.golang.org/grpc"
)

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func main() {
	ctx := context.Background()

	mongoURI := getenv("MONGO_URI", "mongodb://localhost:27017")
	redisAddr := getenv("REDIS_ADDR", "localhost:6379")
	grpcPort := getenv("GRPC_PORT", ":50051")

	store, err := shortener.NewStore(ctx, mongoURI, "shortener")
	if err != nil {
		log.Fatalf("mongo connect: %v", err)
	}

	cache := shortener.NewCache(redisAddr, 24*time.Hour)
	server := shortener.NewServer(store, cache)

	lis, err := net.Listen("tcp", grpcPort)
	if err != nil {
		log.Fatalf("listen: %v", err)
	}

	grpcServer := grpc.NewServer()
	shortenerpb.RegisterShortenerServer(grpcServer, server)

	log.Printf("shortener gRPC server listening on %s", grpcPort)
	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("serve: %v", err)
	}
}
