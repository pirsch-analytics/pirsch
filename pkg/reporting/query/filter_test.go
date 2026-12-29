package query

import (
	"testing"
	"time"

	"github.com/pirsch-analytics/pirsch/v7/pkg"
	"github.com/pirsch-analytics/pirsch/v7/pkg/reporting/dimensions"
	"github.com/pirsch-analytics/pirsch/v7/pkg/reporting/metrics"
	"github.com/pirsch-analytics/pirsch/v7/pkg/reporting/report"
	"github.com/pirsch-analytics/pirsch/v7/pkg/reporting/request"
	"github.com/stretchr/testify/assert"
)

func TestQueryBuildQueryFilterGroups(t *testing.T) {
	q := NewQuery(client)

	// nested groups keep their precedence
	where, args := q.buildQueryFilter(request.Request{}, pkg.TableSessions, request.Filter{
		Operator: request.OperatorGroupAnd,
		Filter: []request.Filter{
			{Dimension: dimensions.Country{}, Values: []any{"de"}},
			{
				Operator: request.OperatorGroupOr,
				Filter: []request.Filter{
					{Dimension: dimensions.City{}, Values: []any{"Berlin"}},
					{Dimension: dimensions.City{}, Values: []any{"Hamburg"}},
				},
			},
		},
	})
	assert.Equal(t, `("session_v7"."country_code" = ?) AND (("session_v7"."city" = ?) OR ("session_v7"."city" = ?))`, where)
	assert.Equal(t, []any{"de", "Berlin", "Hamburg"}, args)

	// NOT negates the whole group
	where, args = q.buildQueryFilter(request.Request{}, pkg.TableSessions, request.Filter{
		Operator: request.OperatorGroupNot,
		Filter: []request.Filter{
			{Dimension: dimensions.Country{}, Values: []any{"de"}},
			{Dimension: dimensions.City{}, Values: []any{"Berlin"}},
		},
	})
	assert.Equal(t, `NOT (("session_v7"."country_code" = ?) AND ("session_v7"."city" = ?))`, where)
	assert.Equal(t, []any{"de", "Berlin"}, args)

	// empty filters are skipped
	where, args = q.buildQueryFilter(request.Request{}, pkg.TableSessions, request.Filter{
		Operator: request.OperatorGroupOr,
		Filter: []request.Filter{
			{Dimension: dimensions.Country{}},
			{Dimension: dimensions.City{}, Values: []any{"Berlin"}},
		},
	})
	assert.Equal(t, `("session_v7"."city" = ?)`, where)
	assert.Equal(t, []any{"Berlin"}, args)

	where, args = q.buildQueryFilter(request.Request{}, pkg.TableSessions, request.Filter{
		Operator: request.OperatorGroupOr,
		Filter: []request.Filter{
			{Dimension: dimensions.Country{}},
		},
	})
	assert.Empty(t, where)
	assert.Empty(t, args)
}

func TestQueryBuildQueryWhereEmptyFilter(t *testing.T) {
	q := NewQuery(client)
	req := request.Request{
		SiteID:  1,
		Period:  request.Period{From: time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)},
		Metrics: []metrics.Metric{metrics.Visitors{}},
		Filter: []request.Filter{
			{Dimension: dimensions.Country{}},
			{
				Operator: request.OperatorGroupOr,
				Filter:   []request.Filter{{Dimension: dimensions.City{}}},
			},
		},
	}
	assert.Nil(t, q.prepare(&req))
	where, args := q.buildQueryWhere(req)
	assert.Equal(t, `WHERE "session_v7"."site_id" = ? AND toDate("session_v7"."time", 'UTC') >= toDate(?, 'UTC') `, where)
	assert.Equal(t, []any{uint64(1), "2026-01-01"}, args)
}

