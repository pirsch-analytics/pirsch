package dimensions

import (
	"encoding/json/v2"
	"time"
)

// Dimension is a field results are grouped by.
type Dimension interface {
	// Table returns the valid database tables for the Dimension.
	Table() []string

	// TableImported returns the valid database tables for the Dimension's imported statistics.
	TableImported() []string

	// Column returns the database column name for the given table for the Dimension.
	// This also handles "joins" by potentially returning an entirely different column (like entry_path instead of path for bounces).
	Column(string) string

	// ColumnImported returns the database column name for the Metric's imported statistics.
	ColumnImported() string

	// Expression returns the SQL aggregation expression for the given options.
	// If empty, the Column name will be used instead.
	Expression(*DimensionExpressionOptions) string

	// ExpressionImported returns the SQL expression for aggregation for the imported statistics table.
	ExpressionImported(*DimensionExpressionOptions) string

	// Args returns optional arguments for the Expression.
	Args() []any

	// ScanType returns a pointer to the type the value for this Dimension scans into.
	ScanType() any

	// Numeric returns true if the Dimension is a number that can be filtered using comparison operators.
	Numeric() bool

	// String implements the fmt.Stringer interface.
	String() string
}

// DimensionExpressionOptions are the options for the Dimension.Expression.
type DimensionExpressionOptions struct {
	// Table is the table for the Dimension.Expression.
	Table string

	// Timezone is the timezone.
	Timezone *time.Location

	// WeekdayMode sets the start day of the week.
	WeekdayMode int
}

// String implements the fmt.Stringer interface.
func (o *DimensionExpressionOptions) String() string {
	b, _ := json.Marshal(o)
	return string(b)
}
