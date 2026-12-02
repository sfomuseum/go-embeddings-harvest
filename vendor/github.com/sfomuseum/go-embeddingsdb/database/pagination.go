package database

import (
	"fmt"
)

// PaginationType identifies the kind of pagination supported by a [Database] implementation.
type PaginationType uint8

// NullPaginationTypeLabel is the string label for [NullPaginationType].
const NullPaginationTypeLabel string = "null"

// CountablePaginationTypeLabel is the string label for [CountablePaginationType].
const CountablePaginationTypeLabel string = "countable"

// CursorPaginationTypeLabel is the string label for [CursorPaginationType].
const CursorPaginationTypeLabel string = "cursor"

// UndefinedPaginationTypeLabel is the (empty) string label for [UndefinedPaginationType].
const UndefinedPaginationTypeLabel string = ""

// MultiPaginationTypeLabel is the string label for [MultiPaginationType].
const MultiPaginationTypeLabel string = "multi"

// Supported pagination types.
const (
	// NullPaginationType indicates that pagination is not supported.
	NullPaginationType PaginationType = iota
	// CountablePaginationType indicates page-number based pagination where the total count is known.
	CountablePaginationType
	// CursorPaginationType indicates cursor based pagination.
	CursorPaginationType
	// UndefinedPaginationType indicates an unknown pagination type; its String value is empty.
	UndefinedPaginationType
	// MultiPaginationType indicates pagination across multiple databases (see [MultiDatabase]).
	MultiPaginationType
)

// String returns the label for 'p'. Undefined or unrecognized types return an empty string.
func (p PaginationType) String() string {

	switch p {
	case NullPaginationType:
		return NullPaginationTypeLabel
	case CountablePaginationType:
		return CountablePaginationTypeLabel
	case CursorPaginationType:
		return CursorPaginationTypeLabel
	case MultiPaginationType:
		return MultiPaginationTypeLabel
	default:
		return ""
	}
}

// NewPaginationType returns the [PaginationType] matching 'label'. Unrecognized labels (including the empty label) return an error.
func NewPaginationType(label string) (PaginationType, error) {

	switch label {
	case NullPaginationTypeLabel:
		return NullPaginationType, nil
	case CountablePaginationTypeLabel:
		return CountablePaginationType, nil
	case CursorPaginationTypeLabel:
		return CursorPaginationType, nil
	case MultiPaginationTypeLabel:
		return MultiPaginationType, nil
	default:
		return NullPaginationType, fmt.Errorf("Invalid pagination label")
	}
}