func TestQueryFilterContainsEscaping(t *testing.T) {
	q := NewQuery(client)
	assert.Equal(t, []any{`100\%`, `a\_b`, `back\\slash`}, q.buildQueryFilterILikeValues([]any{"100%", "a_b", `back\slash`}))

	loadTestData(t, []string{
		"simple",
	})
	from := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)

	for _, testCase := range []struct {
		value    string
		expected int
	}{
		{"pricing", 1},
		{"pr_cing", 0}, // _ must not act as a wildcard
		{"%", 0},       // % must not act as a wildcard
	} {
		r := NewQuery(client).Run(request.Request{
			SiteID: 1,
			Period: request.Period{
				From: from,
				To:   from.AddDate(0, 0, 30),
			},
			Dimensions: []dimensions.Dimension{
				dimensions.Path{},
			},
			Filter: []request.Filter{
				{
					Operator:  request.OperatorContains,
					Dimension: dimensions.Path{},
					Values:    []any{testCase.value},
				},
			},
		})
		assert.Empty(t, r.Meta.Errors)
		assert.Len(t, r.Results, testCase.expected, testCase.value)
	}
}

func TestQueryBuildQueryWhereSiteAndPeriod(t *testing.T) {
	q := NewQuery(client)
	tz, err := time.LoadLocation("Europe/Berlin")
	assert.NoError(t, err)
	day := time.Date(2026, time.January, 16, 0, 0, 0, 0, time.UTC)

	for _, testCase := range []struct {
		period   request.Period
		imported bool
		query    string
		args     []any
	}{
		{
			period: request.Period{From: day, To: day, Timezone: tz},
			query:  `WHERE "session_v7"."site_id" = ? AND toDate("session_v7"."time", 'Europe/Berlin') = toDate(?, 'Europe/Berlin') `,
			args:   []any{uint64(1), "2026-01-16"},
		},
		{
			period: request.Period{From: day, To: day.AddDate(0, 0, 1), Timezone: tz},
			query:  `WHERE "session_v7"."site_id" = ? AND toDate("session_v7"."time", 'Europe/Berlin') BETWEEN toDate(?, 'Europe/Berlin') AND toDate(?, 'Europe/Berlin') `,
			args:   []any{uint64(1), "2026-01-16", "2026-01-17"},
		},
		{
			period: request.Period{From: day, To: day.Add(time.Hour), Timezone: tz, IncludeTime: true},
			query:  `WHERE "session_v7"."site_id" = ? AND toDateTime("session_v7"."start", 'Europe/Berlin') BETWEEN toDateTime(?, 'Europe/Berlin') AND toDateTime(?, 'Europe/Berlin') `,
			args:   []any{uint64(1), "2026-01-16 00:00:00", "2026-01-16 01:00:00"},
		},
		{
			// open-ended
			period: request.Period{From: day, Timezone: tz},
			query:  `WHERE "session_v7"."site_id" = ? AND toDate("session_v7"."time", 'Europe/Berlin') >= toDate(?, 'Europe/Berlin') `,
			args:   []any{uint64(1), "2026-01-16"},
		},
		{
			period: request.Period{To: day, Timezone: tz},
			query:  `WHERE "session_v7"."site_id" = ? AND toDate("session_v7"."time", 'Europe/Berlin') <= toDate(?, 'Europe/Berlin') `,
			args:   []any{uint64(1), "2026-01-16"},
		},
		{
			// imported statistics are stored by date without timezone
			period:   request.Period{From: day, To: day.AddDate(0, 0, 1), Timezone: tz},
			imported: true,
			query:    `WHERE "imported_visitors"."site_id" = ? AND "imported_visitors"."date" BETWEEN toDate(?) AND toDate(?) `,
			args:     []any{uint64(1), "2026-01-16", "2026-01-17"},
		},
	} {
		table := pkg.TableSessions

		if testCase.imported {
			table = pkg.TableImportedVisitors
		}

		query, args := q.buildQueryWhereSiteAndPeriod(1, testCase.period, table, testCase.imported)
		assert.Equal(t, testCase.query, query)
		assert.Equal(t, testCase.args, args)
	}
}

