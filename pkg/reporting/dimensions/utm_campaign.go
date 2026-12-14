package dimensions

import (
	"github.com/pirsch-analytics/pirsch/v7/pkg"
)

// UTMCampaign is a Dimension.
type UTMCampaign struct{}

// Table implements the Dimension interface.
func (d UTMCampaign) Table() []string {
	return []string{pkg.TableSessions, pkg.TablePageViews, pkg.TableEvents}
}

// TableImported implements the Dimension interface.
func (d UTMCampaign) TableImported() []string {
	return []string{pkg.TableImportedUTMCampaign}
}

// Column implements the Dimension interface.
func (d UTMCampaign) Column(_ string) string {
	return "utm_campaign"
}

// ColumnImported implements the Dimension interface.
func (d UTMCampaign) ColumnImported() string {
	return "utm_campaign"
}

// Expression implements the Dimension interface.
func (d UTMCampaign) Expression(_ *DimensionExpressionOptions) string {
	return ""
}

// ExpressionImported implements the Dimension interface.
func (d UTMCampaign) ExpressionImported(_ *DimensionExpressionOptions) string {
	return ""
}

// Args implements the Dimension interface.
func (d UTMCampaign) Args() []any {
	return nil
}

// ScanType implements the Dimension interface.
func (d UTMCampaign) ScanType() any {
	return new(string)
}

// Numeric implements the Dimension interface.
func (d UTMCampaign) Numeric() bool {
	return false
}

// String implements the Dimension interface.
func (d UTMCampaign) String() string {
	return "utm_campaign"
}
