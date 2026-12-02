// Package models provides a lookup table of the number of embedding dimensions produced by known models.
package models

import (
	_ "embed"
	"encoding/json/v2"
	"sync"
)

//go:embed dimensions.json
var dimensions_json []byte

type lookup_table map[string]int

var dimensions = sync.OnceValues(func() (map[string]int, error) {

	var lookup map[string]int

	err := json.Unmarshal(dimensions_json, &lookup)
	return lookup, err
})

// KnownDimensions returns the map of known model names to the number of dimensions of the embeddings they produce.
// The map is loaded once from an embedded JSON file; the returned map is shared and should not be modified.
func KnownDimensions() (map[string]int, error) {
	return dimensions()
}

// DeriveDimensionsFromModel returns the number of dimensions for 'model' and true if the model is known.
// Otherwise (or if the lookup table fails to load) it returns 0 and false.
func DeriveDimensionsFromModel(model string) (int, bool) {

	lookup, err := dimensions()

	if err != nil {
		return 0, false
	}

	d, exists := lookup[model]
	return d, exists
}
