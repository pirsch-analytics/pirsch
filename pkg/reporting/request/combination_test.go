package request

import (
	"testing"
	"time"

	"github.com/pirsch-analytics/pirsch/v7/pkg"
	"github.com/pirsch-analytics/pirsch/v7/pkg/reporting/dimensions"
	"github.com/pirsch-analytics/pirsch/v7/pkg/reporting/metrics"
	"github.com/stretchr/testify/assert"
)

func TestRequestTables(t *testing.T) {
	for _, tc := range []struct {
		request Request
		primary string
		join    string
	}{
		{Request{Metrics: []metrics.Metric{metrics.Visitors{}}}, pkg.TableSessions, ""},
		{Request{Dimensions: []dimensions.Dimension{dimensions.Path{}}, Metrics: []metrics.Metric{metrics.Visitors{}, metrics.Bounces{}}}, pkg.TablePageViews, pkg.TableSessions},
		{Request{Dimensions: []dimensions.Dimension{dimensions.Event{}}, Metrics: []metrics.Metric{metrics.Events{}}}, pkg.TableEvents, ""},
		{Request{Metrics: []metrics.Metric{metrics.Events{}, metrics.Bounces{}}}, pkg.TableEvents, pkg.TableSessions},
		{Request{
			Metrics: []metrics.Metric{metrics.PageViews{}},
			Filter:  []Filter{{Dimension: dimensions.Path{}, Values: []any{"/"}}},
		}, pkg.TablePageViews, ""},
	} {
		primary, join := tc.request.Tables()
		assert.Equal(t, tc.primary, primary)
		assert.Equal(t, tc.join, join)
	}
}

func TestRequestValidateCombination(t *testing.T) {
	valid := []Request{
		{Dimensions: []dimensions.Dimension{dimensions.Path{}}, Metrics: []metrics.Metric{metrics.Visitors{}, metrics.Bounces{}, metrics.BounceRate{}}},
		{Dimensions: []dimensions.Dimension{dimensions.Event{}}, Metrics: []metrics.Metric{metrics.Visitors{}, metrics.Events{}, metrics.CR{}}},
		{Dimensions: []dimensions.Dimension{dimensions.Path{}, dimensions.Duration{}}, Metrics: []metrics.Metric{metrics.Visitors{}}},
		{Dimensions: []dimensions.Dimension{dimensions.Browser{}}, Metrics: []metrics.Metric{metrics.Browser{}}},
		{Dimensions: []dimensions.Dimension{dimensions.Region{Any: true}}, Metrics: []metrics.Metric{metrics.Region{Any: true}}},
		{Dimensions: []dimensions.Dimension{dimensions.VisitorID{}, dimensions.SessionID{}}, Metrics: []metrics.Metric{metrics.PageViews{Max: true}, metrics.Duration{Max: true}}},
		{Dimensions: []dimensions.Dimension{dimensions.Event{}, dimensions.EventMetaKey{}, dimensions.EventMeta{Path: "price", Type: dimensions.EventMetaTypeFloat, Function: dimensions.EventMetaFunctionAvg}}},
		{Dimensions: []dimensions.Dimension{dimensions.Day{}}, Metrics: []metrics.Metric{metrics.PageViews{}, metrics.RelativeViews{}}},
		{Metrics: []metrics.Metric{metrics.Visitors{}}, Filter: []Filter{{
			Operator: OperatorGroupOr,
			Filter: []Filter{
				{Dimension: dimensions.Path{}, Values: []any{"/"}},
				{Dimension: dimensions.Country{}, Values: []any{"de"}},
			},
		}}},
	}

	for _, r := range valid {
		r.SiteID = 1
		r.Period = testPeriod
		assert.Empty(t, r.Validate(), r.String())
	}

	invalid := []struct {
		request Request
		err     string
	}{
		{Request{}, "at least one dimension or metric is required"},
		{Request{Dimensions: []dimensions.Dimension{nil}}, "dimension must not be nil"},
		{Request{Metrics: []metrics.Metric{nil, metrics.Visitors{}}, OrderBy: []OrderBy{{Metric: metrics.Visitors{}}}}, "metric must not be nil"},
		{Request{Dimensions: []dimensions.Dimension{dimensions.Step{Number: 1}}}, "dimension 'step' cannot be used in a request"},
		{Request{Dimensions: []dimensions.Dimension{dimensions.EntryPath{}, dimensions.Path{}}}, "dimensions 'entry_path' and 'path' cannot be combined"},
		{Request{Dimensions: []dimensions.Dimension{dimensions.Event{}}, Metrics: []metrics.Metric{metrics.Bounces{}}}, "metric 'bounces' cannot be combined with dimension 'event'"},
		{Request{Dimensions: []dimensions.Dimension{dimensions.Title{}}, Metrics: []metrics.Metric{metrics.Bounces{}, metrics.Events{}}}, "metric 'events' cannot be combined with metric 'bounces'"},
		{Request{Metrics: []metrics.Metric{metrics.CR{}}}, "metric 'cr' requires the metric 'visitors'"},
		{Request{Metrics: []metrics.Metric{metrics.BounceRate{}}}, "metric 'bounce_rate' requires the metric 'bounces'"},
		{Request{Dimensions: []dimensions.Dimension{dimensions.Day{}}, Metrics: []metrics.Metric{metrics.Browser{}}}, "metric 'browser' is not aggregated"},
		{Request{Dimensions: []dimensions.Dimension{dimensions.UTMTerm{}}, Metrics: []metrics.Metric{metrics.UTMTerm{Any: true}}}, "both use the column 'utm_term'"},
		{Request{Dimensions: []dimensions.Dimension{dimensions.TagValue{Key: "a"}, dimensions.TagValue{Key: "b"}}}, "both use the column 'tag_value'"},
		{Request{Metrics: []metrics.Metric{metrics.Bounced{Min: true}, metrics.Bounces{}}}, "metric 'bounced' and metric 'bounces' cannot be combined"},
		{Request{Dimensions: []dimensions.Dimension{dimensions.Referrer{}}, Metrics: []metrics.Metric{metrics.ReferrerName{Any: true}}}, "metric 'referrer_name' and dimension 'referrer' cannot be combined"},
		{Request{Dimensions: []dimensions.Dimension{dimensions.EventMetaValue{Type: dimensions.EventMetaTypeFloat}}}, "requires a path"},
		{Request{Dimensions: []dimensions.Dimension{dimensions.EventMeta{Path: "price", Function: dimensions.EventMetaFunctionSum}}}, "requires a numeric type"},
		{Request{Metrics: []metrics.Metric{metrics.Visitors{}}, OrderBy: []OrderBy{{Metric: metrics.Visitors{}, Direction: "sideways"}}}, "order by direction 'sideways' is invalid"},
		{Request{Metrics: []metrics.Metric{metrics.Visitors{}}, OrderBy: []OrderBy{{Dimension: dimensions.TagValue{}}}}, "order by dimension 'tags' not found in dimensions"},
	}

	for _, tc := range invalid {
		tc.request.SiteID = 1
		tc.request.Period = testPeriod
		errs := tc.request.Validate()

		if assert.NotEmpty(t, errs, tc.err) {
			assert.Contains(t, errs[0].Error(), tc.err)
		}
	}
}

