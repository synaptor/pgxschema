// Package pgxschema is a opinionated database schema management library for Postgres.
//
// Documentation: https://github.com/synaptor/pgxschema
package pgxschema

// DatabaseSchema represents the schema of a database.
type DatabaseSchema struct {
	// Tables in the database.
	Tables []*TableSchema

	// Sequences in the database.
	Sequences []*SequenceSchema
}

// SequenceSchema represents the schema of a standalone sequence.
type SequenceSchema struct {
	// Name of the sequence.
	Name string

	// Increment of the sequence. Default - 1.
	Increment int64

	// Type is the data type of the sequence: ColumnTypeInteger or ColumnTypeBigint.
	// Zero value means bigint.
	Type ColumnType
}

// TableSchema represents the schema of a table.
type TableSchema struct {
	// Name of the table.
	Name string

	// Columns of the table.
	Columns []*ColumnSchema

	// Primary key columns (in order).
	PrimaryKey []string

	// Indexes on the table.
	Indexes []*IndexSchema

	// ForbiddenColumns are column names that must not exist in the table when syncing.
	// If any of these columns are present in the database, Sync and Plan will return an error.
	ForbiddenColumns []string
}

// IndexMethod is the access method of an index.
type IndexMethod string

const (
	IndexMethodBtree IndexMethod = "btree"
	IndexMethodHash  IndexMethod = "hash"
	IndexMethodGin   IndexMethod = "gin"
	IndexMethodGist  IndexMethod = "gist"
	IndexMethodBrin  IndexMethod = "brin"
)

// IndexSchema represents the schema of an index.
type IndexSchema struct {
	// Name of the index (optional).
	Name string

	// Columns in the index (in order).
	Columns []string

	// Unique indicates if the index enforces uniqueness.
	Unique bool

	// Method is the index access method. Zero value means btree.
	Method IndexMethod

	// Where is the partial-index predicate (SQL expression only, without the WHERE keyword).
	// Must match pg_get_expr output, e.g. "(server_id IS NULL)".
	// When non-empty, Name must be set explicitly.
	Where string
}

// ColumnSchema represents the schema of a column.
type ColumnSchema struct {
	// Name of the column.
	Name string

	// Type of the column.
	Type ColumnType

	// Length of the column (for types that support it, e.g. varchar, decimal).
	Length int

	// Precision of the column (for types that support it, e.g. decimal).
	Precision int

	// WithTimezone indicates if the column has timezone information (for timestamp types).
	WithTimezone bool

	// ArrayDims is the number of array dimensions (0 = scalar, 1 = 1-dimensional array).
	ArrayDims int

	// Nullable indicates if the column is nullable.
	Nullable bool

	// Default value of the column (as an SQL expression).
	Default string
}

// ColumnType represents the base type of a column.
type ColumnType string

const (
	ColumnTypeInteger   ColumnType = "integer"
	ColumnTypeSerial    ColumnType = "serial"
	ColumnTypeBigint    ColumnType = "bigint"
	ColumnTypeBigserial ColumnType = "bigserial"
	ColumnTypeNumeric   ColumnType = "numeric"
	ColumnTypeVarchar   ColumnType = "varchar"
	ColumnTypeText      ColumnType = "text"
	ColumnTypeBoolean   ColumnType = "boolean"
	ColumnTypeTimestamp ColumnType = "timestamp"
	ColumnTypeBytes     ColumnType = "bytes"
)
