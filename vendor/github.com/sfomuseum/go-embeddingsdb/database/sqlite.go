package database

import (
	"context"
	"database/sql"
	"embed"
	"encoding/json/v2"
	"fmt"
	"iter"
	"log/slog"
	"net/url"
	"strconv"
	"strings"
	"time"

	_ "modernc.org/sqlite"
	_ "modernc.org/sqlite/vec"

	"github.com/aaronland/go-pagination"
	pagination_sql "github.com/aaronland/go-pagination-sql"
	sfom_sql "github.com/sfomuseum/go-database/sql"
	sfom_sqlite "github.com/sfomuseum/go-database/sql/sqlite"
	"github.com/sfomuseum/go-embeddingsdb"
	"github.com/sfomuseum/go-embeddingsdb/options"
)

//go:embed sqlite_*_schema.txt
var sqlite_schema_fs embed.FS

// SQLiteDatabase implements the [Database] interface using a SQLite database and the `sqlite-vec` extension.
type SQLiteDatabase struct {
	Database
	db_uri        string
	vec_db        *sql.DB
	vec_table     sfom_sql.Table
	records_table sfom_sql.Table
	dimensions    int
	max_distance  float32
	max_results   int32
	compression   string
}

func init() {

	ctx := context.Background()
	err := RegisterDatabase(ctx, "sqlite", NewSQLiteDatabase)

	if err != nil {
		panic(err)
	}
}

// NewSQLiteDatabase returns an implementation of the [Database] interface using the `sqlite-vec`
// SQLite database extension, configured using 'uri' which is expected to take the form of:
//
//	sqlite://{QUERY_PARAMETERS}
//
// Where {QUERY_PARAMETERS) may be:
// * `dsn` - A registered [database/sql.Driver] DSN string. Required.
// * `dimension` - The number of dimensions for the embeddings DB. Default is 512.
// * `max-distance` - The maximum distance between records when performing a similar records query. Default is 1.0.
// * `max-results` - The maximum number of results when	performing a similar records query. Default is 10.
// * `compression` - The type of compression to use when storing embeddings. Options are: none, quantized, matroyshka. Default is "none".
func NewSQLiteDatabase(ctx context.Context, uri string) (Database, error) {

	u, err := url.Parse(uri)

	if err != nil {
		return nil, fmt.Errorf("Failed to parse URI, %w", err)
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
			return nil, fmt.Errorf("Invalid or unsupported compression '%s'", compression)
		}

	}

	dsn := q.Get("dsn")
	vec_db, err := sql.Open("sqlite", dsn)

	if err != nil {
		return nil, fmt.Errorf("Failed to open database connection, %w", err)
	}

	pragma := sfom_sql.DefaultSQLitePragma()
	err = sfom_sql.ConfigureSQLitePragma(ctx, vec_db, pragma)

	if err != nil {
		return nil, fmt.Errorf("Failed to config SQLite pragma, %w", err)
	}

	t_query := url.Values{}
	t_query.Set("dimensions", strconv.Itoa(dimensions))
	t_query.Set("compression", compression)

	t_uri := url.URL{}
	t_uri.Scheme = "sqlite"
	t_uri.RawQuery = t_query.Encode()

	vec_t, err := NewSQLiteVec0Table(ctx, t_uri.String())

	if err != nil {
		return nil, err
	}

	err = sfom_sql.CreateTableIfNecessary(ctx, vec_db, vec_t)

	if err != nil {
		return nil, fmt.Errorf("Failed to setup vec table, %w", err)
	}

	records_t, err := NewSQLiteRecordsTable(ctx, "sqlite://")

	if err != nil {
		return nil, err
	}

	err = sfom_sql.CreateTableIfNecessary(ctx, vec_db, records_t)

	if err != nil {
		return nil, fmt.Errorf("Failed to setup records table, %w", err)
	}

	if q.Has("max-conns") {

		v, err := strconv.Atoi(q.Get("max-conns"))

		if err != nil {
			return nil, err
		}

		vec_db.SetMaxOpenConns(v)
	}

	db := &SQLiteDatabase{
		db_uri:        uri,
		vec_db:        vec_db,
		vec_table:     vec_t,
		records_table: records_t,
		dimensions:    dimensions,
		max_distance:  max_distance,
		max_results:   max_results,
		compression:   compression,
	}

	return db, nil
}

// Export does nothing and returns nil.
func (db *SQLiteDatabase) Export(ctx context.Context, uri string, opts ...options.Option) error {
	return nil
}

