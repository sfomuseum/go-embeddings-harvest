package harvest

import (
	"context"
	"fmt"
	"iter"
	"log/slog"
	"net/url"
	"os"
	"path/filepath"
	"sync"

	"github.com/sfomuseum/go-blobcache/v2/fetch"
	"github.com/sfomuseum/go-csvdict/v2"
	"github.com/sfomuseum/go-embeddingsdb"
)

func init() {
	MustRegisterHarvester(context.Background(), "csv", NewCSVHarvester)
}

// CSVHarvester implements the Harvester interface to parse data and
// derive vector embeddings from a line-separated file containing JSON-encoded
// [embeddingsdb.Record] records. These records are expected to have empty 'model'
// and 'embeddings' properties.
type CSVHarvester struct {
	Harvester
	path            string
	embeddings_type string
	provider        string
	provider_name   string
	provider_url    string
}

// NewCSVHarvester instantiates and returns a new Harvester configured for
// processing files containing line-separated JSON-encoded [embeddingsdb.Record] records.
// It requires a scheme-prefixed URI mapping the absolute file location of the CSV file.
//
// Example:
//
//	csv:///usr/local/data/collection.csv?{QUERY_PARAMETERS}
//
// Query parameters are optional but may include:
//   - provider: The short code (name) of the provider for embeddings. This value is used if 'provider' is not a defined CSV column.
//   - provider_name: The full name of the provider for embeddings. This value is used if 'provider_name' is not a defined CSV column.
//   - provider_url: The URL of the provider for embeddings. This value is used if 'provider_url' is not a defined CSV column.
func NewCSVHarvester(ctx context.Context, uri string) (Harvester, error) {

	u, err := url.Parse(uri)

	if err != nil {
		return nil, fmt.Errorf("Failed to parse URI, %w", err)
	}

	if u.Path == "" {
		return nil, fmt.Errorf("Missing path to harvest")
	}

	abs_path, err := filepath.Abs(u.Path)

	if err != nil {
		return nil, fmt.Errorf("Failed to derive absolute path, %w", err)
	}

	info, err := os.Stat(abs_path)

	if err != nil {
		return nil, fmt.Errorf("Failed to stat path to harvest, %w", err)
	}

	if info.IsDir() {
		return nil, fmt.Errorf("Path is a directory")
	}

	provider := ""
	provider_name := ""
	provider_url := ""

	q := u.Query()

	if q.Has("provider") {
		provider = q.Get("provider")
	}

	if q.Has("provider_name") {
		provider_name = q.Get("provider_name")
	}

	if q.Has("provider") {
		provider_url = q.Get("provider_url")
	}

	h := &CSVHarvester{
		path:            abs_path,
		embeddings_type: "image",
		provider:        provider,
		provider_name:   provider_name,
		provider_url:    provider_url,
	}

	return h, nil
}

