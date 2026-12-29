package dimensions

import (
	"github.com/pirsch-analytics/pirsch/v7/pkg"
)

// EventMetaKey is a Dimension.
// It returns all paths for an event metadata field.
type EventMetaKey struct {
	// Any specifies whether the result set should not be grouped by the metadata keys.
	// The keys of all events in a group are merged into a single sorted list instead.
	Any bool
}

// Table implements the Dimension interface.
func (d EventMetaKey) Table() []string {
	return []string{pkg.TableEvents}
}

// TableImported implements the Dimension interface.
func (d EventMetaKey) TableImported() []string {
	return nil
}

// Column implements the Dimension interface.
func (d EventMetaKey) Column(_ string) string {
	return "meta_data"
}

// ColumnImported implements the Dimension interface.
func (d EventMetaKey) ColumnImported() string {
	return ""
}

// Expression implements the Dimension interface.
func (d EventMetaKey) Expression(_ *DimensionExpressionOptions) string {
	if d.Any {
		return "arraySort(groupUniqArrayArray(JSONAllPaths(meta_data)))"
	}

	return "JSONAllPaths(meta_data)"
}

// ExpressionImported implements the Dimension interface.
func (d EventMetaKey) ExpressionImported(_ *DimensionExpressionOptions) string {
	return ""
}

// Args implements the Dimension interface.
func (d EventMetaKey) Args() []any {
	return nil
}

// ScanType implements the Dimension interface.
func (d EventMetaKey) ScanType() any {
	return new([]string)
}

// Numeric implements the Dimension interface.
func (d EventMetaKey) Numeric() bool {
	return false
}

// Aggregated implements the AggregatedDimension interface.
func (d EventMetaKey) Aggregated() bool {
	return d.Any
}

// String implements the Dimension interface.
func (d EventMetaKey) String() string {
	return "event_meta_key"
}
