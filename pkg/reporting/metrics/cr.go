package metrics

import (
	"github.com/pirsch-analytics/pirsch/v7/pkg"
)

// CR is a Metric.
type CR struct{}

// Table implements the Metric interface.
func (m CR) Table() []string {
	return []string{pkg.TableSessions, pkg.TablePageViews, pkg.TableEvents}
}

// JoinTable implements the Metric interface.
func (m CR) JoinTable() string {
	return ""
}

// Column implements the Metric interface.
func (m CR) Column() string {
	return "cr"
}

// ColumnImported implements the Metric interface.
func (m CR) ColumnImported() string {
	return "cr"
}

// Expression implements the Metric interface.
func (m CR) Expression(_ *MetricExpressionOptions) (string, bool) {
	return `toFloat64OrDefault(visitors / greatest((SELECT uniq(visitor_id) FROM "session_v7" %s), 1))`, true
}

// ExpressionImported implements the Metric interface.
func (m CR) ExpressionImported() string {
	return "toFloat64OrDefault(visitors / greatest(sum(visitors), 1))"
}

// ScanType implements the Metric interface.
func (m CR) ScanType() any {
	return new(float64)
}

// Zero implements the Metric interface.
func (m CR) Zero() any {
	return float64(0)
}

// Requires implements the DependentMetric interface.
func (m CR) Requires() Metric {
	return Visitors{}
}

// String implements the Metric interface.
func (m CR) String() string {
	return "cr"
}
