package request

import (
	"errors"
	"fmt"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/pirsch-analytics/pirsch/v7/pkg"
	"github.com/pirsch-analytics/pirsch/v7/pkg/reporting/dimensions"
	"github.com/pirsch-analytics/pirsch/v7/pkg/reporting/metrics"
)

func validateSiteID(siteID uint64) error {
	if siteID == 0 {
		return errors.New("SiteID is required")
	}

	return nil
}

func validateDimensions(requestDimensions []dimensions.Dimension) []error {
	errs := make([]error, 0)

	for _, d := range requestDimensions {
		switch d.(type) {
		case nil:
			errs = append(errs, errors.New("dimension must not be nil"))
			continue
		case dimensions.SessionEvents, dimensions.TimeOnPage:
			errs = append(errs, fmt.Errorf("dimension '%s' can only be used as a filter", d.String()))
			continue
		case dimensions.Step:
			errs = append(errs, fmt.Errorf("dimension '%s' cannot be used in a request", d.String()))
			continue
		}

		if err := validateDimension(d); err != nil {
			errs = append(errs, err)
		} else if err := validateSelectDimension(d); err != nil {
			errs = append(errs, err)
		}
	}

	return errs
}

func validateDimension(d dimensions.Dimension) error {
	switch dim := d.(type) {
	case dimensions.EventMeta:
		return validateEventMetaFields(dim.Path, dim.ColumnName)
	case dimensions.EventMetaValue:
		return validateEventMetaFields(dim.Path, dim.ColumnName)
	}

	return nil
}

// validateSelectDimension validates fields that are only relevant if the dimension is selected.
func validateSelectDimension(d dimensions.Dimension) error {
	switch dim := d.(type) {
	case dimensions.EventMeta:
		if dim.Path == "" && (dim.Type != dimensions.EventMetaTypeNone || dim.Function != dimensions.EventMetaFunctionNone) {
			return fmt.Errorf("dimension '%s' requires a path to cast or aggregate the value", d.String())
		}

		if dim.Function != dimensions.EventMetaFunctionNone && dim.Type == dimensions.EventMetaTypeNone {
			return fmt.Errorf("dimension '%s' requires a numeric type to aggregate the value", d.String())
		}
	case dimensions.EventMetaValue:
		if dim.Path == "" && dim.Type != dimensions.EventMetaTypeNone {
			return fmt.Errorf("dimension '%s' requires a path to cast the value", d.String())
		}
	}

	return nil
}

func validateEventMetaFields(path, columnName string) error {
	if path != "" {
		if err := validateMetadataKey(path); err != nil {
			return err
		}
	}

	if columnName != "" && !columnNameValid.MatchString(columnName) {
		return fmt.Errorf("column name '%s' contains invalid characters: only a-z, A-Z, 0-9 and _ are allowed and it must not start with a digit", columnName)
	}

	return nil
}

func validateMetrics(requestMetrics []metrics.Metric) []error {
	errs := make([]error, 0)

	for _, m := range requestMetrics {
		if m == nil {
			errs = append(errs, errors.New("metric must not be nil"))
			continue
		}

		if required := requiredMetric(m); required != nil {
			if !slices.ContainsFunc(requestMetrics, func(other metrics.Metric) bool {
				return other != nil && reflect.TypeOf(other) == reflect.TypeOf(required)
			}) {
				errs = append(errs, fmt.Errorf("metric '%s' requires the metric '%s'", m.String(), required.String()))
			}
		}
	}

	return errs
}

// requiredMetric returns the metric the given metric is calculated from (by referencing its column) or nil.
func requiredMetric(m metrics.Metric) metrics.Metric {
	switch m.(type) {
	case metrics.CR, metrics.RelativeVisitors:
		return metrics.Visitors{}
	case metrics.BounceRate:
		return metrics.Bounces{}
	case metrics.EntryRate:
		return metrics.Entries{}
	case metrics.ExitRate:
		return metrics.Exits{}
	case metrics.RelativeViews:
		return metrics.PageViews{}
	}

	return nil
}

