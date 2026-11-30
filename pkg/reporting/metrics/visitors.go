package metrics

import "github.com/pirsch-analytics/pirsch/v7/pkg"

// Visitors is a Metric.
type Visitors struct{}

// Table implements the Metric interface.
func (m Visitors) Table() []string {
	return []string{pkg.TableSessions, pkg.TablePageViews, pkg.TableEvents}
}

// JoinTable implements the Metric interface.
func (m Visitors) JoinTable() string {
	return ""
}

// Column implements the Metric interface.
func (m Visitors) Column() string {
	return "visitors"
}

// ColumnImported implements the Metric interface.
func (m Visitors) ColumnImported() string {
	return "visitors"
}

// Expression implements the Metric interface.
func (m Visitors) Expression(options *MetricExpressionOptions) (string, bool) {
	if options.Sample {
		return "toUInt64(round(uniq(visitor_id) * any(_sample_factor)))", false
	}

	return "toUInt64(uniq(visitor_id))", false
}

// ExpressionImported implements the Metric interface.
func (m Visitors) ExpressionImported() string {
	return "toUInt64(sum(visitors))"
}

// ScanType implements the Metric interface.
func (m Visitors) ScanType() any {
	return new(uint64)
}

// Zero implements the Metric interface.
func (m Visitors) Zero() any {
	return uint64(0)
}

// String implements the Metric interface.
func (m Visitors) String() string {
	return "visitors"
}