func TestRequestValidateFilterCombination(t *testing.T) {
	for _, tc := range []struct {
		filter Filter
		err    string
	}{
		{Filter{Values: []any{"/"}}, "filter values require a dimension"},
		{Filter{Dimension: dimensions.Day{}, Values: []any{"2026-01-01"}}, "dimension 'day' cannot be used as a filter"},
		{Filter{Dimension: dimensions.Tags{}, Values: []any{"author"}}, "dimension 'tags' cannot be used as a filter"},
		{Filter{Dimension: dimensions.Path{}, Values: []any{5}}, "must be a string"},
		{Filter{Dimension: dimensions.Path{}, Operator: OperatorMatches, Values: []any{"(a|b"}}, "not a valid regular expression"},
		{Filter{Dimension: dimensions.VisitorID{}, Values: []any{"abc"}}, "is not a positive integer"},
		{Filter{Dimension: dimensions.Platform{}, Operator: OperatorContains, Values: []any{1}}, "is not supported for numeric dimension"},
		{Filter{Dimension: dimensions.Time{}, Values: []any{"abc"}}, "must be a date and time"},
		{Filter{Dimension: dimensions.Start{}, Operator: OperatorContains, Values: []any{"2026-01-01"}}, "is not supported for dimension 'start'"},
		{Filter{Dimension: dimensions.Country{}, Values: []any{"de", "Germany"}}, "must be a two-letter country code"},
		{Filter{Dimension: dimensions.Country{}, Operator: OperatorMatches, Values: []any{"d", "e"}}, "is only supported for a single value"},
		{Filter{Operator: OperatorGroupAnd, Filter: []Filter{
			{Dimension: dimensions.EntryPath{}, Values: []any{"/"}},
			{Dimension: dimensions.Event{}, Values: []any{"Click"}},
		}}, "cannot be combined within a filter group"},
	} {
		r := Request{
			SiteID:  1,
			Period:  testPeriod,
			Metrics: testMetrics,
			Filter:  []Filter{tc.filter},
		}
		errs := r.Validate()

		if assert.NotEmpty(t, errs, tc.err) {
			assert.Contains(t, errs[0].Error(), tc.err)
		}
	}

	for _, filter := range []Filter{
		{Dimension: dimensions.Country{}, Values: []any{"Germany"}},
		{Dimension: dimensions.Country{}, Operator: OperatorMatches, Values: []any{"d"}},
		{Dimension: dimensions.Time{}, Values: []any{"2026-01-01 08:00:00", time.Now()}},
		{Dimension: dimensions.SessionID{}, Operator: OperatorGreater, Values: []any{2}},
		{Dimension: dimensions.Path{}, Operator: OperatorMatches, Values: []any{"^/blog/.*"}},
	} {
		r := Request{
			SiteID:  1,
			Period:  testPeriod,
			Metrics: testMetrics,
			Filter:  []Filter{filter},
		}
		assert.Empty(t, r.Validate(), filter.String())
	}
}