func validateFilterValues(filter Filter) []error {
	errs := make([]error, 0)

	if filter.Dimension != nil {
		if err := validateDimension(filter.Dimension); err != nil {
			errs = append(errs, err)
		}
	}

	switch filter.Dimension.(type) {
	case dimensions.EventMetaKey:
		for _, values := range filter.Values {
			v, ok := values.(string)

			if !ok {
				errs = append(errs, fmt.Errorf("metadata key value must be a string"))
				break
			}

			if err := validateMetadataKey(v); err != nil {
				errs = append(errs, err)
			}
		}
	}

	if len(filter.Filter) == 0 {
		if filter.Dimension == nil {
			if len(filter.Values) > 0 {
				errs = append(errs, errors.New("filter values require a dimension"))
			}
		} else if err := validateFilterDimension(filter.Dimension); err != nil {
			errs = append(errs, err)
		} else {
			errs = append(errs, validateFilterOperator(filter)...)
			errs = append(errs, validateFilterValueTypes(filter)...)
		}
	} else if err := validateFilterGroupTables(filter); err != nil {
		errs = append(errs, err)
	}

	for _, f := range filter.Filter {
		errs = append(errs, validateFilterValues(f)...)
	}

	return errs
}

func validateFilterDimension(d dimensions.Dimension) error {
	switch d.(type) {
	case dimensions.Day, dimensions.Week, dimensions.Weekday, dimensions.Month, dimensions.Year,
		dimensions.Hour, dimensions.Minute, dimensions.Tags, dimensions.Step:
		return fmt.Errorf("dimension '%s' cannot be used as a filter", d.String())
	}

	return nil
}

func validateFilterValueTypes(filter Filter) []error {
	switch filter.Dimension.(type) {
	case dimensions.EventMeta, dimensions.EventMetaValue, dimensions.EventMetaKey:
		// values are converted or validated separately
		return nil
	}

	if filter.Dimension.Numeric() {
		return nil
	}

	errs := make([]error, 0)

	switch filter.Dimension.ScanType().(type) {
	case *string:
		_, isCountry := filter.Dimension.(dimensions.Country)

		for _, v := range filter.Values {
			s, ok := v.(string)

			if !ok {
				errs = append(errs, fmt.Errorf("filter value '%v' for dimension '%s' must be a string", v, filter.Dimension.String()))
				continue
			}

			// country codes are stored as fixed strings, so that a list of values must not contain longer strings
			if isCountry && len(s) > 2 && len(filter.Values) > 1 && (filter.Operator.isEquality() || filter.Operator == OperatorIsNot) {
				errs = append(errs, fmt.Errorf("filter value '%s' for dimension '%s' must be a two-letter country code", s, filter.Dimension.String()))
			}
		}

		// matching multiple regular expressions is not supported for fixed strings
		if isCountry && len(filter.Values) > 1 && (filter.Operator == OperatorMatches || filter.Operator == OperatorMatchesNot) {
			errs = append(errs, fmt.Errorf("operator %d is only supported for a single value for dimension '%s'", filter.Operator, filter.Dimension.String()))
		}
	case *time.Time:
		if !filter.Operator.isEquality() && filter.Operator != OperatorIsNot {
			errs = append(errs, fmt.Errorf("operator %d is not supported for dimension '%s'", filter.Operator, filter.Dimension.String()))
		}

		for _, v := range filter.Values {
			if !isTimeFilterValue(v) {
				errs = append(errs, fmt.Errorf("filter value '%v' for dimension '%s' must be a date and time", v, filter.Dimension.String()))
			}
		}
	}

	if filter.Operator == OperatorMatches || filter.Operator == OperatorMatchesNot {
		for _, v := range filter.Values {
			if s, ok := v.(string); ok {
				if _, err := regexp.Compile(s); err != nil {
					errs = append(errs, fmt.Errorf("filter value '%s' for dimension '%s' is not a valid regular expression", s, filter.Dimension.String()))
				}
			}
		}
	}

	return errs
}

func isTimeFilterValue(v any) bool {
	switch t := v.(type) {
	case time.Time:
		return true
	case string:
		for _, layout := range []string{time.DateTime, time.DateOnly} {
			if _, err := time.Parse(layout, t); err == nil {
				return true
			}
		}
	}

	return false
}