// AddRecord adds or updates a [embeddingsdb.Record] in the SQLite database within a single transaction. If a record with the same
// provider, depiction ID and model exists its attributes and last modified time are updated; its embeddings are always replaced.
// Embeddings are stored according to the configured compression. Records are never batched so the returned boolean is always false.
func (db *SQLiteDatabase) AddRecord(ctx context.Context, rec *embeddingsdb.Record, opts ...options.Option) (bool, error) {

	key := rec.Key()

	logger := slog.Default()
	logger = logger.With("record", key)

	tx, err := db.vec_db.BeginTx(ctx, &sql.TxOptions{
		Isolation: sql.LevelDefault,
		ReadOnly:  false,
	})

	if err != nil {
		return false, fmt.Errorf("Failed to begin transaction, %w", err)
	}

	defer func() {

		tx.Rollback()

		if err != nil && err != sql.ErrTxDone {
			logger.Error("Failed to rollback transaction", "error", err)
		}
	}()

	enc_e, err := sfom_sqlite.SerializeFloat32Vec(rec.Embeddings)

	if err != nil {
		return false, fmt.Errorf("Failed to serialize embeddings for record '%s', %w", key, err)
	}

	enc_attrs, err := json.Marshal(rec.Attributes)

	if err != nil {
		return false, fmt.Errorf("Failed to marshal attributes for record '%s', %w", key, err)
	}

	now := time.Now()
	lastmod := now.Unix()

	q := fmt.Sprintf("SELECT id FROM %s WHERE provider= ? AND depiction_id = ? AND model = ?", db.records_table.Name())

	row := tx.QueryRowContext(ctx, q, rec.Provider, rec.DepictionId, rec.Model)

	var rowid int64
	err = row.Scan(&rowid)

	if err != nil {

		records_q := fmt.Sprintf("INSERT OR REPLACE INTO %s (provider, depiction_id, subject_id, model, attributes, created, lastmodified) VALUES (?, ?, ?, ?, ?, ?, ?) RETURNING id", db.records_table.Name())

		rsp := tx.QueryRowContext(ctx, records_q, rec.Provider, rec.DepictionId, rec.SubjectId, rec.Model, string(enc_attrs), rec.Created, lastmod)

		var new_id int64
		err = rsp.Scan(&new_id)

		if err != nil {
			return false, fmt.Errorf("Failed to derive ID, %w", err)
		}

		rowid = new_id

	} else {

		update_q := fmt.Sprintf("UPDATE %s SET attributes = ?, lastmodified = ? WHERE id = ?", db.records_table.Name())

		_, err := tx.ExecContext(ctx, update_q, string(enc_attrs), lastmod, rowid)

		if err != nil {
			return false, fmt.Errorf("Failed to update record %d, %w", rowid, err)
		}
	}

	del_q := fmt.Sprintf("DELETE FROM %s WHERE rowid = ?", db.vec_table.Name())

	_, err = tx.ExecContext(ctx, del_q, rowid)

	if err != nil {
		return false, fmt.Errorf("Failed to remove existing embeddings, %w", err)
	}

	var vec_q string

	switch db.compression {
	case sfom_sqlite.VectorQuantizeCompression:
		vec_q = fmt.Sprintf("INSERT INTO %s (rowid, embedding) VALUES (?, vec_quantize_binary(?))", db.vec_table.Name())
	case sfom_sqlite.VectorMatroyshkaCompression:
		vec_q = fmt.Sprintf("INSERT INTO %s (rowid, embedding) VALUES (?, vec_normalize(vec_slice(?, 0, %d)))", db.vec_table.Name(), sfom_sqlite.VectorMatroyshkaDimensions)
	case sfom_sqlite.VectorDefaultCompression:
		vec_q = fmt.Sprintf("INSERT INTO %s (rowid, embedding) VALUES (?, ?)", db.vec_table.Name())
	default:
		return false, fmt.Errorf("Invalid or unsupported compression, '%s'", db.compression)
	}

	_, err = tx.ExecContext(ctx, vec_q, rowid, enc_e)

	if err != nil {
		return false, fmt.Errorf("Failed to add embeddings for record '%s', %w", key, err)
	}

	err = tx.Commit()

	if err != nil {
		return false, err
	}

	return false, nil
}

// BatchedRecordsCount always returns 0; the SQLite database does not batch records.
func (db *SQLiteDatabase) BatchedRecordsCount(ctx context.Context, opts ...options.Option) (int, error) {
	return 0, nil
}

// AddBatchedRecord does nothing and returns nil; the SQLite database does not batch records.
func (db *SQLiteDatabase) AddBatchedRecord(ctx context.Context, opts ...options.Option) error {
	return nil
}

