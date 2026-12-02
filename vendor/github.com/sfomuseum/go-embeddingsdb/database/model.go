package database

import (
	"context"

	"github.com/sfomuseum/go-embeddingsdb/models"
	"github.com/sfomuseum/go-embeddingsdb/options"
)

// DeriveModelDimensions returns the number of dimensions for 'model'. It first consults the known models in the
// [models] package and otherwise falls back to the dimension value set in 'opts'.
func DeriveModelDimensions(ctx context.Context, model string, opts ...options.Option) (int, error) {

	d, exists := models.DeriveDimensionsFromModel(model)

	if exists {
		return d, nil
	}

	return options.GetDimensionFromOptions(ctx, opts...)
}
