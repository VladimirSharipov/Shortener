package gateway

import (
	"github.com/VladimirSharipov/shortener/internal/shortenerpb"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

// NewShortenerClient dials the shortener gRPC service and returns a ready
// client along with a function to close the underlying connection.
func NewShortenerClient(addr string) (shortenerpb.ShortenerClient, func() error, error) {
	conn, err := grpc.Dial(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, nil, err
	}
	return shortenerpb.NewShortenerClient(conn), conn.Close, nil
}
