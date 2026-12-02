package options

import (
	"fmt"
)

// DimensionsOption is an [Option] specifying the number of dimensions of an embeddings vector.
type DimensionsOption struct {
	Option
	d int
}

// NewDimensionsOption returns a new [DimensionsOption] for 'd' dimensions.
func NewDimensionsOption(d int) Option {

	o := &DimensionsOption{
		d: d,
	}

	return o
}

// Type returns [DimensionsOptionType].
func (o *DimensionsOption) Type() OptionType {
	return DimensionsOptionType
}

// Dimensions returns the number of dimensions.
func (o *DimensionsOption) Dimensions() int {
	return o.d
}

// String returns a string representation of the option in the form "option:dimensions={DIMENSIONS}".
func (o *DimensionsOption) String() string {
	return fmt.Sprintf("option:dimensions=%d", o.d)
}
