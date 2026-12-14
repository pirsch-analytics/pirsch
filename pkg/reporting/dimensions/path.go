package dimensions

import (
	"github.com/pirsch-analytics/pirsch/v7/pkg"
)

// Path is a Dimension.
type Path struct{}

// Table implements the Dimension interface.
func (d Path) Table() []string {
	return []string{pkg.TablePageViews, pkg.TableEvents}
}

// TableImported implements the Dimension interface.
func (d Path) TableImported() []string {
	return []string{pkg.TableImportedPage}
}

// Column implements the Dimension interface.
func (d Path) Column(table string) string {
	// filter/join on entry path for metrics like the bounce rate
	if table == pkg.TableSessions {
		return "entry_path"
	}

	return "path"
}

// ColumnImported implements the Dimension interface.
func (d Path) ColumnImported() string {
	return "path"
}

// Expression implements the Dimension interface.
func (d Path) Expression(_ *DimensionExpressionOptions) string {
	return ""
}

// ExpressionImported implements the Dimension interface.
func (d Path) ExpressionImported(_ *DimensionExpressionOptions) string {
	return ""
}

// Args implements the Dimension interface.
func (d Path) Args() []any {
	return nil
}

// ScanType implements the Dimension interface.
func (d Path) ScanType() any {
	return new(string)
}

// Numeric implements the Dimension interface.
func (d Path) Numeric() bool {
	return false
}

// String implements the Dimension interface.
func (d Path) String() string {
	return "path"
}
