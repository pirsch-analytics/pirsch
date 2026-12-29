package dimensions

import (
	"fmt"

	"github.com/pirsch-analytics/pirsch/v7/pkg"
)

// Referrer is a Dimension.
type Referrer struct {
	// Any specifies whether the result set should not be grouped by the referrer.
	Any bool
}

// Table implements the Dimension interface.
func (d Referrer) Table() []string {
	return []string{pkg.TableSessions, pkg.TablePageViews, pkg.TableEvents}
}

// TableImported implements the Dimension interface.
func (d Referrer) TableImported() []string {
	return []string{pkg.TableImportedReferrer}
}

// Column implements the Dimension interface.
func (d Referrer) Column(_ string) string {
	return "referrer"
}

// ColumnImported implements the Dimension interface.
func (d Referrer) ColumnImported() string {
	return "referrer"
}

// Expression implements the Dimension interface.
func (d Referrer) Expression(options *DimensionExpressionOptions) string {
	if d.Any {
		return fmt.Sprintf("any(%s)", d.referrerExpression(options.Table))
	}

	return d.referrerExpression(options.Table)
}

// ExpressionImported implements the Dimension interface.
func (d Referrer) ExpressionImported(_ *DimensionExpressionOptions) string {
	return ""
}

// Args implements the Dimension interface.
func (d Referrer) Args() []any {
	return nil
}

// ScanType implements the Dimension interface.
func (d Referrer) ScanType() any {
	return new(string)
}

// Numeric implements the Dimension interface.
func (d Referrer) Numeric() bool {
	return false
}

// Aggregated implements the AggregatedDimension interface.
func (d Referrer) Aggregated() bool {
	return d.Any
}

// String implements the Dimension interface.
func (d Referrer) String() string {
	return "referrer"
}

func (d Referrer) referrerExpression(table string) string {
	referrer, referrerName := "referrer", "referrer_name"

	if table != "" {
		referrer = fmt.Sprintf(`"%s"."referrer"`, table)
		referrerName = fmt.Sprintf(`"%s"."referrer_name"`, table)
	}

	return fmt.Sprintf("if(%s = '', %s, %s)", referrer, referrerName, referrer)
}
