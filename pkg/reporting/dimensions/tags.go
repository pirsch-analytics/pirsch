package dimensions

import (
	"github.com/pirsch-analytics/pirsch/v7/pkg"
)

// Tags is a Dimension.
type Tags struct{}

// Table implements the Dimension interface.
func (d Tags) Table() []string {
	return []string{pkg.TablePageViews}
}

// TableImported implements the Dimension interface.
func (d Tags) TableImported() []string {
	return nil
}

// Column implements the Dimension interface.
func (d Tags) Column(_ string) string {
	return "tags"
}

// ColumnImported implements the Dimension interface.
func (d Tags) ColumnImported() string {
	return ""
}

// Expression implements the Dimension interface.
func (d Tags) Expression(_ *DimensionExpressionOptions) string {
	return ""
}

// ExpressionImported implements the Dimension interface.
func (d Tags) ExpressionImported(_ *DimensionExpressionOptions) string {
	return ""
}

// Args implements the Dimension interface.
func (d Tags) Args() []any {
	return nil
}

// ScanType implements the Dimension interface.
func (d Tags) ScanType() any {
	// string, as the ClickHouse driver does not support reading into "any" and we manually need to parse it into JSON
	return new(map[string]string)
}

// Numeric implements the Dimension interface.
func (d Tags) Numeric() bool {
	return false
}

// String implements the Dimension interface.
func (d Tags) String() string {
	return "tags"
}