// GetRecord returns the [embeddingsdb.Record] matching the provider, depiction ID and model of 'req'. If there is no match an error is returned.
func (db *SQLiteDatabase) GetRecord(ctx context.Context, req *embeddingsdb.GetRecordRequest, opts ...options.Option) (*embeddingsdb.Record, error) {

	q := fmt.Sprintf("SELECT id FROM %s WHERE provider= ? AND depiction_id = ? AND model = ?", db.records_table.Name())

	row := db.vec_db.QueryRowContext(ctx, q, req.Provider, req.DepictionId, req.Model)

	var id int64
	err := row.Scan(&id)

	if err != nil {
		return nil, err
	}

	records_q := fmt.Sprintf("SELECT v.embedding, r.provider, r.depiction_id, r.subject_id, r.model, r.created, r.attributes FROM %s r, %s v  WHERE r.id = v.rowid AND r.id = ?", db.records_table.Name(), db.vec_table.Name())

	row = db.vec_db.QueryRowContext(ctx, records_q, id)

	return db.inflateRecord(ctx, row)
}

// RemoveRecord is not implemented and always returns an error.
func (db *SQLiteDatabase) RemoveRecord(ctx context.Context, req *embeddingsdb.RemoveRecordRequest, opts ...options.Option) error {
	return fmt.Errorf("Not implemented")
}

// SimilarRecords finds records whose embeddings are similar to 'req.Embeddings' using a sqlite-vec nearest neighbour query.
// Records with a depiction ID in 'req.Exclude' are omitted, as are those with a distance of 0 or greater than the maximum distance.
// The maximum distance, maximum results and similar provider may be set using 'opts'; otherwise the database defaults are used.
func (db *SQLiteDatabase) SimilarRecords(ctx context.Context, req *embeddingsdb.SimilarRecordsRequest, opts ...options.Option) ([]*embeddingsdb.SimilarRecord, error) {

	max_distance := options.GetMaxDistanceFromOptions(ctx, opts...)
	max_results := options.GetMaxResultsFromOptions(ctx, opts...)
	similar_provider := options.GetSimilarProviderFromOptions(ctx, opts...)

	if max_distance == nil {
		max_distance = &db.max_distance
	}

	if max_results == nil {
		max_results = &db.max_results
	}

	enc_e, err := sfom_sqlite.SerializeFloat32Vec(req.Embeddings)

	if err != nil {
		return nil, err
	}

	conditions := make([]string, 0)

	args := []any{
		enc_e,
	}

	results := make([]*embeddingsdb.SimilarRecord, 0)

	var q string

	switch db.compression {
	case sfom_sqlite.VectorQuantizeCompression:

		q = fmt.Sprintf("SELECT v.distance, r.provider, r.depiction_id, r.subject_id, r.attributes FROM %s r, %s v", db.records_table.Name(), db.vec_table.Name())

		conditions = append(conditions, "v.embedding MATCH vec_quantize_binary(?) AND r.id = v.rowid")

	case sfom_sqlite.VectorMatroyshkaCompression:

		q = fmt.Sprintf("SELECT v.distance, r.provider, r.depiction_id, r.subject_id, r.attributes FROM %s r, %s v", db.records_table.Name(), db.vec_table.Name())

		conditions = append(conditions, fmt.Sprintf("v.embedding MATCH vec_normalize(vec_slice(?, 0, %d)) AND r.id = v.rowid", sfom_sqlite.VectorMatroyshkaDimensions))

	case sfom_sqlite.VectorDefaultCompression:

		q = fmt.Sprintf("SELECT v.distance, r.provider, r.depiction_id, r.subject_id, r.attributes FROM %s r, %s v", db.records_table.Name(), db.vec_table.Name())

		conditions = append(conditions, "v.embedding MATCH ? AND r.id = v.rowid")

	default:
		return nil, fmt.Errorf("Invalid or unsupported compression '%s'", db.compression)
	}

	conditions = append(conditions, "v.distance > 0")
	conditions = append(conditions, fmt.Sprintf("v.distance <= %f", *max_distance))
	conditions = append(conditions, fmt.Sprintf("k=%d", *max_results))

	// replace with ProviderOptions

	if similar_provider != nil {
		conditions = append(conditions, "r.provider = ?")
		args = append(args, *similar_provider)
	}

	count_exclude := len(req.Exclude)

	if count_exclude > 0 {

		placeholders := make([]string, count_exclude)

		for i := range count_exclude {
			args = append(args, req.Exclude[i])
			placeholders[i] = "?"
		}

		conditions = append(conditions, fmt.Sprintf("r.depiction_id NOT IN (%s)", strings.Join(placeholders, ",")))
	}

	conditions = append(conditions, "r.model = ?")
	args = append(args, req.Model)

	q = fmt.Sprintf("%s WHERE %s", q, strings.Join(conditions, " AND "))

	rows, err := db.vec_db.QueryContext(ctx, q, args...)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	for rows.Next() {

		var distance float32
		var provider string
		var depiction_id string
		var subject_id string
		var str_attrs string

		err := rows.Scan(&distance, &provider, &depiction_id, &subject_id, &str_attrs)

		if err != nil {
			return nil, err
		}

		var attrs map[string]string

		err = json.Unmarshal([]byte(str_attrs), &attrs)

		if err != nil {
			return nil, err
		}

		rec := &embeddingsdb.SimilarRecord{
			Provider:    provider,
			DepictionId: depiction_id,
			SubjectId:   subject_id,
			Attributes:  attrs,
			Distance:    distance,
		}

		results = append(results, rec)
	}

	err = rows.Close()

	if err != nil {
		return nil, err
	}

	err = rows.Err()

	if err != nil {
		return nil, err
	}

	return results, nil
}

