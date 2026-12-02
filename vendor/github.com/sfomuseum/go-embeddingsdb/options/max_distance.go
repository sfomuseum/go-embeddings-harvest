package options

import (
	"fmt"
)

// MaxDistanceOption is an [Option] specifying the maximum distance for similar records.
type MaxDistanceOption struct {
	Option
	d float32
}

// NewMaxDistanceOption returns a new [MaxDistanceOption] for the distance 'd'.
func NewMaxDistanceOption(d float32) Option {

	o := &MaxDistanceOption{
		d: d,
	}

	return o
}

// Type returns [MaxDistanceOptionType].
func (o *MaxDistanceOption) Type() OptionType {
	return MaxDistanceOptionType
}

// MaxDistance returns the maximum distance.
func (o *MaxDistanceOption) MaxDistance() float32 {
	return o.d
}

// String returns a string representation of the option in the form "option:max_distance={DISTANCE}".
func (o *MaxDistanceOption) String() string {
	return fmt.Sprintf("option:max_distance=%f", o.d)
}