// validateFilterGroupTables checks that all dimensions within a filter group can be filtered for using the same table.
func validateFilterGroupTables(filter Filter) error {
	tableSets := collectLeafTableSets(filter.Filter)

	if len(tableSets) == 0 {
		return nil
	}

	for _, table := range []string{pkg.TableSessions, pkg.TablePageViews, pkg.TableEvents} {
		if allCompatible(tableSets, table) {
			return nil
		}
	}

	names := make([]string, 0)
	collectLeafDimensionNames(filter.Filter, &names)
	return fmt.Errorf("the dimensions (%s) cannot be combined within a filter group", strings.Join(names, ", "))
}

func collectLeafDimensionNames(filter []Filter, names *[]string) {
	for _, f := range filter {
		if len(f.Filter) > 0 {
			collectLeafDimensionNames(f.Filter, names)
		} else if f.Dimension != nil && !slices.Contains(*names, f.Dimension.String()) {
			*names = append(*names, f.Dimension.String())
		}
	}
}

func validateFilterOperator(filter Filter) []error {
	errs := make([]error, 0)

	if filter.Dimension.Numeric() {
		switch filter.Operator {
		case OperatorContains, OperatorContainsNot, OperatorMatches, OperatorMatchesNot:
			errs = append(errs, fmt.Errorf("operator %d is not supported for numeric dimension '%s'", filter.Operator, filter.Dimension.String()))
		default:
			// do nothing
		}

		if _, ok := filter.Dimension.(dimensions.Bounced); ok && filter.Operator.IsComparison() {
			errs = append(errs, fmt.Errorf("comparison operators are not supported for dimension '%s'", filter.Dimension.String()))
		}

		if _, err := filter.NumericValues(); err != nil {
			errs = append(errs, err)
		}
	} else if filter.Operator.IsComparison() {
		switch filter.Dimension.(type) {
		case dimensions.EventMeta, dimensions.EventMetaValue:
			// metadata is compared numerically
			if _, err := filter.FloatValues(); err != nil {
				errs = append(errs, err)
			}

			return errs
		}

		errs = append(errs, fmt.Errorf("comparison operators are only supported for numeric dimensions and event metadata, not '%s'", filter.Dimension.String()))
	}

	return errs
}

func validateMetadataKey(path string) error {
	if path == "" {
		return errors.New("metadata key path must not be empty")
	}

	parts := strings.SplitSeq(path, ".")

	for part := range parts {
		if part == "" {
			return fmt.Errorf("metadata key path '%s' must not contain empty segments", path)
		}

		if !metaKeyValidKeySegment.MatchString(part) {
			return fmt.Errorf("metadata key path '%s' segment '%s' contains invalid characters: only letters, digits, spaces, _ and - are allowed", path, part)
		}
	}

	return nil
}

func validateOrderBy(order []OrderBy, requestDimensions []dimensions.Dimension, requestMetrics []metrics.Metric) []error {
	errs := make([]error, 0)

	for _, o := range order {
		if o.Direction != "" && o.Direction != DirectionASC && o.Direction != DirectionDESC {
			errs = append(errs, fmt.Errorf("order by direction '%s' is invalid", o.Direction))
		}

		if o.Dimension != nil {
			if err := validateDimension(o.Dimension); err != nil {
				errs = append(errs, err)
			} else if err := validateOrderByDimension(o.Dimension, requestDimensions); err != nil {
				errs = append(errs, err)
			}
		} else if o.Metric != nil {
			if err := validateOrderByMetric(o.Metric, requestMetrics); err != nil {
				errs = append(errs, err)
			}
		} else {
			errs = append(errs, errors.New("order by must have either a dimension or a metric set"))
		}
	}

	return errs
}

func validateOrderByDimension(order dimensions.Dimension, requestDimensions []dimensions.Dimension) error {
	switch o := order.(type) {
	case dimensions.TagValue:
		if o.Key == "" {
			return validateOrderByDimensionColumn(order, requestDimensions)
		}

		// key must match a TagValue dimension
		for _, d := range requestDimensions {
			if tv, ok := d.(dimensions.TagValue); ok && tv.Key == o.Key {
				return nil
			}
		}

		return fmt.Errorf("order by tag value key '%s' not found in dimensions", o.Key)
	case dimensions.EventMeta:
		if o.Path == "" {
			return validateOrderByDimensionColumn(order, requestDimensions)
		}

		// path must match an EventMeta dimension
		for _, d := range requestDimensions {
			if meta, ok := d.(dimensions.EventMeta); ok && meta.Path == o.Path {
				return nil
			}
		}

		return fmt.Errorf("order by event meta path '%s' not found in dimensions", o.Path)
	default:
		return validateOrderByDimensionColumn(order, requestDimensions)
	}
}

