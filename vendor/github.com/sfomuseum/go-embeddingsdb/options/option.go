// Package options defines the functional options used when querying an embeddings database
// and functions for retrieving their values.
package options

// OptionType identifies the kind of an [Option].
type OptionType uint8

// The supported [OptionType] values.
const (
	// UndefinedOptionType is the zero value and does not identify any option.
	UndefinedOptionType OptionType = iota
	// DimensionsOptionType identifies a [DimensionsOption].
	DimensionsOptionType
	// FilterOptionType identifies a [FilterOption].
	FilterOptionType
	// ProviderOptionType identifies a [ProviderOption].
	ProviderOptionType
	// SimilarProviderOptionType identifies a [SimilarProviderOption].
	SimilarProviderOptionType
	// MaxDistanceOptionType identifies a [MaxDistanceOption].
	MaxDistanceOptionType
	// MaxResultsOptionType identifies a [MaxResultsOption].
	MaxResultsOptionType
	// ModelOptionType identifies a [ModelOption].
	ModelOptionType
)

// Option is an interface implemented by all query options.
type Option interface {
	// Type returns the [OptionType] of the option.
	Type() OptionType
	// String returns a string representation of the option.
	String() string
}
