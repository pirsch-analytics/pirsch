package dimensions

import (
	"fmt"
)

// Step is a Dimension.
type Step struct {
	Number int
}

// Table implements the Dimension interface.
func (d Step) Table() []string {
	return []string{fmt.Sprintf("step%d", d.Number)}
}

// TableImported implements the Dimension interface.
func (d Step) TableImported() []string {
	return nil
}

// Column implements the Dimension interface.
func (d Step) Column(_ string) string {
	return ""
}

// ColumnImported implements the Dimension interface.
func (d Step) ColumnImported() string {
	return ""
}

// Expression implements the Dimension interface.
func (d Step) Expression(_ *DimensionExpressionOptions) string {
	return ""
}

// ExpressionImported implements the Dimension interface.
func (d Step) ExpressionImported(_ *DimensionExpressionOptions) string {
	return ""
}

// Args implements the Dimension interface.
func (d Step) Args() []any {
	return nil
}

// ScanType implements the Dimension interface.
func (d Step) ScanType() any {
	return nil
}

// Numeric implements the Dimension interface.
func (d Step) Numeric() bool {
	return false
}

// String implements the Dimension interface.
func (d Step) String() string {
	return "step"
}
