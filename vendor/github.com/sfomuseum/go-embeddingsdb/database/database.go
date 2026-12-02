// Package database defines the Database interface for storing and querying vector embeddings of
// [embeddingsdb.Record] records, a registry for database implementations and the implementations themselves
// (in-memory, SQLite, DuckDB, S3 Vectors, null and multi-database).
package database

import (
	"context"
	"iter"

	"github.com/aaronland/go-pagination"
	"github.com/aaronland/go-roster/v2"
	"github.com/sfomuseum/go-embeddingsdb"
	"github.com/sfomuseum/go-embeddingsdb/options"
)

// Database defines an interface for adding and querying vector embeddings of [embeddingsdb.Record] records.
type Database interface {
	// Return the URI string used to instantiate the Database instance.
	URI() string
	// Add adds a [embeddingsdb.Record] instance to the underlying database implementation. Returns true or false if the addition was batched.
	AddRecord(context.Context, *embeddingsdb.Record, ...options.Option) (bool, error)
	// The number of batched records currently waiting to be added.
	BatchedRecordsCount(context.Context, ...options.Option) (int, error)
	// Add the pending batched records.
	AddBatchedRecords(context.Context, ...options.Option) error
	// Return the EmbeddingsDB instance record matching 'provider', 'depiction_id' and 'model'.
	GetRecord(context.Context, *embeddingsdb.GetRecordRequest, ...options.Option) (*embeddingsdb.Record, error)
	// Remove a record from an EmbeddingsDB instance.
	RemoveRecord(context.Context, *embeddingsdb.RemoveRecordRequest, ...options.Option) error
	// ListRecords returns a paginated list of records stored in the database.
	ListRecords(context.Context, pagination.Options, ...options.Option) ([]*embeddingsdb.Record, pagination.Results, error)
	// IterateRecords returns an [iter.Seq2[*embeddingsdb.Record, error]] for each record stored in the database.
	IterateRecords(context.Context, ...options.Option) iter.Seq2[*embeddingsdb.Record, error]
	// CountRecords returns the total number of records indexed by a database. Depending on the database implementation this number may be approximate or not available.
	CountRecords(context.Context, ...options.Option) (int64, error)
	// Find similar records for a given model and record instance.
	SimilarRecords(context.Context, *embeddingsdb.SimilarRecordsRequest, ...options.Option) ([]*embeddingsdb.SimilarRecord, error)
	// Export the contents of the database. Where and how a database is exported are left as details for specific implementations.
	Export(context.Context, string, ...options.Option) error
	// Return the Unix timestamp of the last update to the Database instance.
	LastUpdate(context.Context, ...options.Option) (int64, error)
	// Return the list of dimensions supported by this Database  implementation.
	Dimensions(context.Context, ...options.Option) ([]int, error)
	// Return the unique list of models, for zero (all) or more providers, across all the embeddings.
	Models(context.Context, ...options.Option) ([]string, error)
	// Return the unique list of providers across all the embeddings.
	Providers(context.Context, ...options.Option) ([]string, error)
	// Return the pagination type used by the database implementation.
	PaginationType(context.Context, ...options.Option) (PaginationType, error)
	// Close performs and terminating functions required by the database.
	Close(context.Context) error
}

// registry maps URI schemes to Database initialization functions.
var registry = roster.NewRegistry[Database]()

// DatabaseInitializationFunc is a function used to create a Database from a URI.
type DatabaseInitializationFunc = roster.Factory[Database]

// MustRegisterDatabase is like RegisterDatabase but panics if registration fails.
func MustRegisterDatabase(ctx context.Context, scheme string, fn DatabaseInitializationFunc) {

	err := RegisterDatabase(ctx, scheme, fn)

	if err != nil {
		panic(err)
	}
}

// RegisterDatabase registers 'fn' as the function used to create Database instances for 'scheme'.
func RegisterDatabase(ctx context.Context, scheme string, fn DatabaseInitializationFunc) error {
	return registry.Register(ctx, scheme, fn)
}

// NewDatabase returns a new Database for 'uri', using the initialization function registered for its scheme.
func NewDatabase(ctx context.Context, uri string) (Database, error) {
	return registry.New(ctx, uri)
}

// Schemes returns the list of registered database schemes.
func Schemes() []string {
	return registry.Schemes(context.Background())
}
