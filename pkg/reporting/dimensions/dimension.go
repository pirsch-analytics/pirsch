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

// AggregatedDimension is an optional interface for a Dimension that can be selected using an aggregation,
// instead of grouping the results by it.
type AggregatedDimension interface {
	// Aggregated returns true if the Dimension is selected using an aggregation.
	Aggregated() bool
}

// TimeDimension is an optional interface for a Dimension that orders results chronologically.
type TimeDimension interface {
	// Fill returns the SQL to fill gaps between the start and end of the period, which are passed as arguments.
	// An empty string is returned if gaps cannot be filled.
	Fill(options *DimensionExpressionOptions, includeTime bool) string
}

// EventMetaDimension is an optional interface for a Dimension that selects a value from the event metadata.
type EventMetaDimension interface {
	Dimension

	// MetaPath returns the path to the value within the event metadata.
	MetaPath() string

	// MetaColumnName returns the custom column name for the value.
	MetaColumnName() string

	// Select returns the SQL select expression for the value at given SQL JSON path.
	Select(path string) string
}

// IsAggregated returns true if the Dimension is selected using an aggregation.
func IsAggregated(d Dimension) bool {
	a, ok := d.(AggregatedDimension)
	return ok && a.Aggregated()
}

// IsTime returns true if the Dimension orders results chronologically.
func IsTime(d Dimension) bool {
	_, ok := d.(TimeDimension)
	return ok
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

// timezone returns the name of the timezone or UTC if not set.
func (o *DimensionExpressionOptions) timezone() string {
	if o == nil || o.Timezone == nil {
		return time.UTC.String()
	}

	return o.Timezone.String()
}

// String implements the fmt.Stringer interface.
func (o *DimensionExpressionOptions) String() string {
	b, _ := json.Marshal(o)
	return string(b)
}
