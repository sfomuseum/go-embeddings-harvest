package database

import (
	"errors"
)

// RecordNotFound is the error returned when a requested record does not exist.
var RecordNotFound = errors.New("Record not found")

// NotImplemented is the error returned when a database does not implement a given operation.
var NotImplemented = errors.New("Not implemented")

// NotAvailable is the error returned when a requested value or operation is not available.
var NotAvailable = errors.New("Not available")