// LastUpdate returns the most recent last modified Unix timestamp in the records table.
func (db *SQLiteDatabase) LastUpdate(ctx context.Context, opts ...options.Option) (int64, error) {

	q := fmt.Sprintf("SELECT lastmodified FROM %s ORDER BY lastmodified DESC LIMIT 1", db.records_table.Name())

	row := db.vec_db.QueryRowContext(ctx, q)

	var lastmod int64
	err := row.Scan(&lastmod)

	return lastmod, err
}

// URI returns the URI string used to instantiate the database.
func (db *SQLiteDatabase) URI() string {
	return db.db_uri
}

// ListRecords returns a paginated (countable) list of records ordered by subject ID, depiction ID and model.
// Records may be filtered using [options.FilterOption] options, whose keys are used as column names in the query.
func (db *SQLiteDatabase) ListRecords(ctx context.Context, pg_opts pagination.Options, opts ...options.Option) ([]*embeddingsdb.Record, pagination.Results, error) {

	q := fmt.Sprintf("SELECT v.embedding, r.provider, r.depiction_id, r.subject_id, r.model, r.created, r. attributes FROM %s r, %s v WHERE r.id=v.rowid", db.records_table.Name(), db.vec_table.Name())

	filters := options.GetAllFiltersFromOptions(ctx, opts...)
	args := make([]any, len(filters))

	if len(filters) > 0 {

		where := make([]string, len(filters))

		for i, f := range filters {
			where[i] = fmt.Sprintf("r.%s = ?", f.Key())
			args[i] = f.Value()
		}

		q = fmt.Sprintf("%s AND %s", q, strings.Join(where, " AND "))
	}

	q = fmt.Sprintf("%s ORDER BY r.subject_id, r.depiction_id, r.model ASC", q)

	rsp, err := pagination_sql.QueryPaginated(db.vec_db, pg_opts, q, args...)

	if err != nil {
		slog.Error("Failed to list SQLite records", "error", err, "query", q, "args", args)
		return nil, nil, err
	}

	pg := rsp.Results()

	rows := rsp.Rows()
	defer rows.Close()

	records := make([]*embeddingsdb.Record, 0)

	for rows.Next() {

		r, err := db.inflateRecord(ctx, rows)

		if err != nil {
			return nil, nil, err
		}

		records = append(records, r)
	}

	err = rows.Close()

	if err != nil {
		return nil, nil, err
	}

	err = rows.Err()

	if err != nil {
		return nil, nil, err
	}

	return records, pg, nil
}

// CountRecords returns the total number of records indexed in the SQLite "records" table.
func (db *SQLiteDatabase) CountRecords(ctx context.Context, opts ...options.Option) (int64, error) {

	q := fmt.Sprintf("SELECT COUNT(id) FROM %s", db.records_table.Name())

	row := db.vec_db.QueryRowContext(ctx, q)
	var count int64

	err := row.Scan(&count)
	return count, err
}

