package shortener

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type urlDocument struct {
	Code        string    `bson:"code"`
	OriginalURL string    `bson:"original_url"`
	CreatedAt   time.Time `bson:"created_at"`
}

// Store wraps the MongoDB collection used to persist short URLs.
type Store struct {
	collection *mongo.Collection
}

// NewStore connects to MongoDB and returns a ready-to-use Store, ensuring
// a unique index on the short code exists.
func NewStore(ctx context.Context, uri, dbName string) (*Store, error) {
	client, err := mongo.Connect(ctx, options.Client().ApplyURI(uri))
	if err != nil {
		return nil, err
	}
	if err := client.Ping(ctx, nil); err != nil {
		return nil, err
	}

	collection := client.Database(dbName).Collection("urls")

	_, err = collection.Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys:    bson.D{{Key: "code", Value: 1}},
		Options: options.Index().SetUnique(true),
	})
	if err != nil {
		return nil, err
	}

	return &Store{collection: collection}, nil
}

// Save persists a new short code -> original URL mapping.
func (s *Store) Save(ctx context.Context, code, originalURL string) error {
	_, err := s.collection.InsertOne(ctx, urlDocument{
		Code:        code,
		OriginalURL: originalURL,
		CreatedAt:   time.Now(),
	})
	return err
}

// Find looks up the original URL for a given short code.
func (s *Store) Find(ctx context.Context, code string) (string, bool, error) {
	var doc urlDocument
	err := s.collection.FindOne(ctx, bson.M{"code": code}).Decode(&doc)
	if err == mongo.ErrNoDocuments {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}
	return doc.OriginalURL, true, nil
}
