package dimensions

import (
	"fmt"
	"time"

	"github.com/pirsch-analytics/pirsch/v7/pkg"
)

// Year is a Dimension.
type Year struct{}

// Table implements the Dimension interface.
func (d Year) Table() []string {
	return []string{pkg.TableSessions, pkg.TablePageViews, pkg.TableEvents}
}

// TableImported implements the Dimension interface.
func (d Year) TableImported() []string {
	return pkg.ImportedTables
}

// Column implements the Dimension interface.
func (d Year) Column(_ string) string {
	return "year"
}

// ColumnImported implements the Dimension interface.
func (d Year) ColumnImported() string {
	return "year"
}

// Expression implements the Dimension interface.
func (d Year) Expression(options *DimensionExpressionOptions) string {
	if options == nil || options.Timezone == nil {
		return `toStartOfYear("time")`
	}

	return fmt.Sprintf(`toStartOfYear("time", '%s')`, options.Timezone.String())
}

// ExpressionImported implements the Dimension interface.
func (d Year) ExpressionImported(_ *DimensionExpressionOptions) string {
	return `toStartOfYear("date")`
}

// Args implements the Dimension interface.
func (d Year) Args() []any {
	return nil
}

// ScanType implements the Dimension interface.
func (d Year) ScanType() any {
	return new(time.Time)
}

// Numeric implements the Dimension interface.
func (d Year) Numeric() bool {
	return false
}

// Fill implements the TimeDimension interface.
func (d Year) Fill(options *DimensionExpressionOptions, _ bool) string {
	tz := options.timezone()
	return fmt.Sprintf("WITH FILL FROM toStartOfYear(toDate(?, '%s')) TO toDate(?, '%s') + INTERVAL 1 DAY STEP INTERVAL 1 YEAR", tz, tz)
}

// String implements the Dimension interface.
func (d Year) String() string {
	return "year"
}