// IterateRecords returns an iterator over all the records in the database ordered by creation time. Errors are yielded alongside nil records.
func (db *SQLiteDatabase) IterateRecords(ctx context.Context, opts ...options.Option) iter.Seq2[*embeddingsdb.Record, error] {

	return func(yield func(*embeddingsdb.Record, error) bool) {

		q := fmt.Sprintf("SELECT v.embedding, r.provider, r.depiction_id, r.subject_id, r.model, r.created, r. attributes FROM %s r, %s v WHERE r.id=v.rowid ORDER BY r.created ASC", db.records_table.Name(), db.vec_table.Name())

		rows, err := db.vec_db.QueryContext(ctx, q)

		if err != nil {
			yield(nil, fmt.Errorf("Failed to execute query (%s), %w", q, err))
			return
		}

		defer rows.Close()

		for rows.Next() {

			r, err := db.inflateRecord(ctx, rows)

			if err != nil {

				if !yield(nil, err) {
					return
				}

				continue
			}

			if !yield(r, nil) {
				return
			}
		}

		err = rows.Close()

		if err != nil && !yield(nil, err) {
			return
		}

		err = rows.Err()

		if err != nil && !yield(nil, err) {
			return
		}
	}
}

// Models returns the sorted, unique list of models across all records. Provider options are not currently applied.
func (db *SQLiteDatabase) Models(ctx context.Context, opts ...options.Option) ([]string, error) {

	models := make([]string, 0)

	q := fmt.Sprintf("SELECT DISTINCT(model) FROM %s ORDER BY model ASC", db.records_table.Name())

	// handle providers here

	rows, err := db.vec_db.QueryContext(ctx, q)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	for rows.Next() {

		var model string

		err := rows.Scan(&model)

		if err != nil {
			return nil, err
		}

		models = append(models, model)
	}

	err = rows.Close()

	if err != nil {
		return nil, err
	}

	err = rows.Err()

	if err != nil {
		return nil, err
	}

	return models, nil
}

// Providers returns the sorted, unique list of providers across all records.
func (db *SQLiteDatabase) Providers(ctx context.Context, opts ...options.Option) ([]string, error) {

	providers := make([]string, 0)

	q := fmt.Sprintf("SELECT DISTINCT(provider) FROM %s ORDER BY provider ASC", db.records_table.Name())
	rows, err := db.vec_db.QueryContext(ctx, q)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	for rows.Next() {

		var provider string

		err := rows.Scan(&provider)

		if err != nil {
			return nil, err
		}

		providers = append(providers, provider)
	}

	err = rows.Close()

	if err != nil {
		return nil, err
	}

	err = rows.Err()

	if err != nil {
		return nil, err
	}

	return providers, nil
}

// Dimensions returns the list containing the configured number of dimensions for the database.
func (db *SQLiteDatabase) Dimensions(ctx context.Context, opts ...options.Option) ([]int, error) {
	return []int{db.dimensions}, nil
}

// PaginationType returns [CountablePaginationType].
func (db *SQLiteDatabase) PaginationType(ctx context.Context, opts ...options.Option) (PaginationType, error) {
	return CountablePaginationType, nil
}

// Close closes the underlying SQLite database connection.
func (db *SQLiteDatabase) Close(ctx context.Context) error {
	return db.vec_db.Close()
}

func (db *SQLiteDatabase) inflateRecord(ctx context.Context, rows any) (*embeddingsdb.Record, error) {

	var enc_embeddings []byte
	var provider string
	var depiction_id string
	var subject_id string
	var model string
	var created int64
	var str_attrs string

	var err error

	switch rows.(type) {
	case *sql.Row:
		err = rows.(*sql.Row).Scan(&enc_embeddings, &provider, &depiction_id, &subject_id, &model, &created, &str_attrs)
	case *sql.Rows:
		err = rows.(*sql.Rows).Scan(&enc_embeddings, &provider, &depiction_id, &subject_id, &model, &created, &str_attrs)
	default:
		return nil, fmt.Errorf("Invalid row type")
	}

	if err != nil {
		return nil, err
	}

	logger := slog.Default()
	logger = logger.With("provider", provider)
	logger = logger.With("subject_id", subject_id)
	logger = logger.With("depiction_id", depiction_id)

	var attributes map[string]string
	err = json.Unmarshal([]byte(str_attrs), &attributes)

	if err != nil {
		return nil, err
	}

	r := &embeddingsdb.Record{
		Provider:    provider,
		SubjectId:   subject_id,
		DepictionId: depiction_id,
		Model:       model,
		Attributes:  attributes,
		Created:     created,
	}

	switch db.compression {
	case sfom_sqlite.VectorQuantizeCompression:
		r.Embeddings = sfom_sqlite.DeserializeQuantizedBinaryVec(enc_embeddings)
	default:
		e32, err := sfom_sqlite.DeserializeFloat32Vec(enc_embeddings)

		if err != nil {
			return nil, err
		}

		r.Embeddings = e32
	}

	return r, nil
}
