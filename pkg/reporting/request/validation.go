package request

import (
	"errors"
	"fmt"
	"strings"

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
		case dimensions.SessionEvents, dimensions.TimeOnPage:
			errs = append(errs, fmt.Errorf("dimension '%s' can only be used as a filter", d.String()))
			continue
		}

		if err := validateDimension(d); err != nil {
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

	if filter.Dimension != nil {
		errs = append(errs, validateFilterOperator(filter)...)
	}

	for _, f := range filter.Filter {
		errs = append(errs, validateFilterValues(f)...)
	}

	return errs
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
			return nil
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
			return nil
		}

		// path must match an EventMeta dimension
		for _, d := range requestDimensions {
			if meta, ok := d.(dimensions.EventMeta); ok && meta.Path == o.Path {
				return nil
			}
		}

		return fmt.Errorf("order by event meta path '%s' not found in dimensions", o.Path)
	default:
		// for non-parameterized dimensions, check by column name
		column := order.Column("")

		for _, d := range requestDimensions {
			if d.Column("") == column {
				return nil
			}
		}

		return fmt.Errorf("order by dimension '%s' not found in dimensions", column)
	}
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
