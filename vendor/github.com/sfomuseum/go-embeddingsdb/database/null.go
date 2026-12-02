package database

import (
	"context"
	"fmt"
	"iter"

	"github.com/aaronland/go-pagination"
	"github.com/aaronland/go-pagination/countable"
	"github.com/sfomuseum/go-embeddingsdb"
	"github.com/sfomuseum/go-embeddingsdb/options"
)

// NullDatabaseScheme is the URI scheme used to register [NullDatabase].
const NullDatabaseScheme string = "null"

// NullDatabase is an implementation of the [Database] interface that stores nothing and returns empty results.
type NullDatabase struct {
	Database
}

func init() {

	ctx := context.Background()
	err := RegisterDatabase(ctx, NullDatabaseScheme, NewNullDatabase)

	if err != nil {
		panic(err)
	}
}

// NewNullDatabase returns a new [NullDatabase]. The 'uri' value is ignored.
func NewNullDatabase(ctx context.Context, uri string) (Database, error) {
	db := &NullDatabase{}
	return db, nil
}

// URI returns the string "null://".
func (db *NullDatabase) URI() string {
	return fmt.Sprintf("%s://", NullDatabaseScheme)
}

// Export does nothing and returns nil.
func (db *NullDatabase) Export(ctx context.Context, uri string, opts ...options.Option) error {
	return nil
}

// AddRecord discards 'rec' and returns false (not batched) and a nil error.
func (db *NullDatabase) AddRecord(ctx context.Context, rec *embeddingsdb.Record, opts ...options.Option) (bool, error) {
	return false, nil
}

// BatchedRecordsCount always returns 0.
func (db *NullDatabase) BatchedRecordsCount(ctx context.Context, opts ...options.Option) (int, error) {
	return 0, nil
}

// AddBatchedRecord does nothing and returns nil.
func (db *NullDatabase) AddBatchedRecord(ctx context.Context, opts ...options.Option) error {
	return nil
}

// GetRecord always returns a "Not found" error.
func (db *NullDatabase) GetRecord(ctx context.Context, req *embeddingsdb.GetRecordRequest, opts ...options.Option) (*embeddingsdb.Record, error) {
	return nil, fmt.Errorf("Not found")
}

// RemoveRecord does nothing and returns nil.
func (db *NullDatabase) RemoveRecord(ctx context.Context, req *embeddingsdb.RemoveRecordRequest, opts ...options.Option) error {
	return nil
}

// SimilarRecords always returns an empty list of results.
func (db *NullDatabase) SimilarRecords(ctx context.Context, rec *embeddingsdb.SimilarRecordsRequest, opts ...options.Option) ([]*embeddingsdb.SimilarRecord, error) {
	results := make([]*embeddingsdb.SimilarRecord, 0)
	return results, nil
}

// ListRecords returns an empty list of records with countable pagination results for a total count of 0.
func (db *NullDatabase) ListRecords(ctx context.Context, pg_opts pagination.Options, opts ...options.Option) ([]*embeddingsdb.Record, pagination.Results, error) {

	records := make([]*embeddingsdb.Record, 0)

	pg, err := countable.NewResultsFromCountWithOptions(pg_opts, 0)

	if err != nil {
		return nil, nil, err
	}

	return records, pg, nil
}

// IterateRecords returns an iterator that yields no records.
func (db *NullDatabase) IterateRecords(ctx context.Context, opts ...options.Option) iter.Seq2[*embeddingsdb.Record, error] {
	return func(yield func(*embeddingsdb.Record, error) bool) {}
}

// CountRecords always returns 0.
func (db *NullDatabase) CountRecords(ctx context.Context, opts ...options.Option) (int64, error) {
	return 0, nil
}

// LastUpdate always returns 0.
func (db *NullDatabase) LastUpdate(ctx context.Context, opts ...options.Option) (int64, error) {
	return 0, nil
}

// Dimensions returns a list containing only 0.
func (db *NullDatabase) Dimensions(ctx context.Context, opts ...options.Option) ([]int, error) {
	return []int{0}, nil
}

// Models always returns an empty list.
func (db *NullDatabase) Models(ctx context.Context, opts ...options.Option) ([]string, error) {
	models := make([]string, 0)
	return models, nil
}

// Providers always returns an empty list.
func (db *NullDatabase) Providers(ctx context.Context, opts ...options.Option) ([]string, error) {
	providers := make([]string, 0)
	return providers, nil
}

// PaginationType returns [NullPaginationType].
func (db *NullDatabase) PaginationType(ctx context.Context, opts ...options.Option) (PaginationType, error) {
	return NullPaginationType, nil
}

// Close does nothing and returns nil.
func (db *NullDatabase) Close(ctx context.Context) error {
	return nil
}