func TestRequestValidateImportedStatistics(t *testing.T) {
	period := testPeriod
	period.ImportedUntil = testPeriod.From.AddDate(0, 0, 7)

	for _, tc := range []struct {
		request Request
		err     string
	}{
		{Request{Dimensions: []dimensions.Dimension{dimensions.Referrer{}}, Metrics: []metrics.Metric{metrics.Visitors{}}, Filter: []Filter{{Dimension: dimensions.Country{}, Values: []any{"de"}}}}, "filter dimension 'country' cannot be used with imported statistics"},
		{Request{Dimensions: []dimensions.Dimension{dimensions.Language{}}, Metrics: []metrics.Metric{metrics.Sessions{}}}, "metric 'sessions' is not available in imported statistics"},
		{Request{Metrics: []metrics.Metric{metrics.Visitors{}, metrics.Browser{Any: true}}}, "metric 'browser' does not support imported statistics"},
		{Request{Metrics: []metrics.Metric{metrics.Visitors{}, metrics.CR{}}}, "metric 'cr' does not support imported statistics"},
		{Request{Metrics: []metrics.Metric{metrics.Bounces{}, metrics.BounceRate{}}}, "requires the metric 'sessions' for imported statistics"},
	} {
		tc.request.SiteID = 1
		tc.request.Period = period
		tc.request.Options = &Options{IncludeImportedStatistics: true}
		errs := tc.request.Validate()

		if assert.NotEmpty(t, errs, tc.err) {
			assert.Contains(t, errs[0].Error(), tc.err)
		}
	}

	r := Request{
		SiteID:     1,
		Period:     period,
		Dimensions: []dimensions.Dimension{dimensions.Referrer{}},
		Metrics:    []metrics.Metric{metrics.Visitors{}, metrics.Sessions{}, metrics.Bounces{}, metrics.BounceRate{}},
		Filter:     []Filter{{Dimension: dimensions.Referrer{}, Values: []any{"https://google.com"}}},
		Options:    &Options{IncludeImportedStatistics: true},
	}
	assert.Empty(t, r.Validate())
}

func TestFunnelRequestValidateSteps(t *testing.T) {
	r := FunnelRequest{
		SiteID: 1,
		Period: testPeriod,
		Filter: [][]Filter{
			{{Dimension: dimensions.Path{}, Values: []any{"/"}}},
			{{Dimension: dimensions.Day{}, Values: []any{"2026-01-01"}}},
			{{Operator: OperatorGroupOr, Filter: []Filter{
				{Dimension: dimensions.Event{}, Values: []any{"Click"}},
				{Dimension: dimensions.EntryPath{}, Values: []any{"/"}},
			}}},
		},
	}
	errs := r.Validate()

	if assert.Len(t, errs, 2) {
		assert.Equal(t, "funnel step 2: dimension 'day' cannot be used as a filter", errs[0].Error())
		assert.Contains(t, errs[1].Error(), "funnel step 3: the dimensions (event, entry_path) cannot be combined within a filter group")
	}

	next := FunnelNextRequest{FunnelRequest: r}
	next.Filter = next.Filter[1:2]
	assert.Len(t, next.Validate(), 1)
}

func TestReferencesColumn(t *testing.T) {
	assert.True(t, referencesColumn("sum(is_bounce * sign)", "is_bounce"))
	assert.True(t, referencesColumn(`toTimezone("start", 'UTC')`, "start"))
	assert.False(t, referencesColumn(`toDate("session_v7"."start", 'UTC')`, "start"))
	assert.False(t, referencesColumn("max_start", "start"))
	assert.False(t, referencesColumn("meta_data.value", "meta_data"))
	assert.False(t, referencesColumn("", "start"))
}