func validateOrderByDimensionColumn(order dimensions.Dimension, requestDimensions []dimensions.Dimension) error {
	// for non-parameterized dimensions, check by column name
	column := order.Column("")

	for _, d := range requestDimensions {
		if d.Column("") == column {
			return nil
		}
	}

	return fmt.Errorf("order by dimension '%s' not found in dimensions", column)
}

func validateOrderByMetric(order metrics.Metric, requestMetrics []metrics.Metric) error {
	column := order.Column()

	for _, m := range requestMetrics {
		if m.Column() == column {
			return nil
		}
	}

	return fmt.Errorf("order by metric '%s' not found in metrics", column)
}

func validateImportedStatistics(requestDimensions []dimensions.Dimension) error {
	countGroupByDimensions, countDateDimensions := 0, 0

	for _, d := range requestDimensions {
		if len(d.TableImported()) == 0 {
			return fmt.Errorf("dimension '%s' does not support imported statistics", d.Column(""))
		}

		switch d.(type) {
		case dimensions.Day, dimensions.Week, dimensions.Weekday, dimensions.Month, dimensions.Year:
			countDateDimensions++
		default:
			countGroupByDimensions++
		}
	}

	if countGroupByDimensions > 1 || countDateDimensions > 1 {
		return errors.New("imported statistics only support one aggregate and one time dimension")
	}

	return nil
}

func validateImportedStatisticsMetrics(requestDimensions []dimensions.Dimension, requestMetrics []metrics.Metric) error {
	table, err := importedStatisticsTable(requestDimensions)

	if err != nil {
		return err
	}

	for _, m := range requestMetrics {
		switch m.(type) {
		case metrics.CR:
			// conversions are not part of imported statistics
			return fmt.Errorf("metric '%s' does not support imported statistics", m.String())
		case metrics.BounceRate:
			// the bounce rate is calculated from the number of sessions in imported statistics
			if !slices.ContainsFunc(requestMetrics, func(other metrics.Metric) bool {
				_, ok := other.(metrics.Sessions)
				return ok
			}) {
				return fmt.Errorf("metric '%s' requires the metric '%s' for imported statistics", m.String(), metrics.Sessions{}.String())
			}
		}

		switch m.Zero().(type) {
		case uint64, float64:
		default:
			// the results are summed up with the imported statistics
			return fmt.Errorf("metric '%s' does not support imported statistics", m.String())
		}

		expression := m.ExpressionImported()

		for _, column := range importedMetricColumns {
			if referencesColumn(expression, column) && !slices.Contains(importedTableMetricColumns[table], column) {
				return fmt.Errorf("metric '%s' is not available in imported statistics for the requested dimensions", m.String())
			}
		}
	}

	return nil
}

func validateImportedStatisticsFilter(requestDimensions []dimensions.Dimension, filter []Filter) error {
	table, err := importedStatisticsTable(requestDimensions)

	if err != nil {
		return err
	}

	return validateImportedStatisticsFilterTable(table, filter)
}

// importedStatisticsTable returns the imported statistics table used for given dimensions.
func importedStatisticsTable(requestDimensions []dimensions.Dimension) (string, error) {
	candidates := slices.Clone(pkg.ImportedTables)

	for _, d := range requestDimensions {
		candidates = slices.DeleteFunc(candidates, func(t string) bool {
			return !slices.Contains(d.TableImported(), t)
		})
	}

	if len(candidates) == 0 {
		return "", errors.New("no overlapping imported statistics table found")
	}

	return candidates[0], nil
}

func validateImportedStatisticsFilterTable(table string, filter []Filter) error {
	for _, f := range filter {
		if len(f.Filter) > 0 {
			if err := validateImportedStatisticsFilterTable(table, f.Filter); err != nil {
				return err
			}
		} else if f.Dimension != nil && !slices.Contains(f.Dimension.TableImported(), table) {
			return fmt.Errorf("filter dimension '%s' cannot be used with imported statistics for the requested dimensions", f.Dimension.String())
		}
	}

	return nil
}
