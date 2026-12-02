package options

import (
	"fmt"
)

// FilterOption is an [Option] specifying a key and value to filter records by.
type FilterOption struct {
	Option
	key   string
	value any
}

// NewFilterOption returns a new [FilterOption] for 'key' and 'value'.
func NewFilterOption(key string, value any) Option {

	o := &FilterOption{
		key:   key,
		value: value,
	}

	return o
}

// Type returns [FilterOptionType].
func (o *FilterOption) Type() OptionType {
	return FilterOptionType
}

// Key returns the filter key.
func (o *FilterOption) Key() string {
	return o.key
}

// Value returns the filter value.
func (o *FilterOption) Value() any {
	return o.value
}

// String returns a string representation of the option in the form "option:filter={KEY}={VALUE}".
func (o *FilterOption) String() string {
	return fmt.Sprintf("option:filter=%s=%v", o.key, o.value)
}
