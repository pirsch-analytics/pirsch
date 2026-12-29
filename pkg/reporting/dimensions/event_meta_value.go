package dimensions

import (
	"fmt"

	"github.com/pirsch-analytics/pirsch/v7/pkg"
)

// EventMetaValue is a Dimension.
type EventMetaValue struct {
	// Path is the JSON path to extract the value.
	Path string

	// Type is the value type for casting.
	Type EventMetaType

	// ColumnName is the column name for the event metadata value to prevent collisions.
	// If not set, it will be set to meta_data_value by default.
	ColumnName string
}

// Table implements the Dimension interface.
func (d EventMetaValue) Table() []string {
	return []string{pkg.TableEvents}
}

// TableImported implements the Dimension interface.
func (d EventMetaValue) TableImported() []string {
	return nil
}

// Column implements the Dimension interface.
func (d EventMetaValue) Column(_ string) string {
	if d.ColumnName != "" {
		return d.ColumnName
	}

	return "meta_data_value"
}

// ColumnImported implements the Dimension interface.
func (d EventMetaValue) ColumnImported() string {
	return ""
}

// Expression implements the Dimension interface.
func (d EventMetaValue) Expression(_ *DimensionExpressionOptions) string {
	return "toString(meta_data)"
}

// ExpressionImported implements the Dimension interface.
func (d EventMetaValue) ExpressionImported(_ *DimensionExpressionOptions) string {
	return ""
}

// Args implements the Dimension interface.
func (d EventMetaValue) Args() []any {
	return nil
}

// ScanType implements the Dimension interface.
func (d EventMetaValue) ScanType() any {
	if d.Type == EventMetaTypeNone {
		// string, as the ClickHouse driver does not support reading into "any" and we manually need to parse it into JSON
		return new(string)
	}

	// unless we perform an aggregation, in which case we know the type
	if d.Type == EventMetaTypeInt {
		return new(int64)
	}

	return new(float64)
}

// Select returns the SQL select expression applying any configured function or type cast.
func (d EventMetaValue) Select(path string) string {
	switch d.Type {
	case EventMetaTypeFloat:
		return fmt.Sprintf("toFloat64OrZero(toString(meta_data%s)) %s", path, d.Column(""))
	case EventMetaTypeInt:
		return fmt.Sprintf("toInt64OrZero(toString(meta_data%s)) %s", path, d.Column(""))
	default:
		return fmt.Sprintf("toString(meta_data%s) %s", path, d.Column(""))
	}
}

// Numeric implements the Dimension interface.
func (d EventMetaValue) Numeric() bool {
	return false
}

// MetaPath implements the EventMetaDimension interface.
func (d EventMetaValue) MetaPath() string {
	return d.Path
}

// MetaColumnName implements the EventMetaDimension interface.
func (d EventMetaValue) MetaColumnName() string {
	return d.ColumnName
}

// String implements the Dimension interface.
func (d EventMetaValue) String() string {
	return "event_meta_value"
}