// Iterate processes [embeddingsdb.Record] records sequentially by interpreting rows,
// pulling out image records via CSV row attributes, and yielding mapped database records
// through an asynchronous background iterator.
func (h *CSVHarvester) Iterate(ctx context.Context, opts *IterateOptions) iter.Seq2[[]*embeddingsdb.Record, error] {

	return func(yield func([]*embeddingsdb.Record, error) bool) {

		r, err := os.Open(h.path)

		if err != nil {
			yield(nil, err)
			return
		}

		defer r.Close()

		csv_r, err := csvdict.NewReader(r)

		if err != nil {
			yield(nil, err)
			return
		}

		ctx, cancel := context.WithCancel(ctx)
		defer cancel()

		buffer := NewBuffer[*embeddingsdb.Record](100)
		defer buffer.Close()

		if opts.Verbose {
			buffer.StartStatsTicker()
		}

		wg := new(sync.WaitGroup)

		for csv_row, err := range csv_r.Iterate() {

			select {
			case <-ctx.Done():
				return
			default:
				if err != nil {
					yield(nil, err)
					return
				}
			}

			<-opts.Throttle

			wg.Go(func() {

				defer func() {
					opts.Throttle <- true
				}()

				logger := slog.Default()

				depiction_id, exists := csv_row["depiction_id"]

				if !exists {
					logger.Warn("CSV row is missing depiction ID, skipping")
					return
				}

				subject_id, exists := csv_row["subject_id"]

				if !exists {
					logger.Warn("CSV row is missing subject ID, skipping")
					return
				}

				subject_title, exists := csv_row["subject_title"]

				if !exists {
					logger.Warn("CSV row is missing subject title, skipping")
					return
				}

				subject_url, exists := csv_row["subject_url"]

				if !exists {
					logger.Warn("CSV row is missing subject URL, skipping")
					return
				}

				preview, exists := csv_row["preview"]

				if !exists {
					logger.Warn("CSV row is missing preview, skipping")
					return
				}

				emb_type, _ := csv_row["type"]

				if emb_type == "" {
					emb_type = h.embeddings_type
				}

				if emb_type == "" {
					logger.Warn("Failed to determine embeddings type for CSV row, skipping")
					return
				}

				provider, _ := csv_row["provider"]

				if provider == "" {
					provider = h.provider
				}

				if provider == "" {
					logger.Warn("Failed to determine embeddings provider for CSV row, skipping")
					return
				}

				provider_name, _ := csv_row["provider_name"]

				if provider_name == "" {
					provider_name = h.provider_name
				}

				if provider_name == "" {
					logger.Warn("Failed to determine embeddings provider_name for CSV row, skipping")
					return
				}

				provider_url, _ := csv_row["provider_url"]

				if provider_url == "" {
					provider_url = h.provider_url
				}

				if provider_url == "" {
					logger.Warn("Failed to determine embeddings provider_url for CSV row, skipping")
					return
				}

				logger = logger.With("subject", subject_id)

				var derive_opts *DeriveEmbeddingsRecordsOptions

				switch emb_type {
				case "image":

					im_url := preview

					if im_url == "" {
						logger.Warn("No image URL")
						return
					}

					logger.Debug("Fetch image", "url", im_url)

					im_body, err := fetch.FetchBytesWithCacheAndOptions(ctx, opts.CacheOptions, im_url)

					if err != nil {
						logger.Error("Failed to retrieve image", "url", im_url, "error", err)
						return
					}

					if opts.PreCache {
						return
					}

					derive_opts = &DeriveEmbeddingsRecordsOptions{
						Provider:    provider,
						DepictionId: depiction_id,
						SubjectId:   subject_id,
						Attributes: map[string]string{
							"type":               "image",
							"preview":            preview,
							"subject_url":        subject_url,
							"subject_title":      subject_title,
							"subject_creditline": "", // fix me
							"provider_name":      provider_name,
							"provider_url":       provider_url,
						},
						Models: opts.Models,
						Body:   im_body,
					}

					logger.Debug("Wrote embeddings for exhibition image", "url", im_url)

				default:
					logger.Warn("Unsupported record type", "type", csv_row["type"])
					return
				}

				records, err := DeriveEmbeddingsRecords(ctx, opts.EmbeddingsClient, derive_opts)

				if err != nil {
					logger.Error("Failed to derive embeddings records", "error", err)
					return
				}

				if len(records) > 0 {
					buffer.Append(records...)
				}

			})

			if records := buffer.CollectAndReset(false); records != nil {
				if !yield(records, nil) {
					cancel()
					return
				}
			}

		}

		wg.Wait()

		if records := buffer.CollectAndReset(true); records != nil {
			if !yield(records, nil) {
				cancel()
				return
			}
		}

	}
}

// Close releases active resource pipelines managed by the CSVHarvester.
// It fulfills the abstract Harvester interface and functions as a standard no-op.
func (h *CSVHarvester) Close() error {
	return nil
}
