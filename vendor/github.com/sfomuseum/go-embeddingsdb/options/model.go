package options

import (
	"fmt"
)

// ModelOption is an [Option] specifying the name of an embeddings model.
type ModelOption struct {
	Option
	model string
}

// NewModelOption returns a new [ModelOption] for the model name 'p'.
func NewModelOption(p string) Option {

	o := &ModelOption{
		model: p,
	}

	return o
}

// Type returns [ModelOptionType].
func (o *ModelOption) Type() OptionType {
	return ModelOptionType
}

// Model returns the model name.
func (o *ModelOption) Model() string {
	return o.model
}

// String returns a string representation of the option in the form "option:model={MODEL}".
func (o *ModelOption) String() string {
	return fmt.Sprintf("option:model=%s", o.model)
}
