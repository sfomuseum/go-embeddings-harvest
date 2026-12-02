package database

import (
	"bufio"
	"bytes"
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"net/url"
	"strconv"
	"text/template"

	sfom_sql "github.com/sfomuseum/go-database/sql"
	sfom_sqlite "github.com/sfomuseum/go-database/sql/sqlite"
)

// SQLiteVec0Table is a [sfom_sql.Table] for the "vec" virtual table, which stores embeddings using the sqlite-vec extension.
type SQLiteVec0Table struct {
	sfom_sql.Table
	dimensions   int
	max_distance float32
	max_results  int32
	name         string
	compression  string
}

// SQLiteVec0TableSchemaVars defines the variables passed to the vec0 table schema templates.
type SQLiteVec0TableSchemaVars struct {
	// Dimensions is the number of dimensions of the embeddings stored in the vec0 table.
	Dimensions int
	// TableName is the name of the vec0 virtual table to create.
	TableName string
}

// NewSQLiteVec0Table returns a new [SQLiteVec0Table] named "vec" configured by 'uri'. Supported query parameters are
// `dimensions` (default 512), `max-distance` (default 1.0), `max-results` (default 10) and `compression`
// (one of the sfomuseum/go-database/sql/sqlite vector compression values; default is the default compression).
func NewSQLiteVec0Table(ctx context.Context, uri string) (sfom_sql.Table, error) {

	u, err := url.Parse(uri)

	if err != nil {
		return nil, err
	}

	q := u.Query()

	dimensions := 512
	max_distance := float32(1.0)
	max_results := int32(10)
	compression := sfom_sqlite.VectorDefaultCompression

	if q.Has("dimensions") {

		v, err := strconv.Atoi(q.Get("dimensions"))

		if err != nil {
			return nil, fmt.Errorf("Invalid ?dimensions= parameter, %w", err)
		}

		dimensions = v
		slog.Debug("Reassign dimensions", "value", dimensions)
	}

	if q.Has("max-distance") {

		v, err := strconv.ParseFloat(q.Get("max-distance"), 64)

		if err != nil {
			return nil, fmt.Errorf("Invalid ?max-distance= parameter, %w", err)
		}

		max_distance = float32(v)
		slog.Debug("Reassign max distance", "value", max_distance)
	}

	if q.Has("max-results") {

		v, err := strconv.Atoi(q.Get("max-results"))

		if err != nil {
			return nil, fmt.Errorf("Invalid ?max-results= parameter, %w", err)
		}

		max_results = int32(v)
		slog.Debug("Reassign max results", "value", max_results)
	}

	if q.Has("compression") {

		compression = q.Get("compression")

		if !sfom_sqlite.IsValidVectorCompression(compression) {
			return nil, fmt.Errorf("Invalid or unsupported compression")
		}
	}

	t := &SQLiteVec0Table{
		name:         "vec",
		dimensions:   dimensions,
		max_results:  max_results,
		max_distance: max_distance,
		compression:  compression,
	}

	return t, nil
}

// Name returns the name of the table.
func (t *SQLiteVec0Table) Name() string {
	return t.name
}

// Schema returns the CREATE statement for the table, rendered from the embedded schema template that matches the
// configured compression. Unsupported compression values return an error.
func (t *SQLiteVec0Table) Schema(*sql.DB) (string, error) {

	tp, err := template.ParseFS(sqlite_schema_fs, "sqlite_*_schema.txt")

	if err != nil {
		return "", err
	}

	switch t.compression {
	case sfom_sqlite.VectorQuantizeCompression:
		tp = tp.Lookup("sqlite_quantize")
	case sfom_sqlite.VectorMatroyshkaCompression:
		tp = tp.Lookup("sqlite_matroyshka")
	case sfom_sqlite.VectorDefaultCompression:
		tp = tp.Lookup("sqlite_vec0")
	default:
		return "", fmt.Errorf("Invalid or unsupported compression '%s'", t.compression)
	}

	if tp == nil {
		return "", fmt.Errorf("Missing schema template")
	}

	vars := SQLiteVec0TableSchemaVars{
		Dimensions: t.dimensions,
		TableName:  t.Name(),
	}

	var buf bytes.Buffer
	wr := bufio.NewWriter(&buf)

	err = tp.Execute(wr, vars)

	if err != nil {
		return "", err
	}

	wr.Flush()
	return buf.String(), nil
}

// InitializeTable does nothing and returns nil.
func (t *SQLiteVec0Table) InitializeTable(context.Context, *sql.DB) error {
	return nil
}

// IndexRecord is not implemented and always returns an error.
func (t *SQLiteVec0Table) IndexRecord(context.Context, *sql.DB, *sql.Tx, any) error {
	return fmt.Errorf("Not implemented")
}
