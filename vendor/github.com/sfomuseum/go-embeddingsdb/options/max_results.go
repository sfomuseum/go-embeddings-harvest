package options

import (
	"fmt"
)

// MaxResultsOption is an [Option] specifying the maximum number of results to return.
type MaxResultsOption struct {
	Option
	d int32
}

// NewMaxResultsOption returns a new [MaxResultsOption] for a maximum of 'd' results.
func NewMaxResultsOption(d int32) Option {

	o := &MaxResultsOption{
		d: d,
	}

	return o
}

// Type returns [MaxResultsOptionType].
func (o *MaxResultsOption) Type() OptionType {
	return MaxResultsOptionType
}

// MaxResults returns the maximum number of results.
func (o *MaxResultsOption) MaxResults() int32 {
	return o.d
}

// String returns a string representation of the option in the form "option:max_results={COUNT}".
func (o *MaxResultsOption) String() string {
	return fmt.Sprintf("option:max_results=%d", o.d)
}
