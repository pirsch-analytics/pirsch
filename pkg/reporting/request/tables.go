package request

import (
	"fmt"
	"slices"
	"strings"

	"github.com/pirsch-analytics/pirsch/v7/pkg"
	"github.com/pirsch-analytics/pirsch/v7/pkg/reporting/dimensions"
	"github.com/pirsch-analytics/pirsch/v7/pkg/reporting/metrics"
)

var (
	tablePriority = map[string]int{
		pkg.TableSessions:  1,
		pkg.TablePageViews: 2,
		pkg.TableEvents:    2,
	}

	// tableColumns are the columns of the sessions, page views, and events tables.
	tableColumns = map[string][]string{
		pkg.TableSessions: {"sign", "version", "site_id", "visitor_id", "session_id", "time", "start", "duration_seconds",
			"hostname", "entry_title", "exit_title", "is_bounce", "entry_path", "exit_path", "page_views", "language",
			"country_code", "region", "city", "referrer", "referrer_name", "referrer_icon", "os", "os_version", "browser",
			"browser_version", "platform", "screen_class", "utm_source", "utm_medium", "utm_campaign", "utm_content",
			"utm_term", "channel", "extended"},
		pkg.TablePageViews: {"site_id", "visitor_id", "session_id", "time", "duration_seconds", "hostname", "path", "title",
			"language", "country_code", "region", "city", "referrer", "referrer_name", "referrer_icon", "os", "os_version",
			"browser", "browser_version", "platform", "screen_class", "utm_source", "utm_medium", "utm_campaign",
			"utm_content", "utm_term", "tags", "channel"},
		pkg.TableEvents: {"site_id", "visitor_id", "session_id", "time", "hostname", "name", "meta_data", "path", "title",
			"language", "country_code", "region", "city", "referrer", "referrer_name", "referrer_icon", "os", "os_version",
			"browser", "browser_version", "platform", "screen_class", "utm_source", "utm_medium", "utm_campaign",
			"utm_content", "utm_term", "channel"},
	}

	// importedMetricColumns are the columns metrics can be calculated from in imported statistics tables.
	importedMetricColumns = []string{"visitors", "views", "sessions", "bounces", "session_duration"}

	// importedTableMetricColumns are the metric columns available in each imported statistics table.
	importedTableMetricColumns = map[string][]string{
		pkg.TableImportedVisitors:    {"visitors", "views", "sessions", "bounces", "session_duration"},
		pkg.TableImportedPage:        {"visitors", "views", "sessions", "bounces"},
		pkg.TableImportedEntryPage:   {"visitors", "sessions"},
		pkg.TableImportedExitPage:    {"visitors", "sessions"},
		pkg.TableImportedReferrer:    {"visitors", "sessions", "bounces"},
		pkg.TableImportedBrowser:     {"visitors"},
		pkg.TableImportedCity:        {"visitors"},
		pkg.TableImportedCountry:     {"visitors"},
		pkg.TableImportedDevice:      {"visitors"},
		pkg.TableImportedLanguage:    {"visitors"},
		pkg.TableImportedOS:          {"visitors"},
		pkg.TableImportedRegion:      {"visitors"},
		pkg.TableImportedUTMCampaign: {"visitors"},
		pkg.TableImportedUTMMedium:   {"visitors"},
		pkg.TableImportedUTMSource:   {"visitors"},
	}
)

// Tables returns the primary table and the join table (empty if not required) used to query the Request.
// Metrics that cannot be calculated from the primary table are queried from the join table.
func (r *Request) Tables() (string, string) {
	primary := r.resolvePrimaryTable()

	if !r.useImportedStatistics() {
		primary = r.preferPageViewsTable(primary)
	}

	return primary, r.resolveJoinTable(primary)
}

// Table returns the table the Filter applies to for given primary table.
// An empty string is returned if the Filter applies to the primary table or does not filter at all.
func (f *Filter) Table(primaryTable string) (string, error) {
	// leaf node, dimension must be set
	if len(f.Filter) == 0 {
		if f.Dimension == nil {
			return "", nil
		}

		tables := f.Dimension.Table()

		if slices.Contains(tables, primaryTable) {
			return primaryTable, nil
		}

		return tables[0], nil
	}

	// logical group, collect tables from all children
	childTables := make(map[string]bool)

	for _, child := range f.Filter {
		table, err := child.Table(primaryTable)

		if err != nil {
			return "", err
		}

		if table != "" {
			childTables[table] = true
		}
	}

	if len(childTables) == 0 {
		return "", nil
	}

	// multiple tables in one logical group is only safe for AND at the top level
	if len(childTables) > 1 {
		// check if children are compatible with a single shared table
		sharedTable := findSharedTable(f.Filter, primaryTable)

		if sharedTable != "" {
			return sharedTable, nil
		}

		if f.Operator == OperatorGroupOr || f.Operator == OperatorGroupNot {
			tables := make([]string, 0, len(childTables))

			for t := range childTables {
				tables = append(tables, t)
			}

			slices.Sort(tables)
			return "", fmt.Errorf("cannot mix dimensions from different tables (%s) within an OR/NOT filter group", strings.Join(tables, ", "))
		}

		return "", nil
	}

	// all leaves on the same table
	for t := range childTables {
		return t, nil
	}

	return "", nil
}

