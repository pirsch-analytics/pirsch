package dimensions

import (
	"fmt"
	"time"

	"github.com/pirsch-analytics/pirsch/v7/pkg"
)

// Hour is a Dimension.
type Hour struct{}

// Table implements the Dimension interface.
func (d Hour) Table() []string {
	return []string{pkg.TableSessions, pkg.TablePageViews, pkg.TableEvents}
}

// TableImported implements the Dimension interface.
func (d Hour) TableImported() []string {
	return nil
}

// Column implements the Dimension interface.
func (d Hour) Column(_ string) string {
	return "hour"
}

// ColumnImported implements the Dimension interface.
func (d Hour) ColumnImported() string {
	return ""
}

// Expression implements the Dimension interface.
func (d Hour) Expression(options *DimensionExpressionOptions) string {
	if options == nil || options.Timezone == nil {
		return `toStartOfHour("time")`
	}

	return fmt.Sprintf(`toStartOfHour("time", '%s')`, options.Timezone.String())
}

// ExpressionImported implements the Dimension interface.
func (d Hour) ExpressionImported(_ *DimensionExpressionOptions) string {
	return ""
}

// Args implements the Dimension interface.
func (d Hour) Args() []any {
	return nil
}

// ScanType implements the Dimension interface.
func (d Hour) ScanType() any {
	return new(time.Time)
}

// Numeric implements the Dimension interface.
func (d Hour) Numeric() bool {
	return false
}

// Fill implements the TimeDimension interface.
func (d Hour) Fill(options *DimensionExpressionOptions, includeTime bool) string {
	tz := options.timezone()

	if includeTime {
		return fmt.Sprintf("WITH FILL FROM toStartOfHour(toDateTime(?, '%s')) TO toDateTime(?, '%s') STEP INTERVAL 1 HOUR", tz, tz)
	}

	return fmt.Sprintf("WITH FILL FROM toStartOfDay(toDateTime(?, '%s')) TO toStartOfDay(toDateTime(?, '%s')) + INTERVAL 1 DAY STEP INTERVAL 1 HOUR", tz, tz)
}

// String implements the Dimension interface.
func (d Hour) String() string {
	return "hour"
}
