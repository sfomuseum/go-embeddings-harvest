// Package client defines the Client interface for interacting with an embeddings database, a registry for
// client implementations and the implementations themselves (gRPC, database-backed and null).
package client

import (
	"context"

	"github.com/aaronland/go-pagination"
	"github.com/aaronland/go-roster/v2"
	"github.com/sfomuseum/go-embeddingsdb"
	"github.com/sfomuseum/go-embeddingsdb/database"
	"github.com/sfomuseum/go-embeddingsdb/options"
)

// ListRecordsFilter describes a column and value pair used to filter the records returned when listing records.
type ListRecordsFilter struct {
	// Column is the name of the record column to filter on (for example "provider" or "model").
	Column string
	// Value is the value that Column must equal for a record to be included.
	Value any
	// Operator
}

// Client defines an interface for clients to interact with an embeddings client.
type Client interface {
	// Add a new record to an embeddings client.
	AddRecord(context.Context, *embeddingsdb.Record) error
	// Retrieve a specific record from an embeddings client.
	GetRecord(context.Context, *embeddingsdb.GetRecordRequest, ...options.Option) (*embeddingsdb.Record, error)
	// Remove a record from an EmbeddingsDB instance.
	RemoveRecord(context.Context, *embeddingsdb.RemoveRecordRequest, ...options.Option) error
	// ListRecords returns a pagination list of records stored in the client.
	ListRecords(context.Context, pagination.Options, ...options.Option) ([]*embeddingsdb.Record, pagination.Results, error)
	// Retrieve records with similar embeddings from an embeddings client.
	SimilarRecords(context.Context, *embeddingsdb.SimilarRecordsRequest, ...options.Option) ([]*embeddingsdb.SimilarRecord, error)
	// Retrieve records with similar embeddings, for a specific record, from an embeddings client.
	SimilarRecordsById(context.Context, *embeddingsdb.SimilarRecordsByIdRequest, ...options.Option) ([]*embeddingsdb.SimilarRecord, error)
	// Return the unique list of models, for zero (all) or more providers, across all the embeddings.
	Models(context.Context, ...options.Option) ([]string, error)
	// Return the unique list of providers across all the embeddings.
	Providers(context.Context, ...options.Option) ([]string, error)
	// Return the pagination type used by the client implementation.
	PaginationType(context.Context, ...options.Option) (database.PaginationType, error)
	// Close performs and terminating functions required by the client.
	Close(context.Context) error
}

// registry maps URI schemes to Client initialization functions.
var registry = roster.NewRegistry[Client]()

// ClientInitializationFunc is a function used to create a Client from a URI.
type ClientInitializationFunc = roster.Factory[Client]

// MustRegisterClient is like RegisterClient but panics if registration fails.
func MustRegisterClient(ctx context.Context, scheme string, fn ClientInitializationFunc) {

	err := RegisterClient(ctx, scheme, fn)

	if err != nil {
		panic(err)
	}
}

// RegisterClient registers 'fn' as the function used to create Client instances for 'scheme'.
func RegisterClient(ctx context.Context, scheme string, fn ClientInitializationFunc) error {
	return registry.Register(ctx, scheme, fn)
}

// NewClient returns a new Client for 'uri', using the initialization function registered for its scheme.
func NewClient(ctx context.Context, uri string) (Client, error) {
	return registry.New(ctx, uri)
}

// ClientSchemes returns the list of registered client schemes.
func ClientSchemes() []string {
	return registry.Schemes(context.Background())
}