func (r *Request) useImportedStatistics() bool {
	return r.Options != nil && r.Options.IncludeImportedStatistics &&
		!r.Period.ImportedUntil.IsZero() && r.Period.From.Before(r.Period.ImportedUntil)
}

func (r *Request) resolvePrimaryTable() string {
	// dimensions drive the primary table
	if len(r.Dimensions) > 0 {
		return resolveBestTable(dimensionTables(r.Dimensions))
	}

	// no dimensions, use metrics instead
	if len(r.Metrics) > 0 {
		return resolveBestTable(metricTables(r.Metrics))
	}

	// fall back to sessions for simple queries
	return pkg.TableSessions
}

func (r *Request) preferPageViewsTable(primary string) string {
	if primary != pkg.TableSessions {
		return primary
	}

	for _, d := range r.Dimensions {
		if !slices.Contains(d.Table(), pkg.TablePageViews) {
			return primary
		}
	}

	pageViews := false

	for _, m := range r.Metrics {
		switch metric := m.(type) {
		case metrics.PageViews:
			if metric.Max {
				return primary
			}

			pageViews = true
		case metrics.RelativeViews, metrics.AvgTimeOnPage:
			pageViews = true
		}

		if !slices.Contains(m.Table(), pkg.TablePageViews) && m.JoinTable() != pkg.TableSessions {
			return primary
		}
	}

	if !pageViews {
		return primary
	}

	for _, f := range r.Filter {
		table, err := f.Table(primary)

		if err == nil && table == pkg.TablePageViews {
			return pkg.TablePageViews
		}
	}

	return primary
}

func (r *Request) resolveJoinTable(primary string) string {
	for _, m := range r.Metrics {
		joinTable := m.JoinTable()

		if joinTable != "" && joinTable != primary {
			return joinTable
		}
	}

	return ""
}

func resolveBestTable(tableSets [][]string) string {
	candidates := []string{pkg.TableSessions, pkg.TablePageViews, pkg.TableEvents}
	valid := make([]string, 0, len(candidates))

	for _, candidate := range candidates {
		if allCompatible(tableSets, candidate) {
			valid = append(valid, candidate)
		}
	}

	if len(valid) == 0 {
		// no single table works, use the highest priority preferred table
		preferred := make([]string, 0, len(tableSets))

		for _, tables := range tableSets {
			if len(tables) > 0 {
				preferred = append(preferred, tables[0])
			}
		}

		return highestPriorityTable(preferred)
	}

	if len(valid) == 1 {
		return valid[0]
	}

	// multiple tables satisfy all dimensions, prefer the one most dimensions
	// list as their first choice (preferred table)
	score := make(map[string]int, len(valid))

	for _, tables := range tableSets {
		if len(tables) > 0 && slices.Contains(valid, tables[0]) {
			score[tables[0]]++
		}
	}

	best := valid[0]

	for _, t := range valid[1:] {
		if score[t] > score[best] {
			best = t
		}
	}

	return best
}

func highestPriorityTable(tables []string) string {
	table := pkg.TableSessions
	priority := 0

	for _, t := range tables {
		if p := tablePriority[t]; p > priority {
			table = t
			priority = p
		}
	}

	return table
}

func dimensionTables(list []dimensions.Dimension) [][]string {
	tables := make([][]string, 0, len(list))

	for _, d := range list {
		tables = append(tables, d.Table())
	}

	return tables
}

func metricTables(list []metrics.Metric) [][]string {
	tables := make([][]string, 0, len(list))

	for _, m := range list {
		tables = append(tables, m.Table())
	}

	return tables
}

func findSharedTable(filter []Filter, primaryTable string) string {
	// collect all table sets from leaf dimensions in the group
	tableSets := collectLeafTableSets(filter)

	if len(tableSets) == 0 {
		return ""
	}

	// try primary table first
	if allCompatible(tableSets, primaryTable) {
		return primaryTable
	}

	// try other tables in priority order
	for _, candidate := range []string{pkg.TablePageViews, pkg.TableEvents, pkg.TableSessions} {
		if candidate != primaryTable && allCompatible(tableSets, candidate) {
			return candidate
		}
	}

	return ""
}

func collectLeafTableSets(filter []Filter) [][]string {
	result := make([][]string, 0)

	for _, f := range filter {
		if len(f.Filter) == 0 {
			if f.Dimension != nil {
				result = append(result, f.Dimension.Table())
			}
		} else {
			result = append(result, collectLeafTableSets(f.Filter)...)
		}
	}

	return result
}

func allCompatible(tableSets [][]string, candidate string) bool {
	for _, tables := range tableSets {
		if !slices.Contains(tables, candidate) {
			return false
		}
	}

	return true
}
