package options

import (
	"fmt"
)

// ProviderOption is an [Option] specifying the name of a provider.
type ProviderOption struct {
	Option
	provider string
}

// NewProviderOption returns a new [ProviderOption] for the provider 'p'.
func NewProviderOption(p string) Option {

	o := &ProviderOption{
		provider: p,
	}

	return o
}

// Type returns [ProviderOptionType].
func (o *ProviderOption) Type() OptionType {
	return ProviderOptionType
}

// Provider returns the provider name.
func (o *ProviderOption) Provider() string {
	return o.provider
}

// String returns a string representation of the option in the form "option:provider={PROVIDER}".
func (o *ProviderOption) String() string {
	return fmt.Sprintf("option:provider=%s", o.provider)
}

// SimilarProviderOption is an [Option] specifying the name of the provider to restrict similar records to.
type SimilarProviderOption struct {
	Option
	provider string
}

// NewSimilarProviderOption returns a new [SimilarProviderOption] for the provider 'p'.
func NewSimilarProviderOption(p string) Option {

	o := &SimilarProviderOption{
		provider: p,
	}

	return o
}

// Type returns [SimilarProviderOptionType].
func (o *SimilarProviderOption) Type() OptionType {
	return SimilarProviderOptionType
}

// SimilarProvider returns the provider name.
func (o *SimilarProviderOption) SimilarProvider() string {
	return o.provider
}

// String returns a string representation of the option in the form "option:similar_provider={PROVIDER}".
func (o *SimilarProviderOption) String() string {
	return fmt.Sprintf("option:similar_provider=%s", o.provider)
}
