package options

import (
	"context"
	"fmt"
	"slices"
)

// GetFilterFromOptions returns the value of the first [FilterOption] in 'opts' whose key is 'key', or nil if there is none.
func GetFilterFromOptions(ctx context.Context, key string, opts ...Option) any {

	for _, o := range opts {

		if o.Type() == FilterOptionType {
			f := o.(*FilterOption)

			if f.Key() == key {
				return f.Value()
			}
		}
	}

	return nil
}

// GetModelFromOptions returns the model of the first [ModelOption] in 'opts', or nil if there is none.
func GetModelFromOptions(ctx context.Context, opts ...Option) *string {

	for _, o := range opts {

		if o.Type() == ModelOptionType {
			v := o.(*ModelOption).Model()
			return &v
		}
	}

	return nil
}

// GetProviderFromOptions returns the provider of the first [ProviderOption] in 'opts', or nil if there is none.
func GetProviderFromOptions(ctx context.Context, opts ...Option) *string {

	for _, o := range opts {

		if o.Type() == ProviderOptionType {
			v := o.(*ProviderOption).Provider()
			return &v
		}
	}

	return nil
}

// GetMaxDistanceFromOptions returns the distance of the first [MaxDistanceOption] in 'opts', or nil if there is none.
func GetMaxDistanceFromOptions(ctx context.Context, opts ...Option) *float32 {

	for _, o := range opts {

		if o.Type() == MaxDistanceOptionType {
			v := o.(*MaxDistanceOption).MaxDistance()
			return &v
		}
	}

	return nil
}

// GetMaxResultsFromOptions returns the count of the first [MaxResultsOption] in 'opts', or nil if there is none.
func GetMaxResultsFromOptions(ctx context.Context, opts ...Option) *int32 {

	for _, o := range opts {

		if o.Type() == MaxResultsOptionType {
			v := o.(*MaxResultsOption).MaxResults()
			return &v
		}
	}

	return nil
}

// GetSimilarProviderFromOptions returns the provider of the first [SimilarProviderOption] in 'opts', or nil if there is none.
func GetSimilarProviderFromOptions(ctx context.Context, opts ...Option) *string {

	for _, o := range opts {

		if o.Type() == SimilarProviderOptionType {
			v := o.(*SimilarProviderOption).SimilarProvider()
			return &v
		}
	}

	return nil
}

// GetAllProvidersFromOptions returns the distinct providers of all [ProviderOption] instances in 'opts'.
func GetAllProvidersFromOptions(ctx context.Context, opts ...Option) []string {

	providers := make([]string, 0)

	for _, o := range opts {

		if o.Type() == ProviderOptionType {

			v := o.(*ProviderOption).Provider()

			if !slices.Contains(providers, v) {
				providers = append(providers, v)
			}
		}
	}

	return providers
}

// GetAllModelsFromOptions returns the distinct models of all [ModelOption] instances in 'opts'.
func GetAllModelsFromOptions(ctx context.Context, opts ...Option) []string {

	models := make([]string, 0)

	for _, o := range opts {

		if o.Type() == ModelOptionType {

			v := o.(*ModelOption).Model()

			if !slices.Contains(models, v) {
				models = append(models, v)
			}
		}
	}

	return models
}

// GetDimensionFromOptions returns the single dimensions value that is expected to be specified, returning an
// error if there are none or more than one. Note that the current implementation does not pass 'opts' to
// [GetAllDimensionsFromOptions] so it always returns the "Missing dimensions option" error.
func GetDimensionFromOptions(ctx context.Context, opts ...Option) (int, error) {

	dims := GetAllDimensionsFromOptions(ctx, opts...)
	count := len(dims)

	switch {
	case count == 0:
		return 0, fmt.Errorf("Missing dimensions option")
	case count > 1:
		return 0, fmt.Errorf("Multiple dimensions specified")
	default:
		return dims[0], nil
	}

}

// GetAllDimensionsFromOptions returns the distinct dimensions of all [DimensionsOption] instances in 'opts'.
func GetAllDimensionsFromOptions(ctx context.Context, opts ...Option) []int {

	dimensions := make([]int, 0)

	for _, o := range opts {

		if o.Type() == DimensionsOptionType {

			v := o.(*DimensionsOption).Dimensions()

			if !slices.Contains(dimensions, v) {
				dimensions = append(dimensions, v)
			}
		}
	}

	return dimensions
}

// GetAllFiltersFromOptions returns all [FilterOption] instances in 'opts'.
func GetAllFiltersFromOptions(ctx context.Context, opts ...Option) []*FilterOption {

	filters := make([]*FilterOption, 0)

	for _, o := range opts {

		if o.Type() == FilterOptionType {
			f := o.(*FilterOption)
			filters = append(filters, f)
		}
	}

	return filters
}
