package dimensions

import (
	"github.com/pirsch-analytics/pirsch/v7/pkg"
)

// SessionEvents is a filter-only Dimension for the number of events in a session.
// It cannot be used to group results.
type SessionEvents struct {
	// Event optionally only counts events with this name.
	Event string
}

// Table implements the Dimension interface.
func (d SessionEvents) Table() []string {
	return []string{pkg.TableSessions, pkg.TablePageViews, pkg.TableEvents}
}

// TableImported implements the Dimension interface.
func (d SessionEvents) TableImported() []string {
	return nil
}

// Column implements the Dimension interface.
func (d SessionEvents) Column(_ string) string {
	return "session_events"
}

// ColumnImported implements the Dimension interface.
func (d SessionEvents) ColumnImported() string {
	return ""
}

// Expression implements the Dimension interface.
func (d SessionEvents) Expression(_ *DimensionExpressionOptions) string {
	return ""
}

// ExpressionImported implements the Dimension interface.
func (d SessionEvents) ExpressionImported(_ *DimensionExpressionOptions) string {
	return ""
}

// Args implements the Dimension interface.
func (d SessionEvents) Args() []any {
	return nil
}

// ScanType implements the Dimension interface.
func (d SessionEvents) ScanType() any {
	return new(uint64)
}

// Numeric implements the Dimension interface.
func (d SessionEvents) Numeric() bool {
	return true
}

// String implements the Dimension interface.
func (d SessionEvents) String() string {
	return "session_events"
}
