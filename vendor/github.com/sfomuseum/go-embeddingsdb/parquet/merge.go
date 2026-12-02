package parquet

import (
	"context"
	"log/slog"

	"github.com/sfomuseum/go-embeddingsdb"
	"github.com/sfomuseum/go-parquet"
)

// To do: Add filtering mechanism

// Merge reads all the [embeddingsdb.Record] records from the Parquet files identified by 'uris' and writes them to 'wr' in batches of 500.
// It returns the number of records read and flushes 'wr' when finished but does not close it. Iteration stops at the first error.
func Merge(ctx context.Context, wr *ParquetWriter, uris ...string) (int64, error) {

	defer wr.Flush()

	logger := slog.Default()

	rows := make([]*embeddingsdb.Record, 0)
	batch_size := 500
	total := int64(0)

	for _, uri := range uris {

		count := int64(0)

		for row, err := range parquet.Iterate[embeddingsdb.Record](ctx, uri) {

			if err != nil {
				logger.Error("Iterator yielded an error", "uri", uri, "error", err)
				return total, err
			}

			rows = append(rows, row)

			if len(rows) >= batch_size {

				_, err := wr.Write(rows)

				if err != nil {
					logger.Error("Failed to write rows", "uri", uri, "error", err)
					return total, err
				}

				rows = make([]*embeddingsdb.Record, 0)
			}

			count += 1
			total += 1
		}

		logger.Debug("Finished iterating uri", "uri", uri, "count", count, "total", total, "pending", len(rows))
	}

	logger.Debug("Remaining rows", "count", len(rows))

	if len(rows) > 0 {

		_, err := wr.Write(rows)

		if err != nil {
			logger.Error("Failed to write rows", "error", err)
			return total, err
		}

		logger.Debug("Wrote pending rows", "count", len(rows))
		wr.Flush()

		total += int64(len(rows))
	}

	logger.Debug("Finished iterating all", "total", total)

	return total, nil
}