func TestQueryBuildQueryWithFill(t *testing.T) {
	q := NewQuery(client)
	day := time.Date(2026, time.January, 16, 0, 0, 0, 0, time.UTC)
	req := request.Request{
		Period: request.Period{
			From:     day,
			To:       day.AddDate(0, 0, 1),
			Timezone: time.UTC,
		},
	}

	// date only, the last day is filled completely
	query, _ := q.buildQueryWithFill(req, dimensions.Hour{})
	assert.Equal(t, "WITH FILL FROM toStartOfDay(toDateTime(?, 'UTC')) TO toStartOfDay(toDateTime(?, 'UTC')) + INTERVAL 1 DAY STEP INTERVAL 1 HOUR", query)
	query, _ = q.buildQueryWithFill(req, dimensions.Minute{})
	assert.Equal(t, "WITH FILL FROM toStartOfDay(toDateTime(?, 'UTC')) TO toStartOfDay(toDateTime(?, 'UTC')) + INTERVAL 1 DAY STEP INTERVAL 1 MINUTE", query)

	// open-ended periods cannot be filled
	req.Period.From = time.Time{}
	query, args := q.buildQueryWithFill(req, dimensions.Day{})
	assert.Empty(t, query)
	assert.Empty(t, args)
}

func TestQuerySortResults(t *testing.T) {
	q := NewQuery(client)
	q.primaryTable = pkg.TableSessions
	day := time.Date(2026, time.January, 16, 0, 0, 0, 0, time.UTC)
	results := []report.Result{
		{DimensionValues: []any{"/b", day}, MetricValues: []any{uint64(1), 0.5}},
		{DimensionValues: []any{"/a", day.AddDate(0, 0, 1)}, MetricValues: []any{uint64(3), 0.1}},
		{DimensionValues: []any{"/c", day.AddDate(0, 0, -1)}, MetricValues: []any{uint64(2), 0.9}},
	}
	requestDimensions := []dimensions.Dimension{dimensions.Path{}, dimensions.Day{}}
	requestMetrics := []metrics.Metric{metrics.Visitors{}, metrics.BounceRate{}}

	// sort by dimension
	q.sortResults(results, requestDimensions, requestMetrics, []request.OrderBy{{Dimension: dimensions.Path{}, Direction: request.DirectionASC}})
	assert.Equal(t, "/a", results[0].DimensionValues[0])
	assert.Equal(t, "/b", results[1].DimensionValues[0])
	assert.Equal(t, "/c", results[2].DimensionValues[0])

	// sort by time dimension
	q.sortResults(results, requestDimensions, requestMetrics, []request.OrderBy{{Dimension: dimensions.Day{}, Direction: request.DirectionDESC}})
	assert.Equal(t, "/a", results[0].DimensionValues[0])
	assert.Equal(t, "/b", results[1].DimensionValues[0])
	assert.Equal(t, "/c", results[2].DimensionValues[0])

	// sort by metric
	q.sortResults(results, requestDimensions, requestMetrics, []request.OrderBy{{Metric: metrics.BounceRate{}, Direction: request.DirectionDESC}})
	assert.Equal(t, "/c", results[0].DimensionValues[0])
	assert.Equal(t, "/b", results[1].DimensionValues[0])
	assert.Equal(t, "/a", results[2].DimensionValues[0])
}

func TestQueryCompareAny(t *testing.T) {
	q := NewQuery(client)
	day := time.Date(2026, time.January, 16, 0, 0, 0, 0, time.UTC)
	assert.Equal(t, -1, q.compareAny(uint64(1), uint64(2)))
	assert.Equal(t, 1, q.compareAny(2.5, 1.5))
	assert.Equal(t, 0, q.compareAny("a", "a"))
	assert.Equal(t, -1, q.compareAny(uint8(1), uint8(2)))
	assert.Equal(t, 1, q.compareAny(int64(2), int64(-1)))
	assert.Equal(t, -1, q.compareAny(day, day.Add(time.Hour)))
	assert.Equal(t, -1, q.compareAny(nil, uint64(1)))
	assert.Equal(t, 1, q.compareAny(uint64(1), nil))
	assert.Equal(t, 0, q.compareAny(nil, nil))

	// different types must not panic
	assert.Equal(t, 0, q.compareAny(uint64(1), "1"))
	assert.Equal(t, 0, q.compareAny(struct{}{}, struct{}{}))
}

