// Package harvest provides interfaces and registration mechanisms for data harvesters
// that fetch records, cache related media, and prepare data for vector embedding derivation.
package harvest

import (
	"context"
	"iter"

	"github.com/aaronland/go-roster/v2"
	"github.com/sfomuseum/go-blobcache/v2/fetch"
	"github.com/sfomuseum/go-embeddings"
	"github.com/sfomuseum/go-embeddingsdb"
	"github.com/sfomuseum/go-flags/multi"
)

// IterateOptions defines the configuration parameters and clients required
// during the execution of a Harvester's Iterate process.
type IterateOptions struct {
	// EmbeddingsClient is the embedder used to generate vector embeddings for data records.
	EmbeddingsClient embeddings.Embedder[float32]
	// CacheOptions configures local or remote HTTP asset caching behavior.
	CacheOptions *fetch.FetchWithCacheOptions
	// Throttle acts as a concurrency limiter channel for managing API or network requests.
	Throttle chan bool
	// Models lists the model names/labels to be used when deriving embeddings.
	Models []string
	// PreCache indicates whether assets should be downloaded into the cache without embedding them.
	PreCache bool
	// Optional `multi.KeyValueString` instance containing zero or more {KEY}={VALUE} custom parameters to pass to your harvester.
	Params multi.KeyValueString
	// Boolean flag signaling a desire for verbose logging (to be determined by individual harvesters).
	Verbose bool
}

// Harvester defines the interface that individual data source harvesters must
// implement to yield record batches and handle cleanup operations.
type Harvester interface {
	// Iterate returns an iterator sequence yielding chunks of structured records
	// alongside potential processing errors.
	Iterate(context.Context, *IterateOptions) iter.Seq2[[]*embeddingsdb.Record, error]
	// Close releases resource handles and cleans up states managed by the harvester.
	Close() error
}

// registry maps URI schemes to Harvester initialization functions.
var registry = roster.NewRegistry[Harvester]()

// HarvesterInitializationFunc is a function used to create a Harvester from a URI.
type HarvesterInitializationFunc = roster.Factory[Harvester]

// MustRegisterHarvester is like RegisterHarvester but panics if registration fails.
func MustRegisterHarvester(ctx context.Context, scheme string, fn HarvesterInitializationFunc) {

	err := RegisterHarvester(ctx, scheme, fn)

	if err != nil {
		panic(err)
	}
}

// RegisterHarvester registers 'fn' as the function used to create Harvester instances for 'scheme'.
func RegisterHarvester(ctx context.Context, scheme string, fn HarvesterInitializationFunc) error {
	return registry.Register(ctx, scheme, fn)
}

// NewHarvester returns a new Harvester for 'uri', using the initialization function registered for its scheme.
func NewHarvester(ctx context.Context, uri string) (Harvester, error) {
	return registry.New(ctx, uri)
}

// HarvesterSchemes returns the list of registered harvester schemes.
func HarvesterSchemes() []string {
	return registry.Schemes(context.Background())
}
