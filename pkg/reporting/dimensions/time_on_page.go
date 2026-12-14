package dimensions

import (
	"github.com/pirsch-analytics/pirsch/v7/pkg"
)

// TimeOnPage is a filter-only Dimension for the time spent on a page in seconds.
// It cannot be used to group results.
// When filtering page views, only matching page views are included.
// For sessions and events, sessions containing at least one matching page view are included.
type TimeOnPage struct{}

// Table implements the Dimension interface.
func (d TimeOnPage) Table() []string {
	return []string{pkg.TablePageViews, pkg.TableEvents}
}

// TableImported implements the Dimension interface.
func (d TimeOnPage) TableImported() []string {
	return nil
}

// Column implements the Dimension interface.
func (d TimeOnPage) Column(_ string) string {
	return "time_on_page"
}

// ColumnImported implements the Dimension interface.
func (d TimeOnPage) ColumnImported() string {
	return ""
}

// Expression implements the Dimension interface.
func (d TimeOnPage) Expression(_ *DimensionExpressionOptions) string {
	return ""
}

// ExpressionImported implements the Dimension interface.
func (d TimeOnPage) ExpressionImported(_ *DimensionExpressionOptions) string {
	return ""
}

// Args implements the Dimension interface.
func (d TimeOnPage) Args() []any {
	return nil
}

// ScanType implements the Dimension interface.
func (d TimeOnPage) ScanType() any {
	return new(uint32)
}

// Numeric implements the Dimension interface.
func (d TimeOnPage) Numeric() bool {
	return true
}

// String implements the Dimension interface.
func (d TimeOnPage) String() string {
	return "time_on_page"
}