func TestQueryMergeResultsJoinTableEqualsPrimary(t *testing.T) {
	q := NewQuery(client)
	q.primaryTable = pkg.TableEvents
	q.joinTable = pkg.TableSessions
	requestMetrics := []metrics.Metric{metrics.Events{}, metrics.Bounces{}, metrics.Visitors{}}
	primaryMetrics, secondaryMetrics := q.splitMetrics(requestMetrics)
	assert.Equal(t, []metrics.Metric{metrics.Events{}, metrics.Visitors{}}, primaryMetrics)
	assert.Equal(t, []metrics.Metric{metrics.Bounces{}}, secondaryMetrics)
	primary := []report.Result{{DimensionValues: []any{"/"}, MetricValues: []any{uint64(5), uint64(2)}}}
	secondary := []report.Result{{DimensionValues: []any{"/"}, MetricValues: []any{uint64(1)}}}
	q.mergeResults(primary, secondary, requestMetrics, primaryMetrics)
	assert.Equal(t, []any{uint64(5), uint64(1), uint64(2)}, primary[0].MetricValues)
}

func TestQueryFunnelStepError(t *testing.T) {
	from := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	req := request.FunnelRequest{
		SiteID: 1,
		Period: request.Period{
			From: from,
			To:   from.AddDate(0, 0, 30),
		},
		Filter: [][]request.Filter{
			{{Dimension: dimensions.Path{}, Values: []any{"/"}}},
			{
				{
					// mixing tables within an OR group is not supported
					Operator: request.OperatorGroupOr,
					Filter: []request.Filter{
						{Dimension: dimensions.Event{}, Values: []any{"Contact Button"}},
						{Dimension: dimensions.EntryPath{}, Values: []any{"/"}},
					},
				},
			},
		},
	}
	query, args, errs := NewQuery(client).DryRunFunnel(req)
	assert.Len(t, errs, 1)
	assert.Contains(t, errs[0].Error(), "funnel step 2")
	assert.Empty(t, query)
	assert.Nil(t, args)
	r := NewQuery(client).Funnel(req)
	assert.Len(t, r.Meta.Errors, 1)
}

func TestQueryFilterAnyDimensions(t *testing.T) {
	loadTestData(t, []string{
		"simple bounced + event (non-interactive)",
		"simple",
		"three page views + event",
	})
	from := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	period := request.Period{
		From: from,
		To:   from.AddDate(0, 0, 30),
	}

	// filters on columns selected using any() must not reference the aggregation in WHERE
	r := NewQuery(client).Run(request.Request{
		SiteID: 1,
		Period: period,
		Dimensions: []dimensions.Dimension{
			dimensions.City{},
			dimensions.Region{Any: true},
			dimensions.Country{Any: true},
			dimensions.Referrer{Any: true},
		},
		Metrics: []metrics.Metric{
			metrics.Visitors{},
		},
		Filter: []request.Filter{
			{Dimension: dimensions.Country{}, Values: []any{"de"}},
			{Dimension: dimensions.Region{}, Values: []any{"Bavaria"}},
			{Dimension: dimensions.City{}, Values: []any{"Munich"}},
			{Dimension: dimensions.Referrer{}, Values: []any{"https://google.com"}},
		},
	})
	assert.Empty(t, r.Meta.Errors)
	assert.Len(t, r.Results, 1)
	assert.Equal(t, uint64(1), r.Results[0].MetricValues[0])
	assert.Equal(t, []any{"Munich", "Bavaria", "de", "https://google.com"}, r.Results[0].DimensionValues)

	// the filter dimension itself uses any() (e.g. when searching the referrer list)
	r = NewQuery(client).Run(request.Request{
		SiteID: 1,
		Period: period,
		Dimensions: []dimensions.Dimension{
			dimensions.Referrer{Any: true},
			dimensions.ReferrerName{},
		},
		Metrics: []metrics.Metric{
			metrics.Visitors{},
		},
		Filter: []request.Filter{
			{
				Operator:  request.OperatorGroupOr,
				Dimension: dimensions.Referrer{Any: true},
				Filter: []request.Filter{
					{Operator: request.OperatorContains, Dimension: dimensions.Referrer{Any: true}, Values: []any{"google"}},
				},
			},
		},
	})
	assert.Empty(t, r.Meta.Errors)
	assert.NotEmpty(t, r.Results)

	// tags
	r = NewQuery(client).Run(request.Request{
		SiteID: 1,
		Period: period,
		Dimensions: []dimensions.Dimension{
			dimensions.TagValue{Key: "author"},
			dimensions.Country{Any: true},
		},
		Metrics: []metrics.Metric{
			metrics.Visitors{},
		},
		Filter: []request.Filter{
			{Dimension: dimensions.TagKey{}, Values: []any{"author"}},
			{Dimension: dimensions.TagValue{Key: "author"}, Values: []any{"John Doe"}},
			{Dimension: dimensions.Country{}, Values: []any{"de"}},
		},
	})
	assert.Empty(t, r.Meta.Errors)
	assert.Len(t, r.Results, 1)
	assert.Equal(t, []any{"John Doe", "de"}, r.Results[0].DimensionValues)

	// event metadata
	r = NewQuery(client).Run(request.Request{
		SiteID: 1,
		Period: period,
		Dimensions: []dimensions.Dimension{
			dimensions.Event{},
			dimensions.EventMetaKey{Any: true},
		},
		Metrics: []metrics.Metric{
			metrics.Visitors{},
		},
		Filter: []request.Filter{
			{Dimension: dimensions.EventMetaKey{}, Values: []any{"position"}},
			{Dimension: dimensions.EventMeta{Path: "position"}, Values: []any{"hero"}},
		},
	})
	assert.Empty(t, r.Meta.Errors)
	assert.Len(t, r.Results, 1)
	assert.Equal(t, "Contact Button", r.Results[0].DimensionValues[0])
}

