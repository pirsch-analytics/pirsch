package metrics

import (
	"fmt"

	"github.com/pirsch-analytics/pirsch/v7/pkg"
)

// PageViews is a Metric.
type PageViews struct {
	// Max if set to true, returns the maximum value for this metric.
	Max bool
}

// Table implements the Metric interface.
func (m PageViews) Table() []string {
	if m.Max {
		return []string{pkg.TableSessions}
	}

	return []string{pkg.TableSessions, pkg.TablePageViews}
}

// JoinTable implements the Metric interface.
func (m PageViews) JoinTable() string {
	// the maximum number of page views is only stored for sessions
	if m.Max {
		return pkg.TableSessions
	}

	return ""
}

// Column implements the Metric interface.
func (m PageViews) Column() string {
	return "page_views"
}

// ColumnImported implements the Metric interface.
func (m PageViews) ColumnImported() string {
	return "page_views"
}

// Expression implements the Metric interface.
func (m PageViews) Expression(options *MetricExpressionOptions) (string, bool) {
	if m.Max {
		return "toUInt64(max(page_views))", false
	}

	expression := "count(*)"

	if options.Table == pkg.TableSessions {
		expression = "sum(page_views * sign)"
	}

	if options.Sample {
		return fmt.Sprintf("toUInt64(round(%s * any(_sample_factor)))", expression), false
	}

	return fmt.Sprintf("toUInt64(%s)", expression), false
}

// ExpressionImported implements the Metric interface.
func (m PageViews) ExpressionImported() string {
	return "toUInt64(sum(views))"
}

// ScanType implements the Metric interface.
func (m PageViews) ScanType() any {
	return new(uint64)
}

// Zero implements the Metric interface.
func (m PageViews) Zero() any {
	return uint64(0)
}

// String implements the Metric interface.
func (m PageViews) String() string {
	return "page_views"
}
