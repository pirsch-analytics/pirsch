package dimensions

import (
	"github.com/pirsch-analytics/pirsch/v7/pkg"
)

// Browser is a Dimension.
type Browser struct{}

// Table implements the Dimension interface.
func (d Browser) Table() []string {
	return []string{pkg.TableSessions, pkg.TablePageViews, pkg.TableEvents}
}

// TableImported implements the Dimension interface.
func (d Browser) TableImported() []string {
	return []string{pkg.TableImportedBrowser}
}

// Column implements the Dimension interface.
func (d Browser) Column(_ string) string {
	return "browser"
}

// ColumnImported implements the Dimension interface.
func (d Browser) ColumnImported() string {
	return "browser"
}

// Expression implements the Dimension interface.
func (d Browser) Expression(_ *DimensionExpressionOptions) string {
	return ""
}

// ExpressionImported implements the Dimension interface.
func (d Browser) ExpressionImported(_ *DimensionExpressionOptions) string {
	return ""
}

// Args implements the Dimension interface.
func (d Browser) Args() []any {
	return nil
}

// ScanType implements the Dimension interface.
func (d Browser) ScanType() any {
	return new(string)
}

// Numeric implements the Dimension interface.
func (d Browser) Numeric() bool {
	return false
}

// String implements the Dimension interface.
func (d Browser) String() string {
	return "browser"
}
