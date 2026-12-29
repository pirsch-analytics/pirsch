package dimensions

import (
	"fmt"
	"time"

	"github.com/pirsch-analytics/pirsch/v7/pkg"
)

// Minute is a Dimension.
type Minute struct{}

// Table implements the Dimension interface.
func (d Minute) Table() []string {
	return []string{pkg.TableSessions, pkg.TablePageViews, pkg.TableEvents}
}

// TableImported implements the Dimension interface.
func (d Minute) TableImported() []string {
	return nil
}

// Column implements the Dimension interface.
func (d Minute) Column(_ string) string {
	return "minute"
}

// ColumnImported implements the Dimension interface.
func (d Minute) ColumnImported() string {
	return ""
}

// Expression implements the Dimension interface.
func (d Minute) Expression(options *DimensionExpressionOptions) string {
	if options == nil || options.Timezone == nil {
		return `toStartOfMinute("time")`
	}

	return fmt.Sprintf(`toStartOfMinute("time", '%s')`, options.Timezone.String())
}

// ExpressionImported implements the Dimension interface.
func (d Minute) ExpressionImported(_ *DimensionExpressionOptions) string {
	return ""
}

// Args implements the Dimension interface.
func (d Minute) Args() []any {
	return nil
}

// ScanType implements the Dimension interface.
func (d Minute) ScanType() any {
	return new(time.Time)
}

// Numeric implements the Dimension interface.
func (d Minute) Numeric() bool {
	return false
}

// Fill implements the TimeDimension interface.
func (d Minute) Fill(options *DimensionExpressionOptions, includeTime bool) string {
	tz := options.timezone()

	if includeTime {
		return fmt.Sprintf("WITH FILL FROM toStartOfMinute(toDateTime(?, '%s')) TO toDateTime(?, '%s') STEP INTERVAL 1 MINUTE", tz, tz)
	}

	return fmt.Sprintf("WITH FILL FROM toStartOfDay(toDateTime(?, '%s')) TO toStartOfDay(toDateTime(?, '%s')) + INTERVAL 1 DAY STEP INTERVAL 1 MINUTE", tz, tz)
}

// String implements the Dimension interface.
func (d Minute) String() string {
	return "minute"
}
