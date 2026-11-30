package metrics

import "github.com/pirsch-analytics/pirsch/v7/pkg"

// Bounces is a Metric.
type Bounces struct{}

// Table implements the Metric interface.
func (m Bounces) Table() []string {
	return []string{pkg.TableSessions}
}

// JoinTable implements the Metric interface.
func (m Bounces) JoinTable() string {
	return pkg.TableSessions
}

// Column implements the Metric interface.
func (m Bounces) Column() string {
	return "bounces"
}

// ColumnImported implements the Metric interface.
func (m Bounces) ColumnImported() string {
	return "bounces"
}

// Expression implements the Metric interface.
func (m Bounces) Expression(options *MetricExpressionOptions) (string, bool) {
	if options.Sample {
		return "toUInt64(round(sum(is_bounce * sign) * any(_sample_factor)))", false
	}

	return "toUInt64(sum(is_bounce * sign))", false
}

// ExpressionImported implements the Metric interface.
func (m Bounces) ExpressionImported() string {
	return "toUInt64(sum(bounces))"
}

// ScanType implements the Metric interface.
func (m Bounces) ScanType() any {
	return new(uint64)
}

// Zero implements the Metric interface.
func (m Bounces) Zero() any {
	return uint64(0)
}

// String implements the Metric interface.
func (m Bounces) String() string {
	return "bounces"
}
