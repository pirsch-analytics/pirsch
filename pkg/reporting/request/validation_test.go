package request

import (
	"errors"
	"testing"

	"github.com/pirsch-analytics/pirsch/v7/pkg/reporting/dimensions"
	"github.com/pirsch-analytics/pirsch/v7/pkg/reporting/metrics"
	"github.com/stretchr/testify/assert"
)

func TestValidateOrderBy(t *testing.T) {
	// tag value
	errs := validateOrderBy([]OrderBy{
		{
			Dimension: dimensions.TagValue{
				Key: "author",
			},
		},
	}, []dimensions.Dimension{
		// key is missing
		dimensions.TagValue{},
	}, []metrics.Metric{})
	assert.Len(t, errs, 1)

	errs = validateOrderBy([]OrderBy{
		{
			Dimension: dimensions.TagValue{
				Key: "author",
			},
		},
	}, []dimensions.Dimension{
		dimensions.TagValue{
			Key: "author",
		},
	}, []metrics.Metric{})
	assert.Empty(t, errs)

	// event metadata path
	errs = validateOrderBy([]OrderBy{
		{
			Dimension: dimensions.EventMeta{
				Path: "author",
			},
		},
	}, []dimensions.Dimension{
		// path is missing
		dimensions.EventMeta{},
	}, []metrics.Metric{})
	assert.Len(t, errs, 1)

	errs = validateOrderBy([]OrderBy{
		{
			Dimension: dimensions.EventMeta{
				Path: "author",
			},
		},
	}, []dimensions.Dimension{
		dimensions.EventMeta{
			Path: "author",
		},
	}, []metrics.Metric{})
	assert.Empty(t, errs)
}

func TestValidateImportedStatistics(t *testing.T) {
	// generally unsupported
	err := validateImportedStatistics([]dimensions.Dimension{dimensions.Tags{}})
	assert.Equal(t, errors.New("dimension 'tags' does not support imported statistics"), err)

	// duplicate time dimension
	err = validateImportedStatistics([]dimensions.Dimension{
		dimensions.Week{},
		dimensions.Month{},
		dimensions.Referrer{},
	})
	assert.Equal(t, errors.New("imported statistics only support one aggregate and one time dimension"), err)

	// duplicate aggregate dimension
	err = validateImportedStatistics([]dimensions.Dimension{
		dimensions.Week{},
		dimensions.Referrer{},
		dimensions.Country{},
	})
	assert.Equal(t, errors.New("imported statistics only support one aggregate and one time dimension"), err)

	err = validateImportedStatistics([]dimensions.Dimension{
		dimensions.Week{},
		dimensions.Referrer{},
	})
	assert.NoError(t, err)
}

func TestValidateFilterOperator(t *testing.T) {
	assert.Empty(t, validateFilterValues(Filter{Operator: OperatorGreater, Dimension: dimensions.PageViews{}, Values: []any{5}}))
	assert.Empty(t, validateFilterValues(Filter{Operator: OperatorLessOrEqual, Dimension: dimensions.Duration{}, Values: []any{float64(60), "120"}}))
	assert.Empty(t, validateFilterValues(Filter{Dimension: dimensions.Bounced{}, Values: []any{true, false, 0, 1, "true"}}))
	assert.Len(t, validateFilterValues(Filter{Operator: OperatorGreater, Dimension: dimensions.Path{}, Values: []any{"/"}}), 1)
	assert.Len(t, validateFilterValues(Filter{Operator: OperatorContains, Dimension: dimensions.PageViews{}, Values: []any{1}}), 1)
	assert.Len(t, validateFilterValues(Filter{Operator: OperatorGreater, Dimension: dimensions.Bounced{}, Values: []any{0}}), 1)
	assert.Len(t, validateFilterValues(Filter{Dimension: dimensions.Bounced{}, Values: []any{2}}), 1)
	assert.Len(t, validateFilterValues(Filter{Dimension: dimensions.PageViews{}, Values: []any{-1}}), 1)
	assert.Len(t, validateFilterValues(Filter{Dimension: dimensions.Duration{}, Values: []any{1.5}}), 1)
	assert.Len(t, validateFilterValues(Filter{Dimension: dimensions.Duration{}, Values: []any{"abc"}}), 1)
}

func TestValidateFilterOnlyDimensions(t *testing.T) {
	assert.Len(t, validateDimensions([]dimensions.Dimension{dimensions.SessionEvents{}, dimensions.TimeOnPage{}}), 2)
	assert.Empty(t, validateFilterValues(Filter{Operator: OperatorGreater, Dimension: dimensions.SessionEvents{}, Values: []any{1}}))
	assert.Empty(t, validateFilterValues(Filter{Operator: OperatorLess, Dimension: dimensions.TimeOnPage{}, Values: []any{"30"}}))
	assert.Len(t, validateFilterValues(Filter{Operator: OperatorContains, Dimension: dimensions.SessionEvents{}, Values: []any{1}}), 1)
}

func TestValidateFilterEventMetaComparison(t *testing.T) {
	assert.Empty(t, validateFilterValues(Filter{Operator: OperatorGreater, Dimension: dimensions.EventMeta{Path: "price"}, Values: []any{9.99, -1, "12.5"}}))
	assert.Empty(t, validateFilterValues(Filter{Operator: OperatorLess, Dimension: dimensions.EventMetaValue{Path: "price"}, Values: []any{100}}))
	assert.Len(t, validateFilterValues(Filter{Operator: OperatorGreater, Dimension: dimensions.EventMeta{Path: "price"}, Values: []any{"abc"}}), 1)
	assert.Len(t, validateFilterValues(Filter{Operator: OperatorGreater, Dimension: dimensions.EventMetaKey{}, Values: []any{"price"}}), 1)
}
