package database

import (
	"bufio"
	"bytes"
	"context"
	"database/sql"
	"fmt"
	"text/template"

	sfom_sql "github.com/sfomuseum/go-database/sql"
)

// SQLiteRecordsTable is a [sfom_sql.Table] for the "records" table, which stores embeddings records in a SQLite database.
type SQLiteRecordsTable struct {
	sfom_sql.Table
	name string
}

// SQLiteRecordsTableSchemaVars defines the variables passed to the "sqlite_records" schema template.
type SQLiteRecordsTableSchemaVars struct {
	// TableName is the name of the table to create.
	TableName string
}

// NewSQLiteRecordsTable returns a new [SQLiteRecordsTable] named "records". The 'uri' value is ignored.
func NewSQLiteRecordsTable(ctx context.Context, uri string) (sfom_sql.Table, error) {

	t := &SQLiteRecordsTable{
		name: "records",
	}

	return t, nil
}

// Name returns the name of the table.
func (t *SQLiteRecordsTable) Name() string {
	return t.name
}

// Schema returns the CREATE TABLE statement for the table, rendered from the embedded "sqlite_records" schema template.
func (t *SQLiteRecordsTable) Schema(*sql.DB) (string, error) {

	tp, err := template.ParseFS(sqlite_schema_fs, "sqlite_*_schema.txt")

	if err != nil {
		return "", err
	}

	tp = tp.Lookup("sqlite_records")

	if tp == nil {
		return "", fmt.Errorf("Missing schema template")
	}

	vars := SQLiteRecordsTableSchemaVars{
		TableName: t.Name(),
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
func (t *SQLiteRecordsTable) InitializeTable(context.Context, *sql.DB) error {
	return nil
}

// IndexRecord is not implemented and always returns an error.
func (t *SQLiteRecordsTable) IndexRecord(context.Context, *sql.DB, *sql.Tx, any) error {
	return fmt.Errorf("Not implemented")
}
