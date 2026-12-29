package dimensions

import (
	"fmt"
	"time"

	"github.com/pirsch-analytics/pirsch/v7/pkg"
)

// Week is a Dimension.
type Week struct{}

// Table implements the Dimension interface.
func (d Week) Table() []string {
	return []string{pkg.TableSessions, pkg.TablePageViews, pkg.TableEvents}
}

// TableImported implements the Dimension interface.
func (d Week) TableImported() []string {
	return pkg.ImportedTables
}

// Column implements the Dimension interface.
func (d Week) Column(_ string) string {
	return "week"
}

// ColumnImported implements the Dimension interface.
func (d Week) ColumnImported() string {
	return "week"
}

// Expression implements the Dimension interface.
func (d Week) Expression(options *DimensionExpressionOptions) string {
	mode := weekdayMode(options)

	if options == nil || options.Timezone == nil {
		return fmt.Sprintf(`toStartOfWeek("time", %d)`, mode)
	}

	return fmt.Sprintf(`toStartOfWeek("time", %d, '%s')`, mode, options.Timezone.String())
}

// ExpressionImported implements the Dimension interface.
func (d Week) ExpressionImported(options *DimensionExpressionOptions) string {
	return fmt.Sprintf(`toStartOfWeek("date", %d)`, weekdayMode(options))
}

// Args implements the Dimension interface.
func (d Week) Args() []any {
	return nil
}

// ScanType implements the Dimension interface.
func (d Week) ScanType() any {
	return new(time.Time)
}

// Numeric implements the Dimension interface.
func (d Week) Numeric() bool {
	return false
}

// Fill implements the TimeDimension interface.
func (d Week) Fill(options *DimensionExpressionOptions, _ bool) string {
	tz := options.timezone()
	return fmt.Sprintf("WITH FILL FROM toStartOfWeek(toDate(?, '%s'), %d) TO toDate(?, '%s') + INTERVAL 1 DAY STEP INTERVAL 1 WEEK", tz, weekdayMode(options), tz)
}

// String implements the Dimension interface.
func (d Week) String() string {
	return "week"
}
