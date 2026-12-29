package metrics

import "encoding/json/v2"

// Metric is an (aggregated) result field, like the number of visitors.
type Metric interface {
	// Table returns the valid database tables for the Metric.
	Table() []string

	// JoinTable returns the secondary tables to query if the Metric cannot be calculated from the primary table.
	JoinTable() string

	// Column returns the database column name for the Metric.
	Column() string

	// ColumnImported returns the database column name for the Metric's imported statistics.
	ColumnImported() string

	// Expression returns the SQL expression for aggregation for the given table and if a subquery is required.
	// The subquery filters for the site_id and period. Returning true indicates that this Metric requires a subquery.
	// If sample is true, the table is sampled and absolute values must be extrapolated using _sample_factor.
	Expression(options *MetricExpressionOptions) (string, bool)

	// ExpressionImported returns the SQL expression for aggregation for the imported statistics table.
	ExpressionImported() string

	// ScanType returns a pointer to the type the value for this Metric scans into.
	ScanType() any

	// Zero returns the zero value for this Metric.
	Zero() any

	// String implements the fmt.Stringer interface.
	String() string
}

// DependentMetric is an optional interface for a Metric that is calculated from another Metric by referencing its column.
// The required Metric must be part of the same request.
type DependentMetric interface {
	// Requires returns the Metric this Metric is calculated from.
	Requires() Metric
}

// Required returns the Metric the given Metric is calculated from or nil.
func Required(m Metric) Metric {
	if d, ok := m.(DependentMetric); ok {
		return d.Requires()
	}

	return nil
}

// MetricExpressionOptions are the options for the Metric.Expression.
type MetricExpressionOptions struct {
	// Table is the database table the Metric is selected from.
	Table string

	// Sample is set to true if the table is sampled.
	// Absolute values must then be extrapolated using _sample_factor.
	Sample bool
}

// String implements the fmt.Stringer interface.
func (o *MetricExpressionOptions) String() string {
	b, _ := json.Marshal(o)
	return string(b)
}
