package dimensions

import (
	"github.com/pirsch-analytics/pirsch/v7/pkg"
)

// UTMContent is a Dimension.
type UTMContent struct{}

// Table implements the Dimension interface.
func (d UTMContent) Table() []string {
	return []string{pkg.TableSessions, pkg.TablePageViews, pkg.TableEvents}
}

// TableImported implements the Dimension interface.
func (d UTMContent) TableImported() []string {
	return nil
}

// Column implements the Dimension interface.
func (d UTMContent) Column(_ string) string {
	return "utm_content"
}

// ColumnImported implements the Dimension interface.
func (d UTMContent) ColumnImported() string {
	return ""
}

// Expression implements the Dimension interface.
func (d UTMContent) Expression(_ *DimensionExpressionOptions) string {
	return ""
}

// ExpressionImported implements the Dimension interface.
func (d UTMContent) ExpressionImported(_ *DimensionExpressionOptions) string {
	return ""
}

// Args implements the Dimension interface.
func (d UTMContent) Args() []any {
	return nil
}

// ScanType implements the Dimension interface.
func (d UTMContent) ScanType() any {
	return new(string)
}

// Numeric implements the Dimension interface.
func (d UTMContent) Numeric() bool {
	return false
}

// String implements the Dimension interface.
func (d UTMContent) String() string {
	return "utm_content"
}