func TestQueryBuildQueryFilterComparison(t *testing.T) {
	q := NewQuery(client)
	where, args := q.buildQueryFilter(request.Request{}, pkg.TableSessions, request.Filter{
		Operator:  request.OperatorGreaterOrEqual,
		Dimension: dimensions.PageViews{},
		Values:    []any{float64(5)},
	})
	assert.Equal(t, `"session_v7"."page_views" >= ?`, where)
	assert.Equal(t, []any{uint64(5)}, args)

	where, args = q.buildQueryFilter(request.Request{}, pkg.TableSessions, request.Filter{
		Operator:  request.OperatorLess,
		Dimension: dimensions.Duration{},
		Values:    []any{10, "60"},
	})
	assert.Equal(t, `"session_v7"."duration_seconds" < ? OR "session_v7"."duration_seconds" < ?`, where)
	assert.Equal(t, []any{uint64(10), uint64(60)}, args)

	where, args = q.buildQueryFilter(request.Request{}, pkg.TableSessions, request.Filter{
		Dimension: dimensions.Bounced{},
		Values:    []any{true},
	})
	assert.Equal(t, `"session_v7"."is_bounce" = ?`, where)
	assert.Equal(t, []any{uint64(1)}, args)
}

func TestQueryFilterSessionMetrics(t *testing.T) {
	loadTestData(t, []string{
		"simple bounced + event (non-interactive)",
		"simple",
		"three page views + event",
		"referrer reset",
	})
	from := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	period := request.Period{
		From: from,
		To:   from.AddDate(0, 0, 30),
	}
	tests := []struct {
		name     string
		filter   []request.Filter
		visitors uint64
		sessions uint64
		views    uint64
	}{
		{"page views = 1", []request.Filter{{Dimension: dimensions.PageViews{}, Values: []any{1}}}, 2, 3, 3},
		{"page views >= 2", []request.Filter{{Operator: request.OperatorGreaterOrEqual, Dimension: dimensions.PageViews{}, Values: []any{2}}}, 2, 2, 5},
		{"page views < 3", []request.Filter{{Operator: request.OperatorLess, Dimension: dimensions.PageViews{}, Values: []any{3}}}, 3, 4, 5},
		{"bounced", []request.Filter{{Dimension: dimensions.Bounced{}, Values: []any{true}}}, 2, 3, 3},
		{"not bounced", []request.Filter{{Dimension: dimensions.Bounced{}, Values: []any{0}}}, 2, 2, 5},
		{"duration > 200", []request.Filter{{Operator: request.OperatorGreater, Dimension: dimensions.Duration{}, Values: []any{200}}}, 1, 1, 2},
		{"0 < duration <= 180", []request.Filter{
			{Operator: request.OperatorGreater, Dimension: dimensions.Duration{}, Values: []any{0}},
			{Operator: request.OperatorLessOrEqual, Dimension: dimensions.Duration{}, Values: []any{180}},
		}, 1, 1, 3},
		{"events >= 1", []request.Filter{{Operator: request.OperatorGreaterOrEqual, Dimension: dimensions.SessionEvents{}, Values: []any{1}}}, 3, 3, 5},
		{"events = 0", []request.Filter{{Dimension: dimensions.SessionEvents{}, Values: []any{0}}}, 2, 2, 3},
		{"named events < 1", []request.Filter{{Operator: request.OperatorLess, Dimension: dimensions.SessionEvents{Event: "Contact Button"}, Values: []any{1}}}, 2, 2, 3},
		{"unknown named events = 0", []request.Filter{{Dimension: dimensions.SessionEvents{Event: "unknown"}, Values: []any{0}}}, 4, 5, 8},
		{"time on page > 100", []request.Filter{{Operator: request.OperatorGreater, Dimension: dimensions.TimeOnPage{}, Values: []any{100}}}, 2, 2, 2},
		{"time on page <= 60", []request.Filter{{Operator: request.OperatorLessOrEqual, Dimension: dimensions.TimeOnPage{}, Values: []any{60}}}, 1, 1, 1},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			req := request.Request{
				SiteID:  1,
				Period:  period,
				Metrics: []metrics.Metric{metrics.Visitors{}, metrics.Sessions{}},
				Filter:  test.filter,
			}
			assert.Empty(t, req.Validate())
			r := NewQuery(client).Run(req)
			assert.Empty(t, r.Meta.Errors)
			assert.Len(t, r.Results, 1)
			assert.Equal(t, []any{test.visitors, test.sessions}, r.Results[0].MetricValues)

			// page views are stored in a different table and use a subquery for the filter
			req.Metrics = []metrics.Metric{metrics.PageViews{}}
			r = NewQuery(client).Run(req)
			assert.Empty(t, r.Meta.Errors)
			assert.Len(t, r.Results, 1)
			assert.Equal(t, []any{test.views}, r.Results[0].MetricValues)
		})
	}
}

func TestQueryFilterEventMetaNumeric(t *testing.T) {
	loadTestData(t, []string{
		"simple bounced + event (non-interactive)",
		"simple",
		"three page views + event",
		"referrer reset",
	})
	from := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	period := request.Period{
		From: from,
		To:   from.AddDate(0, 0, 30),
	}
	tests := []struct {
		name     string
		filter   request.Filter
		events   uint64
		visitors uint64
	}{
		{"price > 50", request.Filter{Operator: request.OperatorGreater, Dimension: dimensions.EventMeta{Path: "price"}, Values: []any{50}}, 2, 2},
		{"price <= 24.99", request.Filter{Operator: request.OperatorLessOrEqual, Dimension: dimensions.EventMeta{Path: "price"}, Values: []any{"24.99"}}, 1, 1},
		{"price < 0", request.Filter{Operator: request.OperatorLess, Dimension: dimensions.EventMetaValue{Path: "price"}, Values: []any{float64(0)}}, 0, 0},
		{"non-numeric position", request.Filter{Operator: request.OperatorGreater, Dimension: dimensions.EventMeta{Path: "position"}, Values: []any{0}}, 0, 0},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			req := request.Request{
				SiteID:  1,
				Period:  period,
				Metrics: []metrics.Metric{metrics.Events{}},
				Filter:  []request.Filter{test.filter},
			}
			assert.Empty(t, req.Validate())
			r := NewQuery(client).Run(req)
			assert.Empty(t, r.Meta.Errors)

			assert.Equal(t, test.events, firstMetricValue(r))

			req.Metrics = []metrics.Metric{metrics.Visitors{}}
			r = NewQuery(client).Run(req)
			assert.Empty(t, r.Meta.Errors)

			assert.Equal(t, test.visitors, firstMetricValue(r))
		})
	}
}

// firstMetricValue returns the first metric value of the first result or 0 if there are no results.
func firstMetricValue(r report.Report) uint64 {
	if len(r.Results) == 0 {
		return 0
	}

	return r.Results[0].MetricValues[0].(uint64)
}
