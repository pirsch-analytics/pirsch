package query

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/ClickHouse/clickhouse-go/v2/lib/timezone"
	"github.com/pirsch-analytics/pirsch/v7/pkg"
	"github.com/pirsch-analytics/pirsch/v7/pkg/db"
	"github.com/pirsch-analytics/pirsch/v7/pkg/model"
	"github.com/pirsch-analytics/pirsch/v7/pkg/reporting/dimensions"
	"github.com/pirsch-analytics/pirsch/v7/pkg/reporting/metrics"
	"github.com/pirsch-analytics/pirsch/v7/pkg/reporting/request"
	"github.com/stretchr/testify/assert"
)

func TestQueryDryRun(t *testing.T) {
	loadTestData(t, []string{
		"scenario",
		"simple bounced + event (non-interactive)",
		"simple",
		"three page views + event",
		"referrer reset",
	})
	q, from, to := newQuery()
	req := request.Request{
		SiteID: 1,
		Period: request.Period{
			From:     from,
			To:       to,
			Timezone: time.UTC,
		},
		Dimensions: []dimensions.Dimension{
			dimensions.Day{},
		},
		Metrics: []metrics.Metric{
			metrics.Visitors{},
			metrics.PageViews{},
		},
	}
	req.Validate()

	// tables
	query, args, _, _, err := q.DryRun(req)
	assert.Empty(t, err)
	assert.NotEmpty(t, query)
	assert.Len(t, args, 3)
}

func TestQueryDryRunImported(t *testing.T) {
	loadTestData(t, []string{
		"simple",
		"imported referrer",
	})
	q, from, to := newQuery()
	req := request.Request{
		SiteID: 1,
		Period: request.Period{
			From:          from.Add(time.Hour * 24 * -3),
			To:            to,
			ImportedUntil: from,
		},
		Metrics: []metrics.Metric{
			metrics.Visitors{},
			metrics.Sessions{},
			metrics.Bounces{},
			metrics.RelativeVisitors{},
			metrics.BounceRate{},
		},
		Dimensions: []dimensions.Dimension{
			dimensions.Referrer{},
		},
		OrderBy: []request.OrderBy{
			{
				Metric:    metrics.Visitors{},
				Direction: request.DirectionDESC,
			},
		},
		Options: &request.Options{
			IncludeImportedStatistics: true,
		},
	}
	req.Validate()

	// tables
	query, args, _, _, err := q.DryRun(req)
	assert.Empty(t, err)
	assert.NotEmpty(t, query)
	assert.Len(t, args, 15)
}

func TestQuerySessions(t *testing.T) {
	loadTestData(t, []string{
		"scenario",
		"simple bounced + event (non-interactive)",
		"simple",
		"three page views + event",
		"referrer reset",
	})
	q, from, to := newQuery()
	req := request.Request{
		SiteID: 1,
		Period: request.Period{
			From:     from,
			To:       to,
			Timezone: time.UTC,
		},
		Dimensions: []dimensions.Dimension{
			dimensions.Day{},
		},
		Metrics: []metrics.Metric{
			metrics.Visitors{},
			metrics.PageViews{},
			metrics.Sessions{},
			metrics.Bounces{},
			metrics.BounceRate{},
			metrics.AvgSessionDuration{},
		},
		Options: &request.Options{
			Sample: 10000000,
		},
	}

	// tables
	r := q.Run(req)
	assert.Empty(t, r.Meta.Errors)
	assert.Equal(t, pkg.TableSessions, q.primaryTable)
	assert.Empty(t, q.primaryFilter)
	assert.Empty(t, q.subqueryFilter)

	// query
	query, args := q.buildQuery(req)
	assert.NotEmpty(t, query)
	assert.Len(t, args, 3)
	assert.Equal(t, uint64(1), args[0])
	assert.Equal(t, "2026-01-01", args[1])
	assert.Equal(t, "2026-01-31", args[2])

	// result dimensions
	assert.Len(t, r.Results, 2)
	assert.Equal(t, from, r.Results[0].DimensionValues[0])

	// result metrics row 0
	assert.Equal(t, uint64(2), r.Results[0].MetricValues[0])
	assert.Equal(t, uint64(3), r.Results[0].MetricValues[1])
	assert.Equal(t, uint64(2), r.Results[0].MetricValues[2])
	assert.Equal(t, uint64(1), r.Results[0].MetricValues[3])
	assert.Equal(t, 0.5, r.Results[0].MetricValues[4])
	assert.InDelta(t, 300, r.Results[0].MetricValues[5], 0.001)

	// result metrics row 1
	assert.Equal(t, from.Add(time.Hour*24), r.Results[1].DimensionValues[0])
	assert.Equal(t, uint64(2), r.Results[1].MetricValues[0])
	assert.Equal(t, uint64(5), r.Results[1].MetricValues[1])
	assert.Equal(t, uint64(3), r.Results[1].MetricValues[2])
	assert.Equal(t, uint64(2), r.Results[1].MetricValues[3])
	assert.InDelta(t, 0.6666, r.Results[1].MetricValues[4], 0.001)
	assert.InDelta(t, 180, r.Results[1].MetricValues[5], 0.001)
}

func TestQueryPageViews(t *testing.T) {
	loadTestData(t, []string{
		"scenario",
		"simple bounced + event (non-interactive)",
		"simple",
		"three page views + event",
		"referrer reset",
	})
	q, from, to := newQuery()
	req := request.Request{
		SiteID: 1,
		Period: request.Period{
			From:     from,
			To:       to,
			Timezone: time.UTC,
		},
		Dimensions: []dimensions.Dimension{
			dimensions.Path{},
		},
		Metrics: []metrics.Metric{
			metrics.Visitors{},
			metrics.RelativeVisitors{},
			metrics.PageViews{},
			metrics.RelativeViews{},
			metrics.Sessions{},
			metrics.Bounces{},
			metrics.BounceRate{},
			metrics.AvgTimeOnPage{},
		},
		OrderBy: []request.OrderBy{
			{Metric: metrics.PageViews{}},
		},
		Filter: []request.Filter{
			{
				Dimension: dimensions.Path{},
				Values:    []any{"/", "/pricing", "/landing"},
			},
		},
	}
	assert.Empty(t, req.Validate())

	// tables
	r := q.Run(req)
	assert.Empty(t, r.Meta.Errors)
	assert.Equal(t, pkg.TablePageViews, q.primaryTable) // overwritten for subquery
	assert.Equal(t, pkg.TableSessions, q.joinTable)
	assert.Len(t, q.primaryFilter, 1)
	assert.Empty(t, q.subqueryFilter)

	// query
	query, args := q.buildQuery(req)
	assert.NotEmpty(t, query)
	assert.Len(t, args, 13)
	assert.Equal(t, uint64(1), args[0])
	assert.Equal(t, "2026-01-01", args[1])
	assert.Equal(t, "2026-01-31", args[2])
	assert.Equal(t, uint64(1), args[3])
	assert.Equal(t, "2026-01-01", args[4])
	assert.Equal(t, "2026-01-31", args[5])
	assert.Equal(t, uint64(1), args[6])
	assert.Equal(t, "2026-01-01", args[7])
	assert.Equal(t, "2026-01-31", args[8])
	assert.Equal(t, uint64(1), args[9])
	assert.Equal(t, "2026-01-01", args[10])
	assert.Equal(t, "2026-01-31", args[11])
	assert.Equal(t, []any{"/", "/pricing", "/landing"}, args[12])

	// result
	assert.Len(t, r.Results, 3)
	assert.Len(t, r.Results[0].DimensionValues, 1)
	assert.Len(t, r.Results[0].MetricValues, 8)
	assert.Len(t, r.Results[1].DimensionValues, 1)
	assert.Len(t, r.Results[1].MetricValues, 8)
	assert.Len(t, r.Results[2].DimensionValues, 1)
	assert.Len(t, r.Results[2].MetricValues, 8)

	// result dimensions
	assert.Equal(t, "/", r.Results[0].DimensionValues[0])
	assert.Equal(t, "/pricing", r.Results[1].DimensionValues[0])
	assert.Equal(t, "/landing", r.Results[2].DimensionValues[0])

	// result metrics row 0
	assert.Equal(t, uint64(4), r.Results[0].MetricValues[0])
	assert.InDelta(t, 1, r.Results[0].MetricValues[1], 0.001)
	assert.Equal(t, uint64(5), r.Results[0].MetricValues[2])
	assert.InDelta(t, 0.625, r.Results[0].MetricValues[3], 0.001)
	assert.Equal(t, uint64(5), r.Results[0].MetricValues[4])
	assert.Equal(t, uint64(3), r.Results[0].MetricValues[5])
	assert.InDelta(t, 0.75, r.Results[0].MetricValues[6], 0.001)
	assert.InDelta(t, float64(300), r.Results[0].MetricValues[7], 0.001)

	// result metrics row 1
	assert.Equal(t, uint64(2), r.Results[1].MetricValues[0])
	assert.InDelta(t, 0.5, r.Results[1].MetricValues[1], 0.001)
	assert.Equal(t, uint64(2), r.Results[1].MetricValues[2])
	assert.InDelta(t, 0.25, r.Results[1].MetricValues[3], 0.001)
	assert.Equal(t, uint64(2), r.Results[1].MetricValues[4])
	assert.Equal(t, uint64(0), r.Results[1].MetricValues[5])
	assert.InDelta(t, 0, r.Results[1].MetricValues[6], 0.001)
	assert.InDelta(t, float64(60), r.Results[1].MetricValues[7], 0.001)

	// result metrics row 2
	assert.Equal(t, uint64(1), r.Results[2].MetricValues[0])
	assert.InDelta(t, 0.25, r.Results[2].MetricValues[1], 0.001)
	assert.Equal(t, uint64(1), r.Results[2].MetricValues[2])
	assert.InDelta(t, 0.125, r.Results[2].MetricValues[3], 0.001)
	assert.Equal(t, uint64(1), r.Results[2].MetricValues[4])
	assert.Equal(t, uint64(0), r.Results[2].MetricValues[5])
	assert.InDelta(t, 0, r.Results[2].MetricValues[6], 0.001)
	assert.InDelta(t, float64(120), r.Results[2].MetricValues[7], 0.001)
}

func TestQueryWithoutPeriod(t *testing.T) {
	q := NewQuery(client)
	req := request.Request{
		SiteID: 1,
		Metrics: []metrics.Metric{
			metrics.Visitors{},
		},
	}
	assert.Len(t, req.Validate(), 1)
	r := q.Run(req)
	assert.Len(t, r.Meta.Errors, 1)
	assert.Empty(t, r.Results)
}

func TestQueryEntries(t *testing.T) {
	loadTestData(t, []string{
		"scenario",
		"simple bounced + event (non-interactive)",
		"simple",
		"three page views + event",
		"referrer reset",
	})
	q, from, to := newQuery()
	req := request.Request{
		SiteID: 1,
		Period: request.Period{
			From:     from,
			To:       to,
			Timezone: time.UTC,
		},
		Dimensions: []dimensions.Dimension{
			dimensions.EntryPath{},
		},
		Metrics: []metrics.Metric{
			metrics.Visitors{},
			metrics.Entries{},
			metrics.EntryRate{},
		},
		OrderBy: []request.OrderBy{
			{Metric: metrics.Entries{}},
		},
	}
	assert.Empty(t, req.Validate())

	// tables
	r := q.Run(req)
	assert.Empty(t, r.Meta.Errors)
	assert.Equal(t, pkg.TableSessions, q.primaryTable)
	assert.Empty(t, q.primaryFilter)
	assert.Empty(t, q.subqueryFilter)

	// query
	query, args := q.buildQuery(req)
	assert.NotEmpty(t, query)
	assert.Len(t, args, 6)
	assert.Equal(t, uint64(1), args[0])
	assert.Equal(t, "2026-01-01", args[1])
	assert.Equal(t, "2026-01-31", args[2])
	assert.Equal(t, uint64(1), args[3])
	assert.Equal(t, "2026-01-01", args[4])
	assert.Equal(t, "2026-01-31", args[5])

	// result
	assert.Len(t, r.Results, 2)
	assert.Len(t, r.Results[0].DimensionValues, 1)
	assert.Len(t, r.Results[0].MetricValues, 3)
	assert.Len(t, r.Results[1].DimensionValues, 1)
	assert.Len(t, r.Results[1].MetricValues, 3)

	// result dimensions
	assert.Equal(t, "/", r.Results[0].DimensionValues[0])
	assert.Equal(t, "/landing", r.Results[1].DimensionValues[0])

	// result metrics row 0
	assert.Equal(t, uint64(3), r.Results[0].MetricValues[0])
	assert.Equal(t, uint64(4), r.Results[0].MetricValues[1])
	assert.InDelta(t, 0.8, r.Results[0].MetricValues[2], 0.001)

	// result metrics row 1
	assert.Equal(t, uint64(1), r.Results[1].MetricValues[0])
	assert.Equal(t, uint64(1), r.Results[1].MetricValues[1])
	assert.InDelta(t, 0.2, r.Results[1].MetricValues[2], 0.001)
}

func TestQueryExits(t *testing.T) {
	loadTestData(t, []string{
		"scenario",
		"simple bounced + event (non-interactive)",
		"simple",
		"three page views + event",
		"referrer reset",
	})
	q, from, to := newQuery()
	req := request.Request{
		SiteID: 1,
		Period: request.Period{
			From:     from,
			To:       to,
			Timezone: time.UTC,
		},
		Dimensions: []dimensions.Dimension{
			dimensions.ExitPath{},
		},
		Metrics: []metrics.Metric{
			metrics.Visitors{},
			metrics.Exits{},
			metrics.ExitRate{},
		},
		OrderBy: []request.OrderBy{
			{Metric: metrics.Exits{}},
		},
	}
	assert.Empty(t, req.Validate())

	// tables
	r := q.Run(req)
	assert.Empty(t, r.Meta.Errors)
	assert.Equal(t, pkg.TableSessions, q.primaryTable)
	assert.Empty(t, q.primaryFilter)
	assert.Empty(t, q.subqueryFilter)

	// query
	query, args := q.buildQuery(req)
	assert.NotEmpty(t, query)
	assert.Len(t, args, 6)
	assert.Equal(t, uint64(1), args[0])
	assert.Equal(t, "2026-01-01", args[1])
	assert.Equal(t, "2026-01-31", args[2])
	assert.Equal(t, uint64(1), args[3])
	assert.Equal(t, "2026-01-01", args[4])
	assert.Equal(t, "2026-01-31", args[5])

	// result
	assert.Len(t, r.Results, 2)
	assert.Len(t, r.Results[0].DimensionValues, 1)
	assert.Len(t, r.Results[0].MetricValues, 3)
	assert.Len(t, r.Results[1].DimensionValues, 1)
	assert.Len(t, r.Results[1].MetricValues, 3)

	// result dimensions
	assert.Equal(t, "/", r.Results[0].DimensionValues[0])
	assert.Equal(t, "/pricing", r.Results[1].DimensionValues[0])

	// result metrics row 0
	assert.Equal(t, uint64(3), r.Results[0].MetricValues[0])
	assert.Equal(t, uint64(4), r.Results[0].MetricValues[1])
	assert.InDelta(t, 0.8, r.Results[0].MetricValues[2], 0.001)

	// result metrics row 1
	assert.Equal(t, uint64(1), r.Results[1].MetricValues[0])
	assert.Equal(t, uint64(1), r.Results[1].MetricValues[1])
	assert.InDelta(t, 0.2, r.Results[1].MetricValues[2], 0.001)
}

func TestQueryEvents(t *testing.T) {
	loadTestData(t, []string{
		"scenario",
		"simple bounced + event (non-interactive)",
		"simple",
		"three page views + event",
		"referrer reset",
	})
	q, from, to := newQuery()
	req := request.Request{
		SiteID: 1,
		Period: request.Period{
			From:     from,
			To:       to,
			Timezone: time.UTC,
		},
		Dimensions: []dimensions.Dimension{
			dimensions.Event{},
		},
		Metrics: []metrics.Metric{
			metrics.Visitors{},
			metrics.Events{},
			metrics.CR{},
		},
	}
	assert.Empty(t, req.Validate())

	// tables
	r := q.Run(req)
	assert.Empty(t, r.Meta.Errors)
	assert.Equal(t, pkg.TableEvents, q.primaryTable)
	assert.Empty(t, q.primaryFilter)
	assert.Empty(t, q.subqueryFilter)

	// query
	query, args := q.buildQuery(req)
	assert.NotEmpty(t, query)
	assert.Len(t, args, 6)
	assert.Equal(t, uint64(1), args[0])
	assert.Equal(t, "2026-01-01", args[1])
	assert.Equal(t, "2026-01-31", args[2])
	assert.Equal(t, uint64(1), args[3])
	assert.Equal(t, "2026-01-01", args[4])
	assert.Equal(t, "2026-01-31", args[5])

	// result
	assert.Len(t, r.Results, 1)
	assert.Len(t, r.Results[0].DimensionValues, 1)
	assert.Len(t, r.Results[0].MetricValues, 3)
	assert.Equal(t, "Contact Button", r.Results[0].DimensionValues[0])
	assert.Equal(t, uint64(3), r.Results[0].MetricValues[0])
	assert.Equal(t, uint64(3), r.Results[0].MetricValues[1])
	assert.InDelta(t, 0.75, r.Results[0].MetricValues[2], 0.001)
}

func TestQueryEventPages(t *testing.T) {
	loadTestData(t, []string{
		"simple bounced + event (non-interactive)",
	})
	q, from, to := newQuery()
	req := request.Request{
		SiteID: 1,
		Period: request.Period{
			From:     from,
			To:       to,
			Timezone: time.UTC,
		},
		Dimensions: []dimensions.Dimension{
			dimensions.Event{},
			dimensions.Path{},
		},
		Metrics: []metrics.Metric{
			metrics.Visitors{},
			metrics.Events{},
		},
		Filter: []request.Filter{
			{
				Dimension: dimensions.Path{},
				Values:    []any{"/"},
			},
		},
	}
	assert.Empty(t, req.Validate())

	// tables
	r := q.Run(req)
	assert.Empty(t, r.Meta.Errors)
	assert.Equal(t, pkg.TableEvents, q.primaryTable)
	assert.Len(t, q.primaryFilter, 1)
	assert.Empty(t, q.subqueryFilter)

	// query
	query, args := q.buildQuery(req)
	assert.NotEmpty(t, query)
	assert.Len(t, args, 4)
	assert.Equal(t, uint64(1), args[0])
	assert.Equal(t, "2026-01-01", args[1])
	assert.Equal(t, "2026-01-31", args[2])
	assert.Equal(t, "/", args[3])

	// result
	assert.Len(t, r.Results, 1)
	assert.Len(t, r.Results[0].DimensionValues, 2)
	assert.Len(t, r.Results[0].MetricValues, 2)
	assert.Equal(t, "Contact Button", r.Results[0].DimensionValues[0])
	assert.Equal(t, "/", r.Results[0].DimensionValues[1])
	assert.Equal(t, uint64(1), r.Results[0].MetricValues[0])
	assert.Equal(t, uint64(1), r.Results[0].MetricValues[1])
}

func TestQuerySessionsFiltered(t *testing.T) {
	loadTestData(t, []string{
		"scenario",
		"simple bounced + event (non-interactive)",
		"simple",
		"three page views + event",
		"referrer reset",
	})
	q, from, to := newQuery()
	req := request.Request{
		SiteID: 1,
		Period: request.Period{
			From:     from,
			To:       to,
			Timezone: time.UTC,
		},
		Dimensions: []dimensions.Dimension{
			dimensions.Day{},
		},
		Metrics: []metrics.Metric{
			metrics.Visitors{},
		},
		Filter: []request.Filter{
			{
				Dimension: dimensions.EntryPath{},
				Values:    []any{"/"},
			},
			{
				Operator: request.OperatorGroupOr,
				Filter: []request.Filter{
					{
						Operator:  request.OperatorIs,
						Dimension: dimensions.Path{},
						Values:    []any{"/pricing", "/landing"},
					},
					{
						Operator:  request.OperatorIs,
						Dimension: dimensions.Referrer{},
						Values:    []any{"https://duckduckgo.com"},
					},
				},
			},
			{
				Dimension: dimensions.Platform{},
				Values:    []any{pkg.PlatformDesktop, pkg.PlatformMobile},
			},
		},
	}
	assert.Empty(t, req.Validate())

	// tables and filter
	r := q.Run(req)
	assert.Empty(t, r.Meta.Errors)
	assert.Equal(t, pkg.TableSessions, q.primaryTable)
	assert.Len(t, q.primaryFilter, 2)
	assert.Equal(t, pkg.TableSessions, q.primaryFilter[0].table)
	assert.Equal(t, dimensions.EntryPath{}, q.primaryFilter[0].filter.Dimension)
	assert.Equal(t, []any{"/"}, q.primaryFilter[0].filter.Values)
	assert.Len(t, q.subqueryFilter, 1)
	assert.Equal(t, pkg.TablePageViews, q.subqueryFilter[0].table)
	assert.Equal(t, request.OperatorGroupOr, q.subqueryFilter[0].filter.Operator)
	assert.Len(t, q.subqueryFilter[0].filter.Filter, 2)
	assert.Equal(t, request.OperatorIs, q.subqueryFilter[0].filter.Filter[0].Operator)
	assert.Equal(t, request.OperatorIs, q.subqueryFilter[0].filter.Filter[1].Operator)
	assert.Equal(t, dimensions.Path{}, q.subqueryFilter[0].filter.Filter[0].Dimension)
	assert.Equal(t, dimensions.Referrer{}, q.subqueryFilter[0].filter.Filter[1].Dimension)
	assert.Equal(t, []any{"/pricing", "/landing"}, q.subqueryFilter[0].filter.Filter[0].Values)
	assert.Equal(t, []any{"https://duckduckgo.com"}, q.subqueryFilter[0].filter.Filter[1].Values)

	// query
	query, args := q.buildQuery(req)
	assert.NotEmpty(t, query)
	assert.Len(t, args, 10)
	assert.Equal(t, uint64(1), args[0])
	assert.Equal(t, "2026-01-01", args[1])
	assert.Equal(t, "2026-01-31", args[2])
	assert.Equal(t, "/", args[3])
	assert.Equal(t, []any{uint64(pkg.PlatformDesktop), uint64(pkg.PlatformMobile)}, args[4])
	assert.Equal(t, uint64(1), args[5])
	assert.Equal(t, "2026-01-01", args[6])
	assert.Equal(t, "2026-01-31", args[7])
	assert.Equal(t, []any{"/pricing", "/landing"}, args[8])
	assert.Equal(t, "https://duckduckgo.com", args[9])

	// result
	assert.Len(t, r.Results, 2)
	assert.Len(t, r.Results[0].DimensionValues, 1)
	assert.Len(t, r.Results[0].MetricValues, 1)
	assert.Len(t, r.Results[1].DimensionValues, 1)
	assert.Len(t, r.Results[1].MetricValues, 1)
	assert.Equal(t, from, r.Results[0].DimensionValues[0])
	assert.Equal(t, from.Add(time.Hour*24), r.Results[1].DimensionValues[0])
	assert.Equal(t, uint64(2), r.Results[0].MetricValues[0])
	assert.Equal(t, uint64(2), r.Results[0].MetricValues[0])
}

func TestQueryPageViewsFiltered(t *testing.T) {
	loadTestData(t, []string{
		"scenario",
		"simple bounced + event (non-interactive)",
		"simple",
		"three page views + event",
		"referrer reset",
	})
	q, from, to := newQuery()
	req := request.Request{
		SiteID: 1,
		Period: request.Period{
			From:     from,
			To:       to,
			Timezone: time.UTC,
		},
		Dimensions: []dimensions.Dimension{
			dimensions.Path{},
		},
		Metrics: []metrics.Metric{
			metrics.PageViews{},
		},
		Filter: []request.Filter{
			{
				Dimension: dimensions.Path{},
				Values:    []any{"/"},
			},
		},
	}
	assert.Empty(t, req.Validate())

	// tables
	r := q.Run(req)
	assert.Empty(t, r.Meta.Errors)
	assert.Equal(t, pkg.TablePageViews, q.primaryTable)
	assert.Len(t, q.primaryFilter, 1)
	assert.Empty(t, q.subqueryFilter)

	// query
	query, args := q.buildQuery(req)
	assert.NotEmpty(t, query)
	assert.Len(t, args, 4)

	// result
	assert.Len(t, r.Results, 1)
	assert.Len(t, r.Results[0].DimensionValues, 1)
	assert.Len(t, r.Results[0].MetricValues, 1)
	assert.Equal(t, "/", r.Results[0].DimensionValues[0])
	assert.Equal(t, uint64(5), r.Results[0].MetricValues[0])
}

func TestQueryEventsFiltered(t *testing.T) {
	loadTestData(t, []string{
		"scenario",
		"simple bounced + event (non-interactive)",
		"simple",
		"three page views + event",
		"referrer reset",
	})
	q, from, to := newQuery()
	req := request.Request{
		SiteID: 1,
		Period: request.Period{
			From:     from,
			To:       to,
			Timezone: time.UTC,
		},
		Dimensions: []dimensions.Dimension{
			dimensions.EntryPath{},
		},
		Metrics: []metrics.Metric{
			metrics.Entries{},
			metrics.Exits{},
			metrics.Visitors{},
			metrics.EntryRate{},
			metrics.ExitRate{},
			metrics.AvgTimeOnPage{},
		},
		Filter: []request.Filter{
			{
				Dimension: dimensions.EntryPath{},
				Values:    []any{"/"},
			},
			{
				Dimension: dimensions.Event{},
				Values:    []any{"Contact Button"},
			},
		},
	}
	assert.Empty(t, req.Validate())

	// tables
	r := q.Run(req)
	assert.Empty(t, r.Meta.Errors)
	assert.Equal(t, pkg.TableSessions, q.primaryTable)
	assert.Len(t, q.primaryFilter, 1)
	assert.Len(t, q.subqueryFilter, 1)

	// query
	query, args := q.buildQuery(req)
	assert.NotEmpty(t, query)
	assert.Len(t, args, 21)
	assert.Equal(t, uint64(1), args[0])
	assert.Equal(t, "2026-01-01", args[1])
	assert.Equal(t, "2026-01-31", args[2])
	assert.Equal(t, uint64(1), args[3])
	assert.Equal(t, "2026-01-01", args[4])
	assert.Equal(t, "2026-01-31", args[5])
	assert.Equal(t, "Contact Button", args[6])
	assert.Equal(t, uint64(1), args[7])
	assert.Equal(t, "2026-01-01", args[8])
	assert.Equal(t, "2026-01-31", args[9])
	assert.Equal(t, uint64(1), args[10])
	assert.Equal(t, "2026-01-01", args[11])
	assert.Equal(t, "2026-01-31", args[12])
	assert.Equal(t, uint64(1), args[13])
	assert.Equal(t, "2026-01-01", args[14])
	assert.Equal(t, "2026-01-31", args[15])
	assert.Equal(t, "/", args[16])
	assert.Equal(t, uint64(1), args[17])
	assert.Equal(t, "2026-01-01", args[18])
	assert.Equal(t, "2026-01-31", args[19])
	assert.Equal(t, "Contact Button", args[20])

	// result
	assert.Len(t, r.Results, 1)
	assert.Len(t, r.Results[0].DimensionValues, 1)
	assert.Len(t, r.Results[0].MetricValues, 6)
	assert.Equal(t, "/", r.Results[0].DimensionValues[0])
	assert.Equal(t, uint64(2), r.Results[0].MetricValues[0])
	assert.Equal(t, uint64(2), r.Results[0].MetricValues[1])
	assert.Equal(t, uint64(2), r.Results[0].MetricValues[2])
	assert.InDelta(t, 0.4, r.Results[0].MetricValues[3], 0.001)
	assert.InDelta(t, 0.4, r.Results[0].MetricValues[4], 0.001)
	assert.InDelta(t, 0, r.Results[0].MetricValues[5], 0.001)
}

func TestQueryDimensionOnly(t *testing.T) {
	loadTestData(t, []string{
		"scenario",
		"simple bounced + event (non-interactive)",
		"simple",
		"three page views + event",
		"referrer reset",
	})
	q, from, to := newQuery()
	req := request.Request{
		SiteID: 1,
		Period: request.Period{
			From:     from,
			To:       to,
			Timezone: time.UTC,
		},
		Dimensions: []dimensions.Dimension{
			dimensions.Referrer{},
		},
		Filter: []request.Filter{
			{
				Operator:  request.OperatorContains,
				Dimension: dimensions.Referrer{},
				Values:    []any{"go"},
			},
		},
		OrderBy: []request.OrderBy{
			{
				Dimension: dimensions.Referrer{},
				Direction: request.DirectionASC,
			},
		},
	}
	assert.Empty(t, req.Validate())

	// tables
	r := q.Run(req)
	assert.Empty(t, r.Meta.Errors)
	assert.Equal(t, pkg.TableSessions, q.primaryTable)
	assert.Len(t, q.primaryFilter, 1)
	assert.Len(t, q.subqueryFilter, 0)

	// query
	query, args := q.buildQuery(req)
	assert.NotEmpty(t, query)
	assert.Len(t, args, 4)
	assert.Equal(t, uint64(1), args[0])
	assert.Equal(t, "2026-01-01", args[1])
	assert.Equal(t, "2026-01-31", args[2])
	assert.Equal(t, "go", args[3])

	// result
	assert.Len(t, r.Results, 2)
	assert.Len(t, r.Results[0].DimensionValues, 1)
	assert.Len(t, r.Results[0].MetricValues, 0)
	assert.Equal(t, "https://duckduckgo.com", r.Results[0].DimensionValues[0])
	assert.Equal(t, "https://google.com", r.Results[1].DimensionValues[0])
}

func TestQueryTime(t *testing.T) {
	loadTestData(t, []string{
		"scenario",
		"simple bounced + event (non-interactive)",
		"simple",
		"three page views + event",
		"referrer reset",
	})
	q, _, _ := newQuery()
	from := time.Date(2026, time.January, 2, 9, 0, 0, 0, time.UTC)
	to := time.Date(2026, time.January, 2, 9, 30, 0, 0, time.UTC)
	req := request.Request{
		SiteID: 1,
		Period: request.Period{
			From:        from,
			To:          to,
			Timezone:    time.UTC,
			IncludeTime: true,
		},
		Metrics: []metrics.Metric{
			metrics.Visitors{},
		},
	}
	assert.Empty(t, req.Validate())

	// tables
	r := q.Run(req)
	assert.Empty(t, r.Meta.Errors)
	assert.Equal(t, pkg.TableSessions, q.primaryTable)
	assert.Empty(t, q.primaryFilter)
	assert.Empty(t, q.subqueryFilter)

	// query
	query, args := q.buildQuery(req)
	assert.NotEmpty(t, query)
	assert.Len(t, args, 3)
	assert.Equal(t, uint64(1), args[0])
	assert.Equal(t, "2026-01-02 09:00:00", args[1])
	assert.Equal(t, "2026-01-02 09:30:00", args[2])

	// result
	assert.Len(t, r.Results, 1)
	assert.Equal(t, uint64(1), r.Results[0].MetricValues[0])
}

func TestQueryLimit(t *testing.T) {
	loadTestData(t, []string{
		"scenario",
		"simple bounced + event (non-interactive)",
		"simple",
		"three page views + event",
		"referrer reset",
	})
	q, from, to := newQuery()
	req := request.Request{
		SiteID: 1,
		Period: request.Period{
			From:     from,
			To:       to,
			Timezone: time.UTC,
		},
		Dimensions: []dimensions.Dimension{
			dimensions.Day{},
		},
		Metrics: []metrics.Metric{
			metrics.Visitors{},
			metrics.Bounces{},
			metrics.BounceRate{},
		},
		Pagination: &request.Pagination{
			Limit: 1,
		},
	}
	assert.Empty(t, req.Validate())

	// tables
	r := q.Run(req)
	assert.Empty(t, r.Meta.Errors)
	assert.Equal(t, pkg.TableSessions, q.primaryTable)
	assert.Empty(t, q.primaryFilter)
	assert.Empty(t, q.subqueryFilter)

	// query
	query, args := q.buildQuery(req)
	assert.NotEmpty(t, query)
	assert.Len(t, args, 3)
	assert.Equal(t, uint64(1), args[0])
	assert.Equal(t, "2026-01-01", args[1])
	assert.Equal(t, "2026-01-31", args[2])

	// result
	assert.Len(t, r.Results, 1)
	assert.Equal(t, from, r.Results[0].DimensionValues[0])
	assert.Equal(t, uint64(2), r.Results[0].MetricValues[0])
	assert.Equal(t, uint64(1), r.Results[0].MetricValues[1])
	assert.Equal(t, 0.5, r.Results[0].MetricValues[2])
}

func TestQueryOffsetLimit(t *testing.T) {
	loadTestData(t, []string{
		"scenario",
		"simple bounced + event (non-interactive)",
		"simple",
		"three page views + event",
		"referrer reset",
	})
	q, from, to := newQuery()
	req := request.Request{
		SiteID: 1,
		Period: request.Period{
			From:     from,
			To:       to,
			Timezone: time.UTC,
		},
		Dimensions: []dimensions.Dimension{
			dimensions.Day{},
		},
		Metrics: []metrics.Metric{
			metrics.Visitors{},
			metrics.Bounces{},
			metrics.BounceRate{},
		},
		Pagination: &request.Pagination{
			Offset: 1,
			Limit:  1,
		},
	}
	assert.Empty(t, req.Validate())

	// tables
	r := q.Run(req)
	assert.Empty(t, r.Meta.Errors)
	assert.Equal(t, pkg.TableSessions, q.primaryTable)
	assert.Empty(t, q.primaryFilter)
	assert.Empty(t, q.subqueryFilter)

	// query
	query, args := q.buildQuery(req)
	assert.NotEmpty(t, query)
	assert.Len(t, args, 3)
	assert.Equal(t, uint64(1), args[0])
	assert.Equal(t, "2026-01-01", args[1])
	assert.Equal(t, "2026-01-31", args[2])

	// result
	assert.Len(t, r.Results, 1)
	assert.Equal(t, from.Add(time.Hour*24), r.Results[0].DimensionValues[0])
	assert.Equal(t, uint64(2), r.Results[0].MetricValues[0])
	assert.Equal(t, uint64(2), r.Results[0].MetricValues[1])
	assert.InDelta(t, 0.6666, r.Results[0].MetricValues[2], 0.001)
}

func TestQueryEventList(t *testing.T) {
	loadTestData(t, []string{
		"simple bounced + event (non-interactive)",
		"three page views + event",
		"referrer reset",
	})
	q, from, to := newQuery()
	req := request.Request{
		SiteID: 1,
		Period: request.Period{
			From:     from,
			To:       to,
			Timezone: time.UTC,
		},
		Dimensions: []dimensions.Dimension{
			dimensions.Event{},
			dimensions.EventMeta{},
		},
		Metrics: []metrics.Metric{
			metrics.Visitors{},
			metrics.Events{},
		},
		OrderBy: []request.OrderBy{
			{
				Metric: metrics.Events{},
			},
			{
				Dimension: dimensions.Event{},
				Direction: request.DirectionASC,
			},
		},
	}
	assert.Empty(t, req.Validate())

	// tables
	r := q.Run(req)
	assert.Empty(t, r.Meta.Errors)
	assert.Equal(t, pkg.TableEvents, q.primaryTable)
	assert.Empty(t, q.primaryFilter)
	assert.Empty(t, q.subqueryFilter)

	// query
	query, args := q.buildQuery(req)
	assert.NotEmpty(t, query)
	assert.Len(t, args, 3)
	assert.Equal(t, uint64(1), args[0])
	assert.Equal(t, "2026-01-01", args[1])
	assert.Equal(t, "2026-01-31", args[2])

	// result dimensions and metrics
	assert.Len(t, r.Results, 3)
	assert.Len(t, r.Results[0].DimensionValues, 2)
	assert.Len(t, r.Results[0].MetricValues, 2)
	assert.Len(t, r.Results[1].DimensionValues, 2)
	assert.Len(t, r.Results[1].MetricValues, 2)

	// result row 0
	assert.Equal(t, uint64(1), r.Results[0].MetricValues[0])
	assert.Equal(t, uint64(1), r.Results[0].MetricValues[1])
	assert.Equal(t, "Contact Button", r.Results[0].DimensionValues[0])
	assert.Equal(t, `{"label":"Get in touch","position":"text","price":67.9}`, r.Results[0].DimensionValues[1])

	// result row 1
	assert.Equal(t, uint64(1), r.Results[1].MetricValues[0])
	assert.Equal(t, uint64(1), r.Results[1].MetricValues[1])
	assert.Equal(t, "Contact Button", r.Results[1].DimensionValues[0])
	assert.Equal(t, `{"ab-test":[2,5],"position":"hero","price":99.54}`, r.Results[1].DimensionValues[1])

	// result row 2
	assert.Equal(t, uint64(1), r.Results[2].MetricValues[0])
	assert.Equal(t, uint64(1), r.Results[2].MetricValues[1])
	assert.Equal(t, "Contact Button", r.Results[2].DimensionValues[0])
	assert.Equal(t, `{"label":"Get in touch","position":"text","price":24.99}`, r.Results[2].DimensionValues[1])
}

func TestQueryEventListMetaDataKeys(t *testing.T) {
	loadTestData(t, []string{
		"simple bounced + event (non-interactive)",
		"three page views + event",
		"referrer reset",
	})
	q, from, to := newQuery()
	req := request.Request{
		SiteID: 1,
		Period: request.Period{
			From:     from,
			To:       to,
			Timezone: time.UTC,
		},
		Dimensions: []dimensions.Dimension{
			dimensions.Event{},
			dimensions.EventMetaKey{},
			dimensions.EventMeta{
				Path:     "price",
				Type:     dimensions.EventMetaTypeFloat,
				Function: dimensions.EventMetaFunctionAvg,
			},
		},
		Metrics: []metrics.Metric{
			metrics.Events{},
			metrics.Visitors{},
			metrics.PageViews{},
			metrics.CR{},
		},
		OrderBy: []request.OrderBy{
			{Metric: metrics.Visitors{}, Direction: request.DirectionDESC},
			{Metric: metrics.Events{}, Direction: request.DirectionDESC},
		},
	}
	assert.Empty(t, req.Validate())

	// tables
	r := q.Run(req)
	assert.Empty(t, r.Meta.Errors)
	assert.Equal(t, pkg.TableEvents, q.primaryTable)
	assert.Empty(t, q.primaryFilter)
	assert.Empty(t, q.subqueryFilter)

	// query
	query, args := q.buildQuery(req)
	assert.NotEmpty(t, query)
	assert.Len(t, args, 6)
	assert.Equal(t, uint64(1), args[0])
	assert.Equal(t, "2026-01-01", args[1])
	assert.Equal(t, "2026-01-31", args[2])
	assert.Equal(t, uint64(1), args[3])
	assert.Equal(t, "2026-01-01", args[4])
	assert.Equal(t, "2026-01-31", args[5])

	// result dimensions and metrics
	assert.Len(t, r.Results, 2)
	assert.Len(t, r.Results[0].DimensionValues, 3)
	assert.Len(t, r.Results[0].MetricValues, 4)
	assert.Len(t, r.Results[1].DimensionValues, 3)
	assert.Len(t, r.Results[1].MetricValues, 4)

	// result row 0
	assert.Equal(t, uint64(2), r.Results[0].MetricValues[0])
	assert.Equal(t, uint64(2), r.Results[0].MetricValues[1])
	assert.Equal(t, uint64(2), r.Results[0].MetricValues[2])
	assert.InDelta(t, 0.6666, r.Results[0].MetricValues[3], 0.0001)
	assert.Equal(t, "Contact Button", r.Results[0].DimensionValues[0])
	assert.Equal(t, []string{"label", "position", "price"}, r.Results[0].DimensionValues[1])
	assert.InDelta(t, 46.445, r.Results[0].DimensionValues[2].(float64), 0.01)

	// result row 1
	assert.Equal(t, uint64(1), r.Results[1].MetricValues[0])
	assert.Equal(t, uint64(1), r.Results[1].MetricValues[1])
	assert.Equal(t, uint64(1), r.Results[1].MetricValues[2])
	assert.InDelta(t, 0.3333, r.Results[1].MetricValues[3], 0.0001)
	assert.Equal(t, "Contact Button", r.Results[1].DimensionValues[0])
	assert.Equal(t, []string{"ab-test", "position", "price"}, r.Results[1].DimensionValues[1])
	assert.InDelta(t, 99.54, r.Results[1].DimensionValues[2].(float64), 0.01)
}

func TestQueryEventListMetaDataValues(t *testing.T) {
	loadTestData(t, []string{
		"simple bounced + event (non-interactive)",
		"three page views + event",
		"referrer reset",
	})
	q, from, to := newQuery()
	req := request.Request{
		SiteID: 1,
		Period: request.Period{
			From:     from,
			To:       to,
			Timezone: time.UTC,
		},
		Dimensions: []dimensions.Dimension{
			dimensions.EventMetaValue{
				Path: "position",
			},
		},
		Filter: []request.Filter{
			{
				Dimension: dimensions.EventMetaKey{},
				Values:    []any{"position"},
			},
		},
		OrderBy: []request.OrderBy{
			{
				Dimension: dimensions.EventMetaValue{
					Path: "position",
				}, Direction: request.DirectionASC,
			},
		},
	}
	assert.Empty(t, req.Validate())

	// tables
	r := q.Run(req)
	assert.Empty(t, r.Meta.Errors)
	assert.Equal(t, pkg.TableEvents, q.primaryTable)
	assert.Len(t, q.primaryFilter, 1)
	assert.Empty(t, q.subqueryFilter)

	// query
	query, args := q.buildQuery(req)
	assert.NotEmpty(t, query)
	assert.Len(t, args, 3)
	assert.Equal(t, uint64(1), args[0])
	assert.Equal(t, "2026-01-01", args[1])
	assert.Equal(t, "2026-01-31", args[2])

	// result dimensions and metrics
	assert.Len(t, r.Results, 2)
	assert.Equal(t, "hero", r.Results[0].DimensionValues[0])
	assert.Equal(t, "text", r.Results[1].DimensionValues[0])
}

func TestQueryEventListMetaDataKeysAny(t *testing.T) {
	loadTestData(t, []string{
		"simple bounced + event (non-interactive)",
		"three page views + event",
		"referrer reset",
	})
	q, from, to := newQuery()
	req := request.Request{
		SiteID: 1,
		Period: request.Period{
			From:     from,
			To:       to,
			Timezone: time.UTC,
		},
		Dimensions: []dimensions.Dimension{
			dimensions.Event{},
			dimensions.EventMetaKey{
				Any: true,
			},
			dimensions.EventMeta{
				Path:     "price",
				Type:     dimensions.EventMetaTypeFloat,
				Function: dimensions.EventMetaFunctionAvg,
			},
		},
		Metrics: []metrics.Metric{
			metrics.Events{},
			metrics.Visitors{},
			metrics.PageViews{},
			metrics.CR{},
		},
		OrderBy: []request.OrderBy{
			{Metric: metrics.Visitors{}, Direction: request.DirectionDESC},
			{Metric: metrics.Events{}, Direction: request.DirectionDESC},
		},
	}
	assert.Empty(t, req.Validate())

	// tables
	r := q.Run(req)
	assert.Empty(t, r.Meta.Errors)
	assert.Equal(t, pkg.TableEvents, q.primaryTable)
	assert.Empty(t, q.primaryFilter)
	assert.Empty(t, q.subqueryFilter)

	// query
	query, args := q.buildQuery(req)
	assert.NotEmpty(t, query)
	assert.Len(t, args, 6)
	assert.Equal(t, uint64(1), args[0])
	assert.Equal(t, "2026-01-01", args[1])
	assert.Equal(t, "2026-01-31", args[2])
	assert.Equal(t, uint64(1), args[3])
	assert.Equal(t, "2026-01-01", args[4])
	assert.Equal(t, "2026-01-31", args[5])

	// result dimensions and metrics
	assert.Len(t, r.Results, 1)
	assert.Len(t, r.Results[0].DimensionValues, 3)
	assert.Len(t, r.Results[0].MetricValues, 4)

	// result row
	assert.Equal(t, uint64(3), r.Results[0].MetricValues[0])
	assert.Equal(t, uint64(3), r.Results[0].MetricValues[1])
	assert.Equal(t, uint64(3), r.Results[0].MetricValues[2])
	assert.Equal(t, float64(1), r.Results[0].MetricValues[3])
	assert.Equal(t, "Contact Button", r.Results[0].DimensionValues[0])
	assert.Equal(t, []string{"ab-test", "label", "position", "price"}, r.Results[0].DimensionValues[1])
	assert.InDelta(t, 64.143, r.Results[0].DimensionValues[2].(float64), 0.01)
}

func TestQueryEventListMetaDataKeysAnyNoDuplicates(t *testing.T) {
	// the same event is sent with different metadata keys and must not be listed multiple times
	loadTestData(t, []string{
		"simple bounced + event (non-interactive)",
		"three page views + event",
		"referrer reset",
	})
	q, from, to := newQuery()
	req := request.Request{
		SiteID: 1,
		Period: request.Period{
			From:     from,
			To:       to,
			Timezone: time.UTC,
		},
		Dimensions: []dimensions.Dimension{
			dimensions.Event{},
			dimensions.EventMetaKey{Any: true},
		},
		Metrics: []metrics.Metric{
			metrics.Events{},
			metrics.Visitors{},
		},
		OrderBy: []request.OrderBy{
			{Metric: metrics.Visitors{}, Direction: request.DirectionDESC},
		},
	}
	assert.Empty(t, req.Validate())
	r := q.Run(req)
	assert.Empty(t, r.Meta.Errors)
	assert.Len(t, r.Results, 1)
	assert.Equal(t, "Contact Button", r.Results[0].DimensionValues[0])
	assert.Equal(t, []string{"ab-test", "label", "position", "price"}, r.Results[0].DimensionValues[1])
	assert.Equal(t, uint64(3), r.Results[0].MetricValues[0])
	assert.Equal(t, uint64(3), r.Results[0].MetricValues[1])
}

func TestQueryEventMetaDataFilterKey(t *testing.T) {
	loadTestData(t, []string{
		"simple bounced + event (non-interactive)",
		"three page views + event",
		"referrer reset",
	})
	q, from, to := newQuery()
	req := request.Request{
		SiteID: 1,
		Period: request.Period{
			From:     from,
			To:       to,
			Timezone: time.UTC,
		},
		Dimensions: []dimensions.Dimension{
			dimensions.Event{},
			dimensions.EventMeta{},
		},
		Metrics: []metrics.Metric{
			metrics.Visitors{},
			metrics.CR{},
			metrics.Events{},
		},
		Filter: []request.Filter{
			{
				Dimension: dimensions.Event{},
				Values:    []any{"Contact Button"},
			},
			{
				Dimension: dimensions.EventMetaKey{},
				Values:    []any{"ab-test.0"},
			},
		},
	}
	assert.Empty(t, req.Validate())

	// tables
	r := q.Run(req)
	assert.Empty(t, r.Meta.Errors)
	assert.Equal(t, pkg.TableEvents, q.primaryTable)
	assert.Len(t, q.primaryFilter, 2)
	assert.Equal(t, []any{"Contact Button"}, q.primaryFilter[0].filter.Values)
	assert.Equal(t, []any{"ab-test.0"}, q.primaryFilter[1].filter.Values)
	assert.Empty(t, q.subqueryFilter)

	// query
	query, args := q.buildQuery(req)
	assert.NotEmpty(t, query)
	assert.Len(t, args, 7)
	assert.Equal(t, uint64(1), args[0])
	assert.Equal(t, "2026-01-01", args[1])
	assert.Equal(t, "2026-01-31", args[2])
	assert.Equal(t, uint64(1), args[3])
	assert.Equal(t, "2026-01-01", args[4])
	assert.Equal(t, "2026-01-31", args[5])
	assert.Equal(t, "Contact Button", args[6])

	// result dimensions and metrics
	assert.Len(t, r.Results, 1)
	assert.Len(t, r.Results[0].DimensionValues, 2)
	assert.Len(t, r.Results[0].MetricValues, 3)

	// result row
	assert.Equal(t, uint64(1), r.Results[0].MetricValues[0])
	assert.InDelta(t, 0.3333, r.Results[0].MetricValues[1], 0.001)
	assert.Equal(t, uint64(1), r.Results[0].MetricValues[2])
	assert.Equal(t, "Contact Button", r.Results[0].DimensionValues[0])
	assert.Equal(t, `{"ab-test":[2,5],"position":"hero","price":99.54}`, r.Results[0].DimensionValues[1])
}

func TestQueryEventMetaDataFilterValue(t *testing.T) {
	loadTestData(t, []string{
		"simple bounced + event (non-interactive)",
		"three page views + event",
		"referrer reset",
	})
	q, from, to := newQuery()
	req := request.Request{
		SiteID: 1,
		Period: request.Period{
			From:     from,
			To:       to,
			Timezone: time.UTC,
		},
		Dimensions: []dimensions.Dimension{
			dimensions.Event{},
		},
		Metrics: []metrics.Metric{
			metrics.Visitors{},
		},
		Filter: []request.Filter{
			{
				Dimension: dimensions.EventMeta{
					Path: "position",
				},
				Values: []any{"hero"},
			},
			{
				Operator: request.OperatorIsNot,
				Dimension: dimensions.EventMeta{
					Path: "ab-test.0",
				},
				Values: []any{1},
			},
		},
	}
	assert.Empty(t, req.Validate())

	// tables
	r := q.Run(req)
	assert.Empty(t, r.Meta.Errors)
	assert.Equal(t, pkg.TableEvents, q.primaryTable)
	assert.Len(t, q.primaryFilter, 2)
	assert.Equal(t, []any{"hero"}, q.primaryFilter[0].filter.Values)
	assert.Equal(t, []any{1}, q.primaryFilter[1].filter.Values)
	assert.Empty(t, q.subqueryFilter)

	// query
	query, args := q.buildQuery(req)
	assert.NotEmpty(t, query)
	assert.Len(t, args, 5)
	assert.Equal(t, uint64(1), args[0])
	assert.Equal(t, "2026-01-01", args[1])
	assert.Equal(t, "2026-01-31", args[2])
	assert.Equal(t, "hero", args[3])
	assert.Equal(t, "1", args[4])

	// result dimensions and metrics
	assert.Len(t, r.Results, 1)
	assert.Len(t, r.Results[0].DimensionValues, 1)
	assert.Len(t, r.Results[0].MetricValues, 1)

	// result row
	assert.Equal(t, uint64(1), r.Results[0].MetricValues[0])
	assert.Equal(t, "Contact Button", r.Results[0].DimensionValues[0])
}

func TestQueryEventMetaDataFunction(t *testing.T) {
	loadTestData(t, []string{
		"simple bounced + event (non-interactive)",
		"three page views + event",
		"referrer reset",
	})
	q, from, to := newQuery()
	req := request.Request{
		SiteID: 1,
		Period: request.Period{
			From:     from,
			To:       to,
			Timezone: time.UTC,
		},
		Dimensions: []dimensions.Dimension{
			dimensions.EventMeta{
				Path:       "price",
				Type:       dimensions.EventMetaTypeFloat,
				ColumnName: "event_meta_price",
				Function:   dimensions.EventMetaFunctionSum,
			},
		},
	}
	assert.Empty(t, req.Validate())

	// tables
	r := q.Run(req)
	assert.Empty(t, r.Meta.Errors)
	assert.Equal(t, pkg.TableEvents, q.primaryTable)
	assert.Empty(t, q.primaryFilter)
	assert.Empty(t, q.subqueryFilter)

	// query
	query, args := q.buildQuery(req)
	assert.NotEmpty(t, query)
	assert.Len(t, args, 3)
	assert.Equal(t, uint64(1), args[0])
	assert.Equal(t, "2026-01-01", args[1])
	assert.Equal(t, "2026-01-31", args[2])

	// result dimensions and metrics
	assert.Len(t, r.Results, 1)
	assert.Len(t, r.Results[0].DimensionValues, 1)
	assert.Empty(t, r.Results[0].MetricValues)

	// result row
	assert.Equal(t, 192.43, r.Results[0].DimensionValues[0])
}

func TestQueryEventMetaDataFunctionFiltered(t *testing.T) {
	loadTestData(t, []string{
		"simple bounced + event (non-interactive)",
		"three page views + event",
		"referrer reset",
	})
	q, from, to := newQuery()
	req := request.Request{
		SiteID: 1,
		Period: request.Period{
			From:     from,
			To:       to,
			Timezone: time.UTC,
		},
		Dimensions: []dimensions.Dimension{
			dimensions.EventMeta{
				Path:       "price",
				Type:       dimensions.EventMetaTypeInt,
				ColumnName: "event_meta_price_sum",
				Function:   dimensions.EventMetaFunctionSum,
			},
			dimensions.EventMeta{
				Path:       "price",
				Type:       dimensions.EventMetaTypeFloat,
				ColumnName: "event_meta_price_avg",
				Function:   dimensions.EventMetaFunctionAvg,
			},
		},
		Metrics: []metrics.Metric{
			metrics.Visitors{},
			metrics.PageViews{},
			metrics.CR{},
		},
		Filter: []request.Filter{
			{
				Dimension: dimensions.Event{},
				Values:    []any{"Contact Button"},
			},
			{
				Operator:  request.OperatorMatches,
				Dimension: dimensions.Path{},
				Values:    []any{"^\\/.*$"},
			},
			{
				Dimension: dimensions.Referrer{},
				Values:    []any{"https://duckduckgo.com"},
			},
		},
		OrderBy: []request.OrderBy{
			{Metric: metrics.Visitors{}, Direction: request.DirectionDESC},
		},
	}
	assert.Empty(t, req.Validate())

	// tables
	r := q.Run(req)
	assert.Empty(t, r.Meta.Errors)
	assert.Equal(t, pkg.TableEvents, q.primaryTable)
	assert.Len(t, q.primaryFilter, 3)
	assert.Empty(t, q.subqueryFilter)

	// query
	query, args := q.buildQuery(req)
	assert.NotEmpty(t, query)
	assert.Len(t, args, 9)
	assert.Equal(t, uint64(1), args[0])
	assert.Equal(t, "2026-01-01", args[1])
	assert.Equal(t, "2026-01-31", args[2])
	assert.Equal(t, uint64(1), args[3])
	assert.Equal(t, "2026-01-01", args[4])
	assert.Equal(t, "2026-01-31", args[5])
	assert.Equal(t, "Contact Button", args[6])
	assert.Equal(t, "^\\/.*$", args[7])
	assert.Equal(t, "https://duckduckgo.com", args[8])

	// result dimensions and metrics
	assert.Len(t, r.Results, 1)
	assert.Len(t, r.Results[0].DimensionValues, 2)
	assert.Len(t, r.Results[0].MetricValues, 3)

	// result row
	assert.Equal(t, int64(99), r.Results[0].DimensionValues[0])
	assert.Equal(t, 99.54, r.Results[0].DimensionValues[1])
	assert.Equal(t, uint64(1), r.Results[0].MetricValues[0])
	assert.Equal(t, uint64(1), r.Results[0].MetricValues[1])
	assert.InDelta(t, 0.3333, r.Results[0].MetricValues[2], 0.001)
}

func TestQueryEventMetaDataCastTypeFloat(t *testing.T) {
	loadTestData(t, []string{
		"simple bounced + event (non-interactive)",
		"three page views + event",
		"referrer reset",
	})
	q, from, to := newQuery()
	req := request.Request{
		SiteID: 1,
		Period: request.Period{
			From:     from,
			To:       to,
			Timezone: time.UTC,
		},
		Dimensions: []dimensions.Dimension{
			dimensions.EventMeta{
				Path: "price",
				Type: dimensions.EventMetaTypeFloat,
			},
		},
		OrderBy: []request.OrderBy{
			{
				Dimension: dimensions.EventMeta{
					Type: dimensions.EventMetaTypeFloat,
				},
				Direction: request.DirectionDESC,
			},
		},
	}
	assert.Empty(t, req.Validate())

	// tables
	r := q.Run(req)
	assert.Empty(t, r.Meta.Errors)
	assert.Equal(t, pkg.TableEvents, q.primaryTable)
	assert.Empty(t, q.primaryFilter)
	assert.Empty(t, q.subqueryFilter)

	// query
	query, args := q.buildQuery(req)
	assert.NotEmpty(t, query)
	assert.Len(t, args, 3)
	assert.Equal(t, uint64(1), args[0])
	assert.Equal(t, "2026-01-01", args[1])
	assert.Equal(t, "2026-01-31", args[2])

	// result dimensions and metrics
	assert.Len(t, r.Results, 3)
	assert.Len(t, r.Results[0].DimensionValues, 1)
	assert.Empty(t, r.Results[0].MetricValues)

	// result rows
	assert.Equal(t, 99.54, r.Results[0].DimensionValues[0])
	assert.Equal(t, 67.9, r.Results[1].DimensionValues[0])
	assert.Equal(t, 24.99, r.Results[2].DimensionValues[0])
}

func TestQueryEventMetaDataCastTypeInt(t *testing.T) {
	loadTestData(t, []string{
		"simple bounced + event (non-interactive)",
		"three page views + event",
		"referrer reset",
	})
	q, from, to := newQuery()
	req := request.Request{
		SiteID: 1,
		Period: request.Period{
			From:     from,
			To:       to,
			Timezone: time.UTC,
		},
		Dimensions: []dimensions.Dimension{
			dimensions.EventMeta{
				Path: "price",
				Type: dimensions.EventMetaTypeInt,
			},
		},
		OrderBy: []request.OrderBy{
			{
				Dimension: dimensions.EventMeta{
					Type: dimensions.EventMetaTypeInt,
				},
				Direction: request.DirectionDESC,
			},
		},
	}
	assert.Empty(t, req.Validate())

	// tables
	r := q.Run(req)
	assert.Empty(t, r.Meta.Errors)
	assert.Equal(t, pkg.TableEvents, q.primaryTable)
	assert.Empty(t, q.primaryFilter)
	assert.Empty(t, q.subqueryFilter)

	// query
	query, args := q.buildQuery(req)
	assert.NotEmpty(t, query)
	assert.Len(t, args, 3)
	assert.Equal(t, uint64(1), args[0])
	assert.Equal(t, "2026-01-01", args[1])
	assert.Equal(t, "2026-01-31", args[2])

	// result dimensions and metrics
	assert.Len(t, r.Results, 3)
	assert.Len(t, r.Results[0].DimensionValues, 1)
	assert.Empty(t, r.Results[0].MetricValues)

	// result rows
	assert.Equal(t, int64(99), r.Results[0].DimensionValues[0])
	assert.Equal(t, int64(67), r.Results[1].DimensionValues[0])
	assert.Equal(t, int64(24), r.Results[2].DimensionValues[0])
}

func TestQueryEventMetaDataCastTypeInvalid(t *testing.T) {
	loadTestData(t, []string{
		"simple bounced + event (non-interactive)",
		"three page views + event",
		"referrer reset",
	})
	q, from, to := newQuery()
	req := request.Request{
		SiteID: 1,
		Period: request.Period{
			From:     from,
			To:       to,
			Timezone: time.UTC,
		},
		Dimensions: []dimensions.Dimension{
			dimensions.EventMeta{
				Path:     "ab-test", // this is an array
				Type:     dimensions.EventMetaTypeInt,
				Function: dimensions.EventMetaFunctionAvg,
			},
		},
	}
	assert.Empty(t, req.Validate())

	// tables
	r := q.Run(req)
	assert.Empty(t, r.Meta.Errors)
	assert.Equal(t, pkg.TableEvents, q.primaryTable)
	assert.Empty(t, q.primaryFilter)
	assert.Empty(t, q.subqueryFilter)

	// query
	query, args := q.buildQuery(req)
	assert.NotEmpty(t, query)
	assert.Len(t, args, 3)
	assert.Equal(t, uint64(1), args[0])
	assert.Equal(t, "2026-01-01", args[1])
	assert.Equal(t, "2026-01-31", args[2])

	// result dimensions and metrics
	assert.Len(t, r.Results, 1)
	assert.Len(t, r.Results[0].DimensionValues, 1)
	assert.Empty(t, r.Results[0].MetricValues)
	assert.Equal(t, int64(0), r.Results[0].DimensionValues[0])
}

func TestQueryEventMetaDataValue(t *testing.T) {
	loadTestData(t, []string{
		"simple bounced + event (non-interactive)",
		"three page views + event",
		"referrer reset",
	})
	q, from, to := newQuery()
	req := request.Request{
		SiteID: 1,
		Period: request.Period{
			From:     from,
			To:       to,
			Timezone: time.UTC,
		},
		Dimensions: []dimensions.Dimension{
			dimensions.Event{},
			dimensions.EventMetaValue{
				Path: "position",
			},
		},
		Metrics: []metrics.Metric{
			metrics.Visitors{},
		},
		Filter: []request.Filter{
			{
				Dimension: dimensions.Event{},
				Values:    []any{"Contact Button"},
			},
			{
				Dimension: dimensions.EventMetaKey{},
				Values:    []any{"position"},
			},
		},
		OrderBy: []request.OrderBy{
			{
				Metric:    metrics.Visitors{},
				Direction: request.DirectionDESC,
			},
		},
	}
	assert.Empty(t, req.Validate())

	// tables
	r := q.Run(req)
	assert.Empty(t, r.Meta.Errors)
	assert.Equal(t, pkg.TableEvents, q.primaryTable)
	assert.Len(t, q.primaryFilter, 2)
	assert.Equal(t, []any{"Contact Button"}, q.primaryFilter[0].filter.Values)
	assert.Equal(t, []any{"position"}, q.primaryFilter[1].filter.Values)
	assert.Empty(t, q.subqueryFilter)

	// query
	query, args := q.buildQuery(req)
	assert.NotEmpty(t, query)
	assert.Len(t, args, 4)
	assert.Equal(t, uint64(1), args[0])
	assert.Equal(t, "2026-01-01", args[1])
	assert.Equal(t, "2026-01-31", args[2])
	assert.Equal(t, "Contact Button", args[3])

	// result dimensions and metrics
	assert.Len(t, r.Results, 2)
	assert.Len(t, r.Results[0].DimensionValues, 2)
	assert.Len(t, r.Results[0].MetricValues, 1)

	// result row 0
	assert.Equal(t, uint64(2), r.Results[0].MetricValues[0])
	assert.Equal(t, "Contact Button", r.Results[0].DimensionValues[0])
	assert.Equal(t, "text", r.Results[0].DimensionValues[1])

	// result row 1
	assert.Equal(t, uint64(1), r.Results[1].MetricValues[0])
	assert.Equal(t, "Contact Button", r.Results[1].DimensionValues[0])
	assert.Equal(t, "hero", r.Results[1].DimensionValues[1])
}

func TestQueryEventMetaDataValueFilter(t *testing.T) {
	loadTestData(t, []string{
		"simple bounced + event (non-interactive)",
		"three page views + event",
		"referrer reset",
	})
	q, from, to := newQuery()
	req := request.Request{
		SiteID: 1,
		Period: request.Period{
			From:     from,
			To:       to,
			Timezone: time.UTC,
		},
		Dimensions: []dimensions.Dimension{
			dimensions.Event{},
		},
		Metrics: []metrics.Metric{
			metrics.Visitors{},
		},
		Filter: []request.Filter{
			{
				Dimension: dimensions.Event{},
				Values:    []any{"Contact Button"},
			},
			{
				Dimension: dimensions.EventMetaValue{
					Path: "position",
				},
				Values: []any{"hero"},
			},
		},
		OrderBy: []request.OrderBy{
			{
				Metric:    metrics.Visitors{},
				Direction: request.DirectionDESC,
			},
		},
	}
	assert.Empty(t, req.Validate())

	// tables
	r := q.Run(req)
	assert.Empty(t, r.Meta.Errors)
	assert.Equal(t, pkg.TableEvents, q.primaryTable)
	assert.Len(t, q.primaryFilter, 2)
	assert.Equal(t, []any{"Contact Button"}, q.primaryFilter[0].filter.Values)
	assert.Equal(t, []any{"hero"}, q.primaryFilter[1].filter.Values)
	assert.Empty(t, q.subqueryFilter)

	// query
	query, args := q.buildQuery(req)
	assert.NotEmpty(t, query)
	assert.Len(t, args, 5)
	assert.Equal(t, uint64(1), args[0])
	assert.Equal(t, "2026-01-01", args[1])
	assert.Equal(t, "2026-01-31", args[2])
	assert.Equal(t, "Contact Button", args[3])
	assert.Equal(t, "hero", args[4])

	// result dimensions and metrics
	assert.Len(t, r.Results, 1)
	assert.Len(t, r.Results[0].DimensionValues, 1)
	assert.Len(t, r.Results[0].MetricValues, 1)

	// result row
	assert.Equal(t, "Contact Button", r.Results[0].DimensionValues[0])
	assert.Equal(t, uint64(1), r.Results[0].MetricValues[0])
}

func TestQueryEventMetaDataTimeSeries(t *testing.T) {
	loadTestData(t, []string{
		"simple bounced + event (non-interactive)",
		"three page views + event",
		"referrer reset",
	})
	q, from, to := newQuery()
	req := request.Request{
		SiteID: 1,
		Period: request.Period{
			From:     from,
			To:       to,
			Timezone: time.UTC,
		},
		Dimensions: []dimensions.Dimension{
			dimensions.Day{},
			dimensions.EventMeta{
				Path:       "price",
				Type:       dimensions.EventMetaTypeFloat,
				ColumnName: "custom_metric_sum",
				Function:   dimensions.EventMetaFunctionSum,
			},
			dimensions.EventMeta{
				Path:       "price",
				Type:       dimensions.EventMetaTypeFloat,
				ColumnName: "custom_metric_avg",
				Function:   dimensions.EventMetaFunctionAvg,
			},
		},
		Filter: []request.Filter{
			{
				Dimension: dimensions.Event{},
				Values:    []any{"Contact Button"},
			},
			{
				Dimension: dimensions.EventMetaValue{
					Path: "position",
				},
				Values: []any{"hero"},
			},
		},
		OrderBy: []request.OrderBy{
			{Dimension: dimensions.Day{}, Direction: request.DirectionASC},
		},
	}
	assert.Empty(t, req.Validate())

	// tables
	r := q.Run(req)
	assert.Empty(t, r.Meta.Errors)
	assert.Equal(t, pkg.TableEvents, q.primaryTable)
	assert.Len(t, q.primaryFilter, 2)
	assert.Empty(t, q.subqueryFilter)

	// query
	query, args := q.buildQuery(req)
	assert.NotEmpty(t, query)
	assert.Len(t, args, 7)
	assert.Equal(t, uint64(1), args[0])
	assert.Equal(t, "2026-01-01", args[1])
	assert.Equal(t, "2026-01-31", args[2])
	assert.Equal(t, "Contact Button", args[3])
	assert.Equal(t, "hero", args[4])
	assert.Equal(t, "2026-01-01 00:00:00", args[5])
	assert.Equal(t, "2026-01-31 00:00:00", args[6])

	// result dimensions and metrics
	assert.Len(t, r.Results, 31)
	assert.Len(t, r.Results[0].DimensionValues, 3)
	assert.Empty(t, r.Results[0].MetricValues)

	// result row 0
	assert.Equal(t, from, r.Results[0].DimensionValues[0])
	assert.Equal(t, 99.54, r.Results[0].DimensionValues[1])
	assert.Equal(t, 99.54, r.Results[0].DimensionValues[2])

	for i := 1; i < len(r.Results); i++ {
		assert.Equal(t, from.Add(time.Hour*24*time.Duration(i)), r.Results[i].DimensionValues[0])
		assert.Equal(t, float64(0), r.Results[i].DimensionValues[1])
		assert.Equal(t, float64(0), r.Results[i].DimensionValues[2])
	}
}

func TestQueryEventMetaDataTimeSeriesWithFillMinute(t *testing.T) {
	loadTestData(t, []string{
		"simple bounced + event (non-interactive)",
		"three page views + event",
		"referrer reset",
	})
	q, from, _ := newQuery()
	tz, err := time.LoadLocation("Europe/Berlin")
	assert.NoError(t, err)
	from = from.In(tz).UTC()
	req := request.Request{
		SiteID: 1,
		Period: request.Period{
			From:     from,
			To:       from,
			Timezone: tz,
		},
		Dimensions: []dimensions.Dimension{
			dimensions.Hour{},
			dimensions.EventMeta{
				Path:       "price",
				Type:       dimensions.EventMetaTypeFloat,
				ColumnName: "custom_metric_sum",
				Function:   dimensions.EventMetaFunctionSum,
			},
		},
		OrderBy: []request.OrderBy{
			{Dimension: dimensions.Hour{}, Direction: request.DirectionASC},
		},
	}
	assert.Empty(t, req.Validate())

	// tables
	r := q.Run(req)
	assert.Empty(t, r.Meta.Errors)
	assert.Equal(t, pkg.TableEvents, q.primaryTable)
	assert.Empty(t, q.primaryFilter)
	assert.Empty(t, q.subqueryFilter)

	// query
	query, args := q.buildQuery(req)
	assert.NotEmpty(t, query)
	assert.Len(t, args, 4)
	assert.Equal(t, uint64(1), args[0])
	assert.Equal(t, "2026-01-01", args[1])
	assert.Equal(t, "2026-01-01 00:00:00", args[2])
	assert.Equal(t, "2026-01-01 00:00:00", args[3])

	// result dimensions and metrics
	assert.Len(t, r.Results, 24)
	assert.Len(t, r.Results[0].DimensionValues, 2)
	assert.Empty(t, r.Results[0].MetricValues)

	// result rows
	for i := range r.Results {
		assert.Equal(t, i, r.Results[i].DimensionValues[0].(time.Time).Hour())

		if i == 9 {
			assert.Equal(t, 99.54, r.Results[i].DimensionValues[1])
		} else {
			assert.Equal(t, float64(0), r.Results[i].DimensionValues[1])
		}
	}
}

func TestQueryEventMetaDataTimeSeriesWithFillHour(t *testing.T) {
	loadTestData(t, []string{
		"simple bounced + event (non-interactive)",
		"three page views + event",
		"referrer reset",
	})
	q, from, _ := newQuery()
	to := from.Add(time.Hour)
	tz, err := time.LoadLocation("Europe/Berlin")
	assert.NoError(t, err)
	req := request.Request{
		SiteID: 1,
		Period: request.Period{
			From:        from,
			To:          to,
			Timezone:    tz,
			IncludeTime: true,
		},
		Dimensions: []dimensions.Dimension{
			dimensions.Minute{},
			dimensions.EventMeta{
				Path:       "price",
				Type:       dimensions.EventMetaTypeFloat,
				ColumnName: "custom_metric_avg",
				Function:   dimensions.EventMetaFunctionAvg,
			},
			dimensions.EventMeta{
				Path:       "price",
				Type:       dimensions.EventMetaTypeFloat,
				ColumnName: "custom_metric_sum",
				Function:   dimensions.EventMetaFunctionSum,
			},
		},
		Filter: []request.Filter{
			{
				Dimension: dimensions.Event{},
				Values:    []any{"Contact Button"},
			},
			{
				Dimension: dimensions.EventMeta{
					Path: "position",
				},
				Values: []any{"text"},
			},
		},
		OrderBy: []request.OrderBy{
			{Dimension: dimensions.Minute{}, Direction: request.DirectionASC},
		},
		Options: &request.Options{
			Sample: 10_000_000,
		},
	}
	assert.Empty(t, req.Validate())

	// tables
	r := q.Run(req)
	assert.Empty(t, r.Meta.Errors)
	assert.Equal(t, pkg.TableEvents, q.primaryTable)
	assert.Len(t, q.primaryFilter, 2)
	assert.Empty(t, q.subqueryFilter)

	// query
	query, args := q.buildQuery(req)
	assert.NotEmpty(t, query)
	assert.Len(t, args, 7)
	assert.Equal(t, uint64(1), args[0])
	assert.Equal(t, "2026-01-01 00:00:00", args[1])
	assert.Equal(t, "2026-01-01 01:00:00", args[2])
	assert.Equal(t, "Contact Button", args[3])
	assert.Equal(t, "text", args[4])
	assert.Equal(t, "2026-01-01 00:00:00", args[5])
	assert.Equal(t, "2026-01-01 01:00:00", args[6])

	// result dimensions and metrics
	assert.Len(t, r.Results, 60)

	// result rows
	for i := range r.Results {
		assert.Len(t, r.Results[i].DimensionValues, 3)
		assert.Empty(t, r.Results[i].MetricValues)
		assert.Equal(t, i, r.Results[i].DimensionValues[0].(time.Time).Minute())
	}
}

func TestQueryEventPath(t *testing.T) {
	loadTestData(t, []string{
		"simple bounced + event (non-interactive)",
		"three page views + event",
		"referrer reset",
	})
	q, from, to := newQuery()
	req := request.Request{
		SiteID: 1,
		Period: request.Period{
			From:     from,
			To:       to,
			Timezone: time.UTC,
		},
		Dimensions: []dimensions.Dimension{
			dimensions.EventPath{},
		},
		Metrics: []metrics.Metric{
			metrics.Visitors{},
			metrics.PageViews{},
			metrics.Sessions{},
			metrics.Bounces{},
			metrics.Events{},
			metrics.RelativeVisitors{},
			metrics.RelativeViews{},
			metrics.BounceRate{},
		},
	}
	assert.Empty(t, req.Validate())

	// tables
	r := q.Run(req)
	assert.Empty(t, r.Meta.Errors)
	assert.Equal(t, pkg.TableEvents, q.primaryTable)
	assert.Empty(t, q.primaryFilter)
	assert.Empty(t, q.subqueryFilter)

	// query
	query, args := q.buildQuery(req)
	assert.NotEmpty(t, query)
	assert.Len(t, args, 9)
	assert.Equal(t, uint64(1), args[0])
	assert.Equal(t, "2026-01-01", args[1])
	assert.Equal(t, "2026-01-31", args[2])
	assert.Equal(t, uint64(1), args[3])
	assert.Equal(t, "2026-01-01", args[4])
	assert.Equal(t, "2026-01-31", args[5])
	assert.Equal(t, uint64(1), args[6])
	assert.Equal(t, "2026-01-01", args[7])
	assert.Equal(t, "2026-01-31", args[8])

	// result dimensions and metrics
	assert.Len(t, r.Results, 2)
	assert.Len(t, r.Results[0].DimensionValues, 1)
	assert.Len(t, r.Results[0].MetricValues, 8)

	// result row 0
	assert.Equal(t, uint64(2), r.Results[0].MetricValues[0])
	assert.Equal(t, uint64(2), r.Results[0].MetricValues[1])
	assert.Equal(t, uint64(2), r.Results[0].MetricValues[2])
	assert.Equal(t, uint64(3), r.Results[0].MetricValues[3])
	assert.Equal(t, uint64(2), r.Results[0].MetricValues[4])
	assert.InDelta(t, 0.6666, r.Results[0].MetricValues[5], 0.001)
	assert.InDelta(t, 0.3333, r.Results[0].MetricValues[6], 0.001)
	assert.Equal(t, float64(1), r.Results[0].MetricValues[7])
	assert.Equal(t, "/", r.Results[0].DimensionValues[0])

	// result row 1
	assert.Equal(t, uint64(1), r.Results[1].MetricValues[0])
	assert.Equal(t, uint64(1), r.Results[1].MetricValues[1])
	assert.Equal(t, uint64(1), r.Results[1].MetricValues[2])
	assert.Equal(t, uint64(0), r.Results[1].MetricValues[3])
	assert.Equal(t, uint64(1), r.Results[1].MetricValues[4])
	assert.InDelta(t, 0.3333, r.Results[1].MetricValues[5], 0.001)
	assert.InDelta(t, 0.1666, r.Results[1].MetricValues[6], 0.001)
	assert.Equal(t, float64(0), r.Results[1].MetricValues[7])
	assert.Equal(t, "/landing", r.Results[1].DimensionValues[0])
}

func TestQueryEventPathTitle(t *testing.T) {
	loadTestData(t, []string{
		"simple bounced + event (non-interactive)",
		"three page views + event",
		"referrer reset",
	})
	q, from, to := newQuery()
	req := request.Request{
		SiteID: 1,
		Period: request.Period{
			From:     from,
			To:       to,
			Timezone: time.UTC,
		},
		Dimensions: []dimensions.Dimension{
			dimensions.EventPath{},
			dimensions.Title{},
		},
		Metrics: []metrics.Metric{
			metrics.Visitors{},
			metrics.Sessions{},
			metrics.PageViews{},
			metrics.Bounces{},
			metrics.RelativeVisitors{},
			metrics.RelativeViews{},
			metrics.BounceRate{},
		},
		Filter: []request.Filter{
			{
				Dimension: dimensions.Path{},
				Operator:  request.OperatorContains,
				Values:    []any{"/"},
			},
		},
		OrderBy: []request.OrderBy{
			{
				Metric:    metrics.Visitors{},
				Direction: request.DirectionDESC,
			},
			{
				Dimension: dimensions.EventPath{},
				Direction: request.DirectionASC,
			},
		},
	}
	assert.Empty(t, req.Validate())
	r := q.Run(req)
	assert.Empty(t, r.Meta.Errors)
	assert.NotEmpty(t, r.Results)

	for _, row := range r.Results {
		assert.Len(t, row.DimensionValues, 2)
		assert.Len(t, row.MetricValues, 7)
	}
}

func TestQueryTagKeysList(t *testing.T) {
	loadTestData(t, []string{
		"simple bounced + event (non-interactive)",
		"simple",
	})
	q, from, to := newQuery()
	req := request.Request{
		SiteID: 1,
		Period: request.Period{
			From:     from,
			To:       to,
			Timezone: time.UTC,
		},
		Dimensions: []dimensions.Dimension{
			dimensions.TagKey{},
		},
		Metrics: []metrics.Metric{
			metrics.Visitors{},
		},
		OrderBy: []request.OrderBy{
			{
				Dimension: dimensions.TagKey{},
				Direction: request.DirectionASC,
			},
		},
	}
	assert.Empty(t, req.Validate())

	// tables
	r := q.Run(req)
	assert.Empty(t, r.Meta.Errors)
	assert.Equal(t, pkg.TablePageViews, q.primaryTable)
	assert.Empty(t, q.primaryFilter)
	assert.Empty(t, q.subqueryFilter)

	// query
	query, args := q.buildQuery(req)
	assert.NotEmpty(t, query)
	assert.Len(t, args, 3)
	assert.Equal(t, uint64(1), args[0])
	assert.Equal(t, "2026-01-01", args[1])
	assert.Equal(t, "2026-01-31", args[2])

	// result dimensions and metrics
	assert.Len(t, r.Results, 2)
	assert.Len(t, r.Results[0].DimensionValues, 1)
	assert.Len(t, r.Results[0].MetricValues, 1)
	assert.Len(t, r.Results[1].DimensionValues, 1)
	assert.Len(t, r.Results[1].MetricValues, 1)

	// result row 0
	assert.Equal(t, uint64(1), r.Results[0].MetricValues[0])
	assert.Equal(t, "ab-test", r.Results[0].DimensionValues[0])

	// result row 1
	assert.Equal(t, uint64(2), r.Results[1].MetricValues[0])
	assert.Equal(t, "author", r.Results[1].DimensionValues[0])
}

func TestQueryTagBreakdown(t *testing.T) {
	loadTestData(t, []string{
		"simple bounced + event (non-interactive)",
		"simple",
	})
	q, from, to := newQuery()
	req := request.Request{
		SiteID: 1,
		Period: request.Period{
			From:     from,
			To:       to,
			Timezone: time.UTC,
		},
		Dimensions: []dimensions.Dimension{
			dimensions.TagValue{
				Key: "author",
			},
		},
		Metrics: []metrics.Metric{
			metrics.Visitors{},
			metrics.PageViews{},
		},
		Filter: []request.Filter{
			{
				Dimension: dimensions.TagKey{},
				Values:    []any{"author"},
			},
		},
		OrderBy: []request.OrderBy{
			{
				Dimension: dimensions.TagValue{
					Key: "author",
				},
				Direction: request.DirectionASC,
			},
		},
	}
	assert.Empty(t, req.Validate())

	// tables
	r := q.Run(req)
	assert.Empty(t, r.Meta.Errors)
	assert.Equal(t, pkg.TablePageViews, q.primaryTable)
	assert.Len(t, q.primaryFilter, 1)
	assert.Empty(t, q.subqueryFilter)
	assert.Equal(t, "author", q.primaryFilter[0].filter.Values[0])

	// query
	query, args := q.buildQuery(req)
	assert.NotEmpty(t, query)
	assert.Len(t, args, 5)
	assert.Equal(t, "author", args[0])
	assert.Equal(t, uint64(1), args[1])
	assert.Equal(t, "2026-01-01", args[2])
	assert.Equal(t, "2026-01-31", args[3])
	assert.Equal(t, "author", args[4])

	// result dimensions and metrics
	assert.Len(t, r.Results, 2)
	assert.Len(t, r.Results[0].DimensionValues, 1)
	assert.Len(t, r.Results[0].MetricValues, 2)
	assert.Len(t, r.Results[1].DimensionValues, 1)
	assert.Len(t, r.Results[1].MetricValues, 2)

	// result row 0
	assert.Equal(t, uint64(1), r.Results[0].MetricValues[0])
	assert.Equal(t, uint64(2), r.Results[0].MetricValues[1])
	assert.Equal(t, "John Doe", r.Results[0].DimensionValues[0])

	// result row 1
	assert.Equal(t, uint64(1), r.Results[1].MetricValues[0])
	assert.Equal(t, uint64(1), r.Results[1].MetricValues[1])
	assert.Equal(t, "Marvin Blum", r.Results[1].DimensionValues[0])
}

func TestQueryTagFilter(t *testing.T) {
	loadTestData(t, []string{
		"simple bounced + event (non-interactive)",
		"simple",
	})
	q, from, to := newQuery()
	req := request.Request{
		SiteID: 1,
		Period: request.Period{
			From:     from,
			To:       to,
			Timezone: time.UTC,
		},
		Dimensions: []dimensions.Dimension{
			dimensions.Channel{},
		},
		Metrics: []metrics.Metric{
			metrics.Visitors{},
			metrics.PageViews{},
		},
		Filter: []request.Filter{
			{
				Dimension: dimensions.TagValue{
					Key: "author",
				},
				Values: []any{"Marvin Blum"},
			},
		},
	}
	assert.Empty(t, req.Validate())

	// tables
	r := q.Run(req)
	assert.Empty(t, r.Meta.Errors)
	assert.Equal(t, pkg.TablePageViews, q.primaryTable)
	assert.Len(t, q.primaryFilter, 1)
	assert.Empty(t, q.subqueryFilter)
	assert.Equal(t, "Marvin Blum", q.primaryFilter[0].filter.Values[0])

	// query
	query, args := q.buildQuery(req)
	assert.NotEmpty(t, query)
	assert.Len(t, args, 5)
	assert.Equal(t, uint64(1), args[0])
	assert.Equal(t, "2026-01-01", args[1])
	assert.Equal(t, "2026-01-31", args[2])
	assert.Equal(t, "author", args[3])
	assert.Equal(t, "Marvin Blum", args[4])

	// result dimensions and metrics
	assert.Len(t, r.Results, 1)
	assert.Len(t, r.Results[0].DimensionValues, 1)
	assert.Len(t, r.Results[0].MetricValues, 2)

	// result row
	assert.Equal(t, uint64(1), r.Results[0].MetricValues[0])
	assert.Equal(t, uint64(1), r.Results[0].MetricValues[1])
	assert.Equal(t, "Organic Search", r.Results[0].DimensionValues[0])
}

func TestQueryPathFilterPageViews(t *testing.T) {
	loadTestData(t, []string{
		"simple",
		"three page views + event",
	})
	q, from, to := newQuery()
	req := request.Request{
		SiteID: 1,
		Period: request.Period{
			From:     from,
			To:       to,
			Timezone: time.UTC,
		},
		Dimensions: []dimensions.Dimension{
			dimensions.Channel{},
		},
		Metrics: []metrics.Metric{
			metrics.Visitors{},
			metrics.PageViews{},
			metrics.Sessions{},
			metrics.Bounces{},
			metrics.BounceRate{},
		},
		Filter: []request.Filter{
			{
				Dimension: dimensions.Path{},
				Values:    []any{"/pricing"},
			},
		},
		OrderBy: []request.OrderBy{
			{Dimension: dimensions.Channel{}, Direction: request.DirectionASC},
		},
	}
	assert.Empty(t, req.Validate())
	r := q.Run(req)
	assert.Empty(t, r.Meta.Errors)
	assert.Equal(t, pkg.TablePageViews, q.primaryTable)
	assert.Equal(t, pkg.TableSessions, q.joinTable)
	assert.Len(t, r.Results, 2)

	// page views must only count the filtered path, not all page views of the session
	assert.Equal(t, "", r.Results[0].DimensionValues[0])
	assert.Equal(t, []any{uint64(1), uint64(1), uint64(1), uint64(0), float64(0)}, r.Results[0].MetricValues)
	assert.Equal(t, "Organic Search", r.Results[1].DimensionValues[0])
	assert.Equal(t, []any{uint64(1), uint64(1), uint64(1), uint64(0), float64(0)}, r.Results[1].MetricValues)
}

func TestQueryTagKeyFilterPath(t *testing.T) {
	loadTestData(t, []string{
		"simple bounced + event (non-interactive)",
		"simple",
		"three page views + event",
		"referrer reset",
	})
	q, from, to := newQuery()
	req := request.Request{
		SiteID: 1,
		Period: request.Period{
			From:     from,
			To:       to,
			Timezone: time.UTC,
		},
		Dimensions: []dimensions.Dimension{
			dimensions.Path{},
		},
		Metrics: []metrics.Metric{
			metrics.Visitors{},
			metrics.Bounces{},
			metrics.BounceRate{},
		},
		OrderBy: []request.OrderBy{
			{
				Metric:    metrics.Visitors{},
				Direction: request.DirectionDESC,
			},
		},
		Filter: []request.Filter{
			{
				Dimension: dimensions.TagKey{},
				Values:    []any{"author"},
			},
		},
	}
	assert.Empty(t, req.Validate())

	// tables
	r := q.Run(req)
	assert.Empty(t, r.Meta.Errors)
	assert.Equal(t, pkg.TablePageViews, q.primaryTable)
	assert.Len(t, q.primaryFilter, 1)
	assert.Empty(t, q.subqueryFilter)
	assert.Equal(t, "author", q.primaryFilter[0].filter.Values[0])

	// query
	query, args := q.buildQuery(req)
	assert.NotEmpty(t, query)
	assert.Len(t, args, 4)
	assert.Equal(t, uint64(1), args[0])
	assert.Equal(t, "2026-01-01", args[1])
	assert.Equal(t, "2026-01-31", args[2])
	assert.Equal(t, "author", args[3])

	// result dimensions and metrics
	assert.Len(t, r.Results, 3)
	assert.Len(t, r.Results[0].DimensionValues, 1)
	assert.Len(t, r.Results[0].MetricValues, 3)

	// result row 0
	assert.Equal(t, uint64(3), r.Results[0].MetricValues[0])
	assert.Equal(t, uint64(1), r.Results[0].MetricValues[1])
	assert.Equal(t, 0.5, r.Results[0].MetricValues[2])
	assert.Equal(t, "/", r.Results[0].DimensionValues[0])

	// result row 1
	assert.Equal(t, uint64(2), r.Results[1].MetricValues[0])
	assert.Equal(t, uint64(0), r.Results[1].MetricValues[1])
	assert.Equal(t, float64(0), r.Results[1].MetricValues[2])
	assert.Equal(t, "/pricing", r.Results[1].DimensionValues[0])

	// result row 2
	assert.Equal(t, uint64(1), r.Results[2].MetricValues[0])
	assert.Equal(t, uint64(0), r.Results[2].MetricValues[1])
	assert.Equal(t, float64(0), r.Results[2].MetricValues[2])
	assert.Equal(t, "/landing", r.Results[2].DimensionValues[0])
}

func TestQueryTagKeyFilterContains(t *testing.T) {
	loadTestData(t, []string{
		"simple bounced + event (non-interactive)",
		"simple",
		"three page views + event",
		"referrer reset",
	})
	q, from, to := newQuery()
	req := request.Request{
		SiteID: 1,
		Period: request.Period{
			From:     from,
			To:       to,
			Timezone: time.UTC,
		},
		Dimensions: []dimensions.Dimension{
			dimensions.TagKey{},
		},
		Metrics: []metrics.Metric{
			metrics.Visitors{},
		},
		OrderBy: []request.OrderBy{
			{
				Metric:    metrics.Visitors{},
				Direction: request.DirectionDESC,
			},
		},
		Filter: []request.Filter{
			{
				Operator:  request.OperatorContains,
				Dimension: dimensions.TagKey{},
				Values:    []any{"auth"},
			},
		},
	}
	assert.Empty(t, req.Validate())

	// tables
	r := q.Run(req)
	assert.Empty(t, r.Meta.Errors)
	assert.Equal(t, pkg.TablePageViews, q.primaryTable)
	assert.Len(t, q.primaryFilter, 1)
	assert.Empty(t, q.subqueryFilter)
	assert.Equal(t, "auth", q.primaryFilter[0].filter.Values[0])

	// query
	query, args := q.buildQuery(req)
	assert.NotEmpty(t, query)
	assert.Len(t, args, 4)
	assert.Equal(t, uint64(1), args[0])
	assert.Equal(t, "2026-01-01", args[1])
	assert.Equal(t, "2026-01-31", args[2])
	assert.Equal(t, "auth", args[3])

	// result dimensions and metrics
	assert.Len(t, r.Results, 2)
	assert.Len(t, r.Results[0].DimensionValues, 1)
	assert.Len(t, r.Results[0].MetricValues, 1)

	// result row 0
	assert.Equal(t, uint64(3), r.Results[0].MetricValues[0])
	assert.Equal(t, "author", r.Results[0].DimensionValues[0])

	// result row 1
	assert.Equal(t, uint64(1), r.Results[1].MetricValues[0])
	assert.Equal(t, "ab-test", r.Results[1].DimensionValues[0])
}

func TestQueryTagKeyFilterMatch(t *testing.T) {
	loadTestData(t, []string{
		"simple bounced + event (non-interactive)",
		"simple",
		"three page views + event",
		"referrer reset",
	})
	q, from, to := newQuery()
	req := request.Request{
		SiteID: 1,
		Period: request.Period{
			From:     from,
			To:       to,
			Timezone: time.UTC,
		},
		Dimensions: []dimensions.Dimension{
			dimensions.TagKey{},
		},
		Metrics: []metrics.Metric{
			metrics.Visitors{},
		},
		OrderBy: []request.OrderBy{
			{
				Metric:    metrics.Visitors{},
				Direction: request.DirectionDESC,
			},
		},
		Filter: []request.Filter{
			{
				Operator:  request.OperatorMatches,
				Dimension: dimensions.TagKey{},
				Values:    []any{"auth.*"},
			},
		},
	}
	assert.Empty(t, req.Validate())

	// tables
	r := q.Run(req)
	assert.Empty(t, r.Meta.Errors)
	assert.Equal(t, pkg.TablePageViews, q.primaryTable)
	assert.Len(t, q.primaryFilter, 1)
	assert.Empty(t, q.subqueryFilter)
	assert.Equal(t, "auth.*", q.primaryFilter[0].filter.Values[0])

	// query
	query, args := q.buildQuery(req)
	assert.NotEmpty(t, query)
	assert.Len(t, args, 4)
	assert.Equal(t, uint64(1), args[0])
	assert.Equal(t, "2026-01-01", args[1])
	assert.Equal(t, "2026-01-31", args[2])
	assert.Equal(t, "auth.*", args[3])

	// result dimensions and metrics
	assert.Len(t, r.Results, 2)
	assert.Len(t, r.Results[0].DimensionValues, 1)
	assert.Len(t, r.Results[0].MetricValues, 1)

	// result row 0
	assert.Equal(t, uint64(3), r.Results[0].MetricValues[0])
	assert.Equal(t, "author", r.Results[0].DimensionValues[0])

	// result row 1
	assert.Equal(t, uint64(1), r.Results[1].MetricValues[0])
	assert.Equal(t, "ab-test", r.Results[1].DimensionValues[0])
}

func TestQueryTimeOnPage(t *testing.T) {
	loadTestData(t, []string{
		"scenario",
		"simple bounced + event (non-interactive)",
		"simple",
		"three page views + event",
		"referrer reset",
	})
	q, from, to := newQuery()
	req := request.Request{
		SiteID: 1,
		Period: request.Period{
			From:     from,
			To:       to,
			Timezone: time.UTC,
		},
		Dimensions: []dimensions.Dimension{
			dimensions.Path{},
		},
		Metrics: []metrics.Metric{
			metrics.AvgTimeOnPage{},
		},
		Filter: []request.Filter{
			{
				Dimension: dimensions.EntryPath{},
				Values:    []any{"/"},
			},
		},
		OrderBy: []request.OrderBy{
			{
				Metric:    metrics.AvgTimeOnPage{},
				Direction: request.DirectionASC,
			},
		},
	}
	assert.Empty(t, req.Validate())

	// tables
	r := q.Run(req)
	assert.Empty(t, r.Meta.Errors)
	assert.Equal(t, pkg.TablePageViews, q.primaryTable)
	assert.Empty(t, q.primaryFilter)
	assert.Len(t, q.subqueryFilter, 1)

	// query
	query, args := q.buildQuery(req)
	assert.NotEmpty(t, query)
	assert.Len(t, args, 14)
	assert.Equal(t, uint64(1), args[0])
	assert.Equal(t, "2026-01-01", args[1])
	assert.Equal(t, "2026-01-31", args[2])
	assert.Equal(t, uint64(1), args[3])
	assert.Equal(t, "2026-01-01", args[4])
	assert.Equal(t, "2026-01-31", args[5])
	assert.Equal(t, uint64(1), args[7])
	assert.Equal(t, "2026-01-01", args[8])
	assert.Equal(t, "2026-01-31", args[9])
	assert.Equal(t, uint64(1), args[10])
	assert.Equal(t, "2026-01-01", args[11])
	assert.Equal(t, "2026-01-31", args[12])
	assert.Equal(t, "/", args[13])

	// result
	assert.Len(t, r.Results, 2)
	assert.Len(t, r.Results[0].DimensionValues, 1)
	assert.Len(t, r.Results[0].MetricValues, 1)

	// result row 0
	assert.Equal(t, "/pricing", r.Results[0].DimensionValues[0])
	assert.InDelta(t, 0, r.Results[0].MetricValues[0], 0.001)

	// result row 1
	assert.Equal(t, "/", r.Results[1].DimensionValues[0])
	assert.InDelta(t, 300, r.Results[1].MetricValues[0], 0.001)
}

func TestQueryTimeOnPagePathFilter(t *testing.T) {
	loadTestData(t, []string{
		"simple",
		"three page views + event",
	})
	q, from, to := newQuery()
	req := request.Request{
		SiteID: 1,
		Period: request.Period{
			From:     from,
			To:       to,
			Timezone: time.UTC,
		},
		Dimensions: []dimensions.Dimension{
			dimensions.Channel{},
		},
		Metrics: []metrics.Metric{
			metrics.Visitors{},
			metrics.AvgTimeOnPage{},
		},
		Filter: []request.Filter{
			{
				Dimension: dimensions.Path{},
				Values:    []any{"/pricing"},
			},
		},
		OrderBy: []request.OrderBy{
			{Dimension: dimensions.Channel{}, Direction: request.DirectionASC},
		},
	}
	assert.Empty(t, req.Validate())
	r := q.Run(req)
	assert.Empty(t, r.Meta.Errors)
	assert.Equal(t, pkg.TablePageViews, q.primaryTable)
	assert.Len(t, q.primaryFilter, 1)
	assert.Empty(t, q.subqueryFilter)
	assert.Len(t, r.Results, 2)

	// /pricing is not the entry page of any session, but the time on page must still be returned
	assert.Equal(t, "", r.Results[0].DimensionValues[0])
	assert.Equal(t, uint64(1), r.Results[0].MetricValues[0])
	assert.InDelta(t, 60, r.Results[0].MetricValues[1], 0.001)
	assert.Equal(t, "Organic Search", r.Results[1].DimensionValues[0])
	assert.Equal(t, uint64(1), r.Results[1].MetricValues[0])
	assert.InDelta(t, 0, r.Results[1].MetricValues[1], 0.001)
}

func TestQueryTimeOnPagePathFilterBounces(t *testing.T) {
	loadTestData(t, []string{
		"simple bounced + event (non-interactive)",
		"simple",
		"three page views + event",
	})
	q, from, to := newQuery()
	req := request.Request{
		SiteID: 1,
		Period: request.Period{
			From:     from,
			To:       to,
			Timezone: time.UTC,
		},
		Metrics: []metrics.Metric{
			metrics.Visitors{},
			metrics.Bounces{},
			metrics.AvgTimeOnPage{},
		},
		Filter: []request.Filter{
			{
				Dimension: dimensions.Path{},
				Values:    []any{"/"},
			},
		},
	}
	assert.Empty(t, req.Validate())
	r := q.Run(req)
	assert.Empty(t, r.Meta.Errors)
	assert.Equal(t, pkg.TablePageViews, q.primaryTable)
	assert.Equal(t, pkg.TableSessions, q.joinTable)
	assert.Len(t, r.Results, 1)

	// session metrics are joined from the sessions table
	assert.Equal(t, uint64(3), r.Results[0].MetricValues[0])
	assert.Equal(t, uint64(1), r.Results[0].MetricValues[1])
	assert.InDelta(t, 300, r.Results[0].MetricValues[2], 0.001)
}

func TestQueryTimeOnPageEntryPathFilter(t *testing.T) {
	loadTestData(t, []string{
		"simple",
		"three page views + event",
	})
	q, from, to := newQuery()
	req := request.Request{
		SiteID: 1,
		Period: request.Period{
			From:     from,
			To:       to,
			Timezone: time.UTC,
		},
		Dimensions: []dimensions.Dimension{
			dimensions.Channel{},
		},
		Metrics: []metrics.Metric{
			metrics.AvgTimeOnPage{},
		},
		Filter: []request.Filter{
			{
				Dimension: dimensions.EntryPath{},
				Values:    []any{"/"},
			},
		},
	}
	assert.Empty(t, req.Validate())
	r := q.Run(req)
	assert.Empty(t, r.Meta.Errors)

	// no page view filter, the sessions table is kept
	assert.Equal(t, pkg.TableSessions, q.primaryTable)
}

func TestQueryTimeOnPagePerDay(t *testing.T) {
	loadTestData(t, []string{
		"scenario",
		"simple bounced + event (non-interactive)",
		"simple",
		"three page views + event",
		"referrer reset",
	})
	q, from, to := newQuery()
	req := request.Request{
		SiteID: 1,
		Period: request.Period{
			From:     from,
			To:       to,
			Timezone: time.UTC,
		},
		Dimensions: []dimensions.Dimension{
			dimensions.Day{},
			dimensions.Path{},
		},
		Metrics: []metrics.Metric{
			metrics.AvgTimeOnPage{},
		},
		OrderBy: []request.OrderBy{
			{
				Dimension: dimensions.Day{},
				Direction: request.DirectionASC,
			},
			{
				Dimension: dimensions.Path{},
				Direction: request.DirectionASC,
			},
		},
	}
	assert.Empty(t, req.Validate())

	// tables
	r := q.Run(req)
	assert.Empty(t, r.Meta.Errors)
	assert.Equal(t, pkg.TablePageViews, q.primaryTable)
	assert.Empty(t, q.primaryFilter)
	assert.Empty(t, q.subqueryFilter)

	// query
	query, args := q.buildQuery(req)
	assert.NotEmpty(t, query)
	assert.Len(t, args, 8)
	assert.Equal(t, uint64(1), args[0])
	assert.Equal(t, "2026-01-01", args[1])
	assert.Equal(t, "2026-01-31", args[2])
	assert.Equal(t, uint64(1), args[3])
	assert.Equal(t, "2026-01-01", args[4])
	assert.Equal(t, "2026-01-31", args[5])
	assert.Equal(t, "2026-01-01 00:00:00", args[6])
	assert.Equal(t, "2026-01-31 00:00:00", args[7])

	// result
	assert.Len(t, r.Results, 34)
	assert.Len(t, r.Results[0].DimensionValues, 2)
	assert.Len(t, r.Results[0].MetricValues, 1)

	// result row 0
	assert.Equal(t, time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC), r.Results[0].DimensionValues[0])
	assert.Equal(t, "/", r.Results[0].DimensionValues[1])
	assert.InDelta(t, 300, r.Results[0].MetricValues[0], 0.001)

	// result row 1
	assert.Equal(t, time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC), r.Results[1].DimensionValues[0])
	assert.Equal(t, "/pricing", r.Results[1].DimensionValues[1])
	assert.InDelta(t, 0, r.Results[1].MetricValues[0], 0.001)

	// result row 2
	assert.Equal(t, time.Date(2026, time.January, 2, 0, 0, 0, 0, time.UTC), r.Results[2].DimensionValues[0])
	assert.Equal(t, "/", r.Results[2].DimensionValues[1])
	assert.InDelta(t, 0, r.Results[2].MetricValues[0], 0.001)

	// result row 3
	assert.Equal(t, time.Date(2026, time.January, 2, 0, 0, 0, 0, time.UTC), r.Results[3].DimensionValues[0])
	assert.Equal(t, "/landing", r.Results[3].DimensionValues[1])
	assert.InDelta(t, 120, r.Results[3].MetricValues[0], 0.001)

	// result row 4
	assert.Equal(t, time.Date(2026, time.January, 2, 0, 0, 0, 0, time.UTC), r.Results[4].DimensionValues[0])
	assert.Equal(t, "/pricing", r.Results[4].DimensionValues[1])
	assert.InDelta(t, 60, r.Results[4].MetricValues[0], 0.001)
}

func TestQueryTimeOnPageBounceRate(t *testing.T) {
	loadTestData(t, []string{
		"scenario",
		"simple bounced + event (non-interactive)",
		"simple",
		"three page views + event",
		"referrer reset",
	})
	q, from, to := newQuery()
	req := request.Request{
		SiteID: 1,
		Period: request.Period{
			From:     from,
			To:       to,
			Timezone: time.UTC,
		},
		Dimensions: []dimensions.Dimension{
			dimensions.Path{},
		},
		Metrics: []metrics.Metric{
			metrics.AvgTimeOnPage{},
			metrics.Bounces{},
			metrics.BounceRate{},
		},
		Filter: []request.Filter{
			{
				Dimension: dimensions.EntryPath{},
				Values:    []any{"/"},
			},
		},
		OrderBy: []request.OrderBy{
			{
				Metric:    metrics.BounceRate{},
				Direction: request.DirectionDESC,
			},
		},
	}
	assert.Empty(t, req.Validate())

	// tables
	r := q.Run(req)
	assert.Empty(t, r.Meta.Errors)
	assert.Equal(t, pkg.TablePageViews, q.primaryTable)
	assert.Equal(t, pkg.TableSessions, q.joinTable)
	assert.Empty(t, q.primaryFilter)
	assert.Len(t, q.subqueryFilter, 1)

	// query
	query, args := q.buildQuery(req)
	assert.NotEmpty(t, query)
	assert.Len(t, args, 14)
	assert.Equal(t, uint64(1), args[0])
	assert.Equal(t, "2026-01-01", args[1])
	assert.Equal(t, "2026-01-31", args[2])
	assert.Equal(t, uint64(1), args[3])
	assert.Equal(t, "2026-01-01", args[4])
	assert.Equal(t, "2026-01-31", args[5])
	assert.Equal(t, uint64(1), args[7])
	assert.Equal(t, "2026-01-01", args[8])
	assert.Equal(t, "2026-01-31", args[9])
	assert.Equal(t, uint64(1), args[10])
	assert.Equal(t, "2026-01-01", args[11])
	assert.Equal(t, "2026-01-31", args[12])
	assert.Equal(t, "/", args[13])

	// result
	assert.Len(t, r.Results, 2)
	assert.Len(t, r.Results[0].DimensionValues, 1)
	assert.Len(t, r.Results[0].MetricValues, 3)

	// result row 0
	assert.Equal(t, "/", r.Results[0].DimensionValues[0])
	assert.Equal(t, float64(300), r.Results[0].MetricValues[0])
	assert.Equal(t, uint64(3), r.Results[0].MetricValues[1])
	assert.Equal(t, 0.75, r.Results[0].MetricValues[2])

	// result row 1
	assert.Equal(t, "/pricing", r.Results[1].DimensionValues[0])
	assert.Equal(t, float64(0), r.Results[1].MetricValues[0])
	assert.Equal(t, uint64(0), r.Results[1].MetricValues[1])
	assert.Equal(t, float64(0), r.Results[1].MetricValues[2])
}

func TestQueryPlatformFilter(t *testing.T) {
	loadTestData(t, []string{
		"scenario",
		"simple bounced + event (non-interactive)",
		"simple",
		"three page views + event",
		"referrer reset",
	})
	q, from, to := newQuery()
	req := request.Request{
		SiteID: 1,
		Period: request.Period{
			From:     from,
			To:       to,
			Timezone: time.UTC,
		},
		Metrics: []metrics.Metric{
			metrics.Visitors{},
		},
		Filter: []request.Filter{
			{
				Operator:  request.OperatorIsNot,
				Dimension: dimensions.Platform{},
				Values:    []any{pkg.PlatformDesktop},
			},
		},
	}
	assert.Empty(t, req.Validate())

	// tables
	r := q.Run(req)
	assert.Empty(t, r.Meta.Errors)
	assert.Equal(t, pkg.TableSessions, q.primaryTable)
	assert.Len(t, q.primaryFilter, 1)
	assert.Empty(t, q.subqueryFilter)
	assert.Equal(t, pkg.PlatformDesktop, q.primaryFilter[0].filter.Values[0])

	// query
	query, args := q.buildQuery(req)
	assert.NotEmpty(t, query)
	assert.Len(t, args, 4)
	assert.Equal(t, uint64(1), args[0])
	assert.Equal(t, "2026-01-01", args[1])
	assert.Equal(t, "2026-01-31", args[2])
	assert.Equal(t, uint64(pkg.PlatformDesktop), args[3])

	// result dimensions and metrics
	assert.Len(t, r.Results, 1)
	assert.Empty(t, r.Results[0].DimensionValues)
	assert.Len(t, r.Results[0].MetricValues, 1)

	// result row
	assert.Equal(t, uint64(2), r.Results[0].MetricValues[0])
}

func TestQueryWithFillMinute(t *testing.T) {
	loadTestData(t, nil)
	q, from, _ := newQuery()
	req := request.Request{
		SiteID: 1,
		Period: request.Period{
			From:        from,
			To:          from.Add(time.Hour),
			Timezone:    time.UTC,
			IncludeTime: true,
		},
		Dimensions: []dimensions.Dimension{
			dimensions.Minute{},
		},
		Metrics: []metrics.Metric{
			metrics.Visitors{},
		},
		OrderBy: []request.OrderBy{
			{
				Dimension: dimensions.Minute{},
				Direction: request.DirectionASC,
			},
		},
	}
	assert.Empty(t, req.Validate())

	// tables
	r := q.Run(req)
	assert.Empty(t, r.Meta.Errors)

	// query
	query, args := q.buildQuery(req)
	assert.NotEmpty(t, query)
	assert.NotEmpty(t, args)

	// results
	assert.Len(t, r.Results, 60)

	for _, result := range r.Results {
		assert.Len(t, result.DimensionValues, 1)
		assert.Len(t, result.MetricValues, 1)
	}
}

func TestQueryWithFillHour(t *testing.T) {
	loadTestData(t, nil)
	q, from, _ := newQuery()
	req := request.Request{
		SiteID: 1,
		Period: request.Period{
			From:        from,
			To:          from.Add(time.Hour * 24),
			Timezone:    time.UTC,
			IncludeTime: true,
		},
		Dimensions: []dimensions.Dimension{
			dimensions.Hour{},
		},
		Metrics: []metrics.Metric{
			metrics.Visitors{},
		},
		OrderBy: []request.OrderBy{
			{
				Dimension: dimensions.Hour{},
				Direction: request.DirectionASC,
			},
		},
	}
	assert.Empty(t, req.Validate())

	// tables
	r := q.Run(req)
	assert.Empty(t, r.Meta.Errors)

	// query
	query, args := q.buildQuery(req)
	assert.NotEmpty(t, query)
	assert.NotEmpty(t, args)

	// results
	assert.Len(t, r.Results, 24)

	for _, result := range r.Results {
		assert.Len(t, result.DimensionValues, 1)
		assert.Len(t, result.MetricValues, 1)
	}
}

func TestQueryWithFillDay(t *testing.T) {
	loadTestData(t, nil)
	q, from, to := newQuery()
	req := request.Request{
		SiteID: 1,
		Period: request.Period{
			From:        from,
			To:          to,
			Timezone:    time.UTC,
			IncludeTime: true,
		},
		Dimensions: []dimensions.Dimension{
			dimensions.Day{},
		},
		Metrics: []metrics.Metric{
			metrics.Visitors{},
		},
		OrderBy: []request.OrderBy{
			{
				Dimension: dimensions.Day{},
				Direction: request.DirectionASC,
			},
		},
	}
	assert.Empty(t, req.Validate())

	// tables
	r := q.Run(req)
	assert.Empty(t, r.Meta.Errors)

	// query
	query, args := q.buildQuery(req)
	assert.NotEmpty(t, query)
	assert.NotEmpty(t, args)

	// results
	assert.Len(t, r.Results, 31)

	for _, result := range r.Results {
		assert.Len(t, result.DimensionValues, 1)
		assert.Len(t, result.MetricValues, 1)
	}
}

func TestQueryWithFillWeek(t *testing.T) {
	loadTestData(t, []string{
		"simple bounced + event (non-interactive)",
		"simple",
		"three page views + event",
		"referrer reset",
	})
	q, from, to := newQuery()
	req := request.Request{
		SiteID: 1,
		Period: request.Period{
			From:        from,
			To:          to,
			Timezone:    time.UTC,
			IncludeTime: true,
		},
		Dimensions: []dimensions.Dimension{
			dimensions.Week{},
		},
		Metrics: []metrics.Metric{
			metrics.Visitors{},
		},
		OrderBy: []request.OrderBy{
			{
				Dimension: dimensions.Week{},
				Direction: request.DirectionASC,
			},
		},
	}
	assert.Empty(t, req.Validate())

	// tables
	r := q.Run(req)
	assert.Empty(t, r.Meta.Errors)

	// query
	query, args := q.buildQuery(req)
	assert.NotEmpty(t, query)
	assert.NotEmpty(t, args)

	// results
	assert.Len(t, r.Results, 5)
	assert.Equal(t, time.Date(2025, time.December, 29, 0, 0, 0, 0, time.UTC), r.Results[0].DimensionValues[0])
	assert.Equal(t, time.Date(2026, time.January, 5, 0, 0, 0, 0, time.UTC), r.Results[1].DimensionValues[0])
	assert.Equal(t, time.Date(2026, time.January, 12, 0, 0, 0, 0, time.UTC), r.Results[2].DimensionValues[0])
	assert.Equal(t, time.Date(2026, time.January, 19, 0, 0, 0, 0, time.UTC), r.Results[3].DimensionValues[0])
	assert.Equal(t, time.Date(2026, time.January, 26, 0, 0, 0, 0, time.UTC), r.Results[4].DimensionValues[0])
	assert.Equal(t, uint64(4), r.Results[0].MetricValues[0])
	assert.Equal(t, uint64(0), r.Results[1].MetricValues[0])
	assert.Equal(t, uint64(0), r.Results[2].MetricValues[0])
	assert.Equal(t, uint64(0), r.Results[3].MetricValues[0])
	assert.Equal(t, uint64(0), r.Results[4].MetricValues[0])
}

func TestQueryWithFillMonth(t *testing.T) {
	loadTestData(t, nil)
	q, _, to := newQuery()
	req := request.Request{
		SiteID: 1,
		Period: request.Period{
			From:        time.Date(2025, time.December, 1, 0, 0, 0, 0, time.UTC),
			To:          to,
			Timezone:    time.UTC,
			IncludeTime: true,
		},
		Dimensions: []dimensions.Dimension{
			dimensions.Month{},
		},
		Metrics: []metrics.Metric{
			metrics.Visitors{},
		},
		OrderBy: []request.OrderBy{
			{
				Dimension: dimensions.Month{},
				Direction: request.DirectionASC,
			},
		},
	}
	assert.Empty(t, req.Validate())

	// tables
	r := q.Run(req)
	assert.Empty(t, r.Meta.Errors)

	// query
	query, args := q.buildQuery(req)
	assert.NotEmpty(t, query)
	assert.NotEmpty(t, args)

	// results
	assert.Len(t, r.Results, 2)
	assert.Len(t, r.Results[0].DimensionValues, 1)
	assert.Len(t, r.Results[0].MetricValues, 1)
	assert.Equal(t, time.December, r.Results[0].DimensionValues[0].(time.Time).Month())
	assert.Len(t, r.Results[1].DimensionValues, 1)
	assert.Len(t, r.Results[1].MetricValues, 1)
	assert.Equal(t, time.January, r.Results[1].DimensionValues[0].(time.Time).Month())
}

func TestQueryWithFillYear(t *testing.T) {
	loadTestData(t, nil)
	q, _, to := newQuery()
	req := request.Request{
		SiteID: 1,
		Period: request.Period{
			From:        time.Date(2025, time.December, 1, 0, 0, 0, 0, time.UTC),
			To:          to,
			Timezone:    time.UTC,
			IncludeTime: true,
		},
		Dimensions: []dimensions.Dimension{
			dimensions.Year{},
		},
		Metrics: []metrics.Metric{
			metrics.Visitors{},
		},
		OrderBy: []request.OrderBy{
			{
				Dimension: dimensions.Year{},
				Direction: request.DirectionASC,
			},
		},
	}
	assert.Empty(t, req.Validate())

	// tables
	r := q.Run(req)
	assert.Empty(t, r.Meta.Errors)

	// query
	query, args := q.buildQuery(req)
	assert.NotEmpty(t, query)
	assert.NotEmpty(t, args)

	// results
	assert.Len(t, r.Results, 2)
	assert.Len(t, r.Results[0].DimensionValues, 1)
	assert.Len(t, r.Results[0].MetricValues, 1)
	assert.Equal(t, 2025, r.Results[0].DimensionValues[0].(time.Time).Year())
	assert.Len(t, r.Results[1].DimensionValues, 1)
	assert.Len(t, r.Results[1].MetricValues, 1)
	assert.Equal(t, 2026, r.Results[1].DimensionValues[0].(time.Time).Year())
}

func TestQueryListSessions(t *testing.T) {
	loadTestData(t, []string{
		"scenario",
		"simple bounced + event (non-interactive)",
		"simple",
		"three page views + event",
		"referrer reset",
	})
	q, from, to := newQuery()
	req := request.Request{
		SiteID: 1,
		Period: request.Period{
			From:     from,
			To:       to,
			Timezone: time.UTC,
		},
		Metrics: []metrics.Metric{
			metrics.Start{Min: true},
			metrics.Duration{Max: true},
			metrics.PageViews{Max: true},
			metrics.Bounced{Min: true},
			metrics.EntryPath{Any: true},
			metrics.ExitPath{Any: true},
			metrics.EntryTitle{Any: true},
			metrics.ExitTitle{Any: true},
			metrics.Time{Max: true},
			metrics.Hostname{Any: true},
			metrics.Language{Any: true},
			metrics.Country{Any: true},
			metrics.Region{Any: true},
			metrics.City{Any: true},
			metrics.Referrer{Any: true},
			metrics.ReferrerName{Any: true},
			metrics.ReferrerIcon{Any: true},
			metrics.OS{Any: true},
			metrics.OSVersion{Any: true},
			metrics.Browser{Any: true},
			metrics.BrowserVersion{Any: true},
			metrics.Platform{Any: true},
			metrics.ScreenClass{Any: true},
			metrics.UTMSource{Any: true},
			metrics.UTMContent{Any: true},
			metrics.UTMMedium{Any: true},
			metrics.UTMCampaign{Any: true},
			metrics.UTMTerm{Any: true},
			metrics.Channel{Any: true},
			metrics.Extended{Max: true},
		},
		Dimensions: []dimensions.Dimension{
			dimensions.VisitorID{},
			dimensions.SessionID{},
		},
		OrderBy: []request.OrderBy{
			{
				Metric:    metrics.Time{Max: true},
				Direction: request.DirectionASC,
			},
		},
	}
	assert.Empty(t, req.Validate())

	// tables
	r := q.Run(req)
	assert.Empty(t, r.Meta.Errors)
	assert.Equal(t, pkg.TableSessions, q.primaryTable)
	assert.Empty(t, q.primaryFilter)
	assert.Empty(t, q.subqueryFilter)

	// query
	query, args := q.buildQuery(req)
	assert.NotEmpty(t, query)
	assert.Len(t, args, 3)
	assert.Equal(t, uint64(1), args[0])
	assert.Equal(t, "2026-01-01", args[1])
	assert.Equal(t, "2026-01-31", args[2])

	// result
	assert.Len(t, r.Results, 5)
	assert.Len(t, r.Results[0].DimensionValues, 2)
	assert.Len(t, r.Results[0].MetricValues, 30)

	// result row 0 (only fully compare this, as this test would get really long otherwise)
	assert.Equal(t, uint64(1), r.Results[0].DimensionValues[0])
	assert.Equal(t, uint32(1), r.Results[0].DimensionValues[1])
	assert.Equal(t, time.Date(2026, 1, 1, 8, 0, 0, 0, time.UTC), r.Results[0].MetricValues[0])
	assert.Equal(t, uint32(0), r.Results[0].MetricValues[1])
	assert.Equal(t, uint64(1), r.Results[0].MetricValues[2])
	assert.Equal(t, true, r.Results[0].MetricValues[3])
	assert.Equal(t, "/", r.Results[0].MetricValues[4])
	assert.Equal(t, "/", r.Results[0].MetricValues[5])
	assert.Equal(t, "Home", r.Results[0].MetricValues[6])
	assert.Equal(t, "Home", r.Results[0].MetricValues[7])
	assert.Equal(t, time.Date(2026, 1, 1, 8, 0, 0, 0, time.UTC), r.Results[0].MetricValues[8])
	assert.Equal(t, "example.com", r.Results[0].MetricValues[9])
	assert.Equal(t, "en", r.Results[0].MetricValues[10])
	assert.Equal(t, "us", r.Results[0].MetricValues[11])
	assert.Equal(t, "Virginia", r.Results[0].MetricValues[12])
	assert.Equal(t, "Ashburn", r.Results[0].MetricValues[13])
	assert.Equal(t, "https://duckduckgo.com", r.Results[0].MetricValues[14])
	assert.Equal(t, "DuckDuckGo", r.Results[0].MetricValues[15])
	assert.Empty(t, r.Results[0].MetricValues[16])
	assert.Equal(t, pkg.OSWindows, r.Results[0].MetricValues[17])
	assert.Equal(t, "10", r.Results[0].MetricValues[18])
	assert.Equal(t, pkg.BrowserChrome, r.Results[0].MetricValues[19])
	assert.Equal(t, "142", r.Results[0].MetricValues[20])
	assert.Equal(t, pkg.PlatformDesktop, r.Results[0].MetricValues[21])
	assert.Equal(t, "Full HD", r.Results[0].MetricValues[22])
	assert.Equal(t, "DuckDuckGo", r.Results[0].MetricValues[23])
	assert.Equal(t, "Main", r.Results[0].MetricValues[24])
	assert.Equal(t, "Search", r.Results[0].MetricValues[25])
	assert.Equal(t, "Paid", r.Results[0].MetricValues[26])
	assert.Equal(t, "privacy+analytics", r.Results[0].MetricValues[27])
	assert.Equal(t, "Organic Search", r.Results[0].MetricValues[28])
	assert.Equal(t, uint16(0), r.Results[0].MetricValues[29])

	// result row 1
	assert.Equal(t, uint64(2), r.Results[1].DimensionValues[0])
	assert.Equal(t, uint32(2), r.Results[1].DimensionValues[1])

	// result row 2
	assert.Equal(t, uint64(3), r.Results[2].DimensionValues[0])
	assert.Equal(t, uint32(3), r.Results[2].DimensionValues[1])

	// result row 3
	assert.Equal(t, uint64(4), r.Results[3].DimensionValues[0])
	assert.Equal(t, uint32(4), r.Results[3].DimensionValues[1])

	// result row 4
	assert.Equal(t, uint64(4), r.Results[4].DimensionValues[0])
	assert.Equal(t, uint32(5), r.Results[4].DimensionValues[1])
}

func TestQueryListSessionsTime(t *testing.T) {
	loadTestData(t, []string{
		"scenario",
		"simple bounced + event (non-interactive)",
		"simple",
		"three page views + event",
		"referrer reset",
	})
	q, from, _ := newQuery()
	req := request.Request{
		SiteID: 1,
		Period: request.Period{
			From:        from.Add(time.Hour * 8),
			To:          from.Add(time.Hour * 10),
			Timezone:    time.UTC,
			IncludeTime: true,
		},
		Metrics: []metrics.Metric{
			metrics.Start{Min: true},
			metrics.Duration{Max: true},
			metrics.PageViews{Max: true},
			metrics.Bounced{Min: true},
			metrics.EntryPath{Any: true},
			metrics.ExitPath{Any: true},
			metrics.EntryTitle{Any: true},
			metrics.ExitTitle{Any: true},
			metrics.Time{Max: true},
			metrics.Hostname{Any: true},
			metrics.Language{Any: true},
			metrics.Country{Any: true},
			metrics.Region{Any: true},
			metrics.City{Any: true},
			metrics.Referrer{Any: true},
			metrics.ReferrerName{Any: true},
			metrics.ReferrerIcon{Any: true},
			metrics.OS{Any: true},
			metrics.OSVersion{Any: true},
			metrics.Browser{Any: true},
			metrics.BrowserVersion{Any: true},
			metrics.Platform{Any: true},
			metrics.ScreenClass{Any: true},
			metrics.UTMSource{Any: true},
			metrics.UTMContent{Any: true},
			metrics.UTMMedium{Any: true},
			metrics.UTMCampaign{Any: true},
			metrics.UTMTerm{Any: true},
			metrics.Channel{Any: true},
			metrics.Extended{Max: true},
		},
		Dimensions: []dimensions.Dimension{
			dimensions.VisitorID{},
			dimensions.SessionID{},
		},
		OrderBy: []request.OrderBy{
			{
				Metric:    metrics.Time{Max: true},
				Direction: request.DirectionASC,
			},
		},
	}
	assert.Empty(t, req.Validate())

	// tables
	r := q.Run(req)
	assert.Empty(t, r.Meta.Errors)
	assert.Equal(t, pkg.TableSessions, q.primaryTable)
	assert.Empty(t, q.primaryFilter)
	assert.Empty(t, q.subqueryFilter)

	// query
	query, args := q.buildQuery(req)
	assert.NotEmpty(t, query)
	assert.Len(t, args, 3)
	assert.Equal(t, uint64(1), args[0])
	assert.Equal(t, "2026-01-01 08:00:00", args[1])
	assert.Equal(t, "2026-01-01 10:00:00", args[2])

	// result
	assert.Len(t, r.Results, 2)
	assert.Len(t, r.Results[0].DimensionValues, 2)
	assert.Len(t, r.Results[0].MetricValues, 30)

	// result row 0 (only fully compare this, as this test would get really long otherwise)
	assert.Equal(t, uint64(1), r.Results[0].DimensionValues[0])
	assert.Equal(t, uint32(1), r.Results[0].DimensionValues[1])
	assert.Equal(t, time.Date(2026, 1, 1, 8, 0, 0, 0, time.UTC), r.Results[0].MetricValues[0])
	assert.Equal(t, uint32(0), r.Results[0].MetricValues[1])
	assert.Equal(t, uint64(1), r.Results[0].MetricValues[2])
	assert.Equal(t, true, r.Results[0].MetricValues[3])
	assert.Equal(t, "/", r.Results[0].MetricValues[4])
	assert.Equal(t, "/", r.Results[0].MetricValues[5])
	assert.Equal(t, "Home", r.Results[0].MetricValues[6])
	assert.Equal(t, "Home", r.Results[0].MetricValues[7])
	assert.Equal(t, time.Date(2026, 1, 1, 8, 0, 0, 0, time.UTC), r.Results[0].MetricValues[8])
	assert.Equal(t, "example.com", r.Results[0].MetricValues[9])
	assert.Equal(t, "en", r.Results[0].MetricValues[10])
	assert.Equal(t, "us", r.Results[0].MetricValues[11])
	assert.Equal(t, "Virginia", r.Results[0].MetricValues[12])
	assert.Equal(t, "Ashburn", r.Results[0].MetricValues[13])
	assert.Equal(t, "https://duckduckgo.com", r.Results[0].MetricValues[14])
	assert.Equal(t, "DuckDuckGo", r.Results[0].MetricValues[15])
	assert.Empty(t, r.Results[0].MetricValues[16])
	assert.Equal(t, pkg.OSWindows, r.Results[0].MetricValues[17])
	assert.Equal(t, "10", r.Results[0].MetricValues[18])
	assert.Equal(t, pkg.BrowserChrome, r.Results[0].MetricValues[19])
	assert.Equal(t, "142", r.Results[0].MetricValues[20])
	assert.Equal(t, pkg.PlatformDesktop, r.Results[0].MetricValues[21])
	assert.Equal(t, "Full HD", r.Results[0].MetricValues[22])
	assert.Equal(t, "DuckDuckGo", r.Results[0].MetricValues[23])
	assert.Equal(t, "Main", r.Results[0].MetricValues[24])
	assert.Equal(t, "Search", r.Results[0].MetricValues[25])
	assert.Equal(t, "Paid", r.Results[0].MetricValues[26])
	assert.Equal(t, "privacy+analytics", r.Results[0].MetricValues[27])
	assert.Equal(t, "Organic Search", r.Results[0].MetricValues[28])
	assert.Equal(t, uint16(0), r.Results[0].MetricValues[29])

	// result row 1
	assert.Equal(t, uint64(2), r.Results[1].DimensionValues[0])
	assert.Equal(t, uint32(2), r.Results[1].DimensionValues[1])
}

func TestQueryListSessionBreakdownPageViews(t *testing.T) {
	loadTestData(t, []string{
		"three page views + event",
	})
	q, from, to := newQuery()
	req := request.Request{
		SiteID: 1,
		Period: request.Period{
			From:     from,
			To:       to,
			Timezone: time.UTC,
		},
		Dimensions: []dimensions.Dimension{
			dimensions.Time{},
			dimensions.Path{},
			dimensions.Title{},
			dimensions.Tags{},
			dimensions.Hostname{},
			dimensions.Language{},
			dimensions.Country{},
			dimensions.Region{},
			dimensions.City{},
			dimensions.Referrer{},
			dimensions.ReferrerName{},
			dimensions.ReferrerIcon{},
			dimensions.OS{},
			dimensions.OSVersion{},
			dimensions.Browser{},
			dimensions.BrowserVersion{},
			dimensions.Platform{},
			dimensions.ScreenClass{},
			dimensions.UTMSource{},
			dimensions.UTMContent{},
			dimensions.UTMMedium{},
			dimensions.UTMCampaign{},
			dimensions.UTMTerm{},
			dimensions.Channel{},
			dimensions.Duration{},
		},
		Filter: []request.Filter{
			{
				Dimension: dimensions.VisitorID{},
				Values:    []any{uint64(3)},
			},
			{
				Dimension: dimensions.SessionID{},
				Values:    []any{uint32(3)},
			},
		},
		OrderBy: []request.OrderBy{
			{
				Dimension: dimensions.Time{},
				Direction: request.DirectionASC,
			},
		},
	}
	assert.Empty(t, req.Validate())

	// tables
	r := q.Run(req)
	assert.Empty(t, r.Meta.Errors)
	assert.Equal(t, pkg.TablePageViews, q.primaryTable)
	assert.Len(t, q.primaryFilter, 2)
	assert.Empty(t, q.subqueryFilter)

	// query
	query, args := q.buildQuery(req)
	assert.NotEmpty(t, query)
	assert.Len(t, args, 5)
	assert.Equal(t, uint64(1), args[0])
	assert.Equal(t, "2026-01-01", args[1])
	assert.Equal(t, "2026-01-31", args[2])
	assert.Equal(t, uint64(3), args[3])
	assert.Equal(t, uint64(3), args[4])

	// result
	assert.Len(t, r.Results, 3)
	assert.Len(t, r.Results[0].DimensionValues, 25)
	assert.Empty(t, r.Results[0].MetricValues)

	// result row 0
	assert.Equal(t, time.Date(2026, 1, 2, 9, 25, 0, 0, time.UTC), r.Results[0].DimensionValues[0])
	assert.Equal(t, "/landing", r.Results[0].DimensionValues[1])
	assert.Equal(t, "Landing", r.Results[0].DimensionValues[2])
	assert.Equal(t, map[string]string{"author": "Marvin Blum"}, r.Results[0].DimensionValues[3])
	assert.Equal(t, "example.com", r.Results[0].DimensionValues[4])
	assert.Equal(t, "en", r.Results[0].DimensionValues[5])
	assert.Equal(t, "us", r.Results[0].DimensionValues[6])
	assert.Equal(t, "Virginia", r.Results[0].DimensionValues[7])
	assert.Equal(t, "Ashburn", r.Results[0].DimensionValues[8])
	assert.Empty(t, r.Results[0].DimensionValues[9])
	assert.Empty(t, r.Results[0].DimensionValues[10])
	assert.Empty(t, r.Results[0].DimensionValues[11])
	assert.Equal(t, pkg.OSiOS, r.Results[0].DimensionValues[12])
	assert.Equal(t, "16", r.Results[0].DimensionValues[13])
	assert.Equal(t, pkg.BrowserChrome, r.Results[0].DimensionValues[14])
	assert.Equal(t, "141", r.Results[0].DimensionValues[15])
	assert.Equal(t, pkg.PlatformMobile, r.Results[0].DimensionValues[16])
	assert.Equal(t, "Full HD", r.Results[0].DimensionValues[17])
	assert.Empty(t, r.Results[0].DimensionValues[18])
	assert.Empty(t, r.Results[0].DimensionValues[19])
	assert.Empty(t, r.Results[0].DimensionValues[20])
	assert.Empty(t, r.Results[0].DimensionValues[21])
	assert.Empty(t, r.Results[0].DimensionValues[22])
	assert.Empty(t, r.Results[0].DimensionValues[23])
	assert.Equal(t, uint32(0), r.Results[0].DimensionValues[24])

	// result row 1
	assert.Equal(t, time.Date(2026, 1, 2, 9, 27, 0, 0, time.UTC), r.Results[1].DimensionValues[0])
	assert.Equal(t, "/pricing", r.Results[1].DimensionValues[1])
	assert.Equal(t, uint32(120), r.Results[1].DimensionValues[24])

	// result row 2
	assert.Equal(t, time.Date(2026, 1, 2, 9, 28, 0, 0, time.UTC), r.Results[2].DimensionValues[0])
	assert.Equal(t, "/", r.Results[2].DimensionValues[1])
	assert.Equal(t, uint32(60), r.Results[2].DimensionValues[24])
}

func TestQueryListSessionBreakdownEvents(t *testing.T) {
	loadTestData(t, []string{
		"three page views + event",
	})
	q, from, to := newQuery()
	req := request.Request{
		SiteID: 1,
		Period: request.Period{
			From:     from,
			To:       to,
			Timezone: time.UTC,
		},
		Dimensions: []dimensions.Dimension{
			dimensions.Time{},
			dimensions.Event{},
			dimensions.EventMeta{},
			dimensions.Path{},
			dimensions.Title{},
			dimensions.Hostname{},
			dimensions.Language{},
			dimensions.Country{},
			dimensions.Region{},
			dimensions.City{},
			dimensions.Referrer{},
			dimensions.ReferrerName{},
			dimensions.ReferrerIcon{},
			dimensions.OS{},
			dimensions.OSVersion{},
			dimensions.Browser{},
			dimensions.BrowserVersion{},
			dimensions.Platform{},
			dimensions.ScreenClass{},
			dimensions.UTMSource{},
			dimensions.UTMContent{},
			dimensions.UTMMedium{},
			dimensions.UTMCampaign{},
			dimensions.UTMTerm{},
			dimensions.Channel{},
		},
		Filter: []request.Filter{
			{
				Dimension: dimensions.VisitorID{},
				Values:    []any{uint64(3)},
			},
			{
				Dimension: dimensions.SessionID{},
				Values:    []any{uint32(3)},
			},
		},
		OrderBy: []request.OrderBy{
			{
				Dimension: dimensions.Time{},
				Direction: request.DirectionASC,
			},
		},
	}
	assert.Empty(t, req.Validate())

	// tables
	r := q.Run(req)
	assert.Empty(t, r.Meta.Errors)
	assert.Equal(t, pkg.TableEvents, q.primaryTable)
	assert.Len(t, q.primaryFilter, 2)
	assert.Empty(t, q.subqueryFilter)

	// query
	query, args := q.buildQuery(req)
	assert.NotEmpty(t, query)
	assert.Len(t, args, 5)
	assert.Equal(t, uint64(1), args[0])
	assert.Equal(t, "2026-01-01", args[1])
	assert.Equal(t, "2026-01-31", args[2])
	assert.Equal(t, uint64(3), args[3])
	assert.Equal(t, uint64(3), args[4])

	// result
	assert.Len(t, r.Results, 1)
	assert.Len(t, r.Results[0].DimensionValues, 25)
	assert.Empty(t, r.Results[0].MetricValues)

	// result row 0
	assert.Equal(t, time.Date(2026, 1, 2, 9, 25, 30, 1000000, time.UTC), r.Results[0].DimensionValues[0])
	assert.Equal(t, "Contact Button", r.Results[0].DimensionValues[1])
	assert.Equal(t, `{"label":"Get in touch","position":"text","price":67.9}`, r.Results[0].DimensionValues[2])
	assert.Equal(t, "/landing", r.Results[0].DimensionValues[3])
	assert.Equal(t, "Landing", r.Results[0].DimensionValues[4])
	assert.Equal(t, "example.com", r.Results[0].DimensionValues[5])
	assert.Equal(t, "en", r.Results[0].DimensionValues[6])
	assert.Equal(t, "us", r.Results[0].DimensionValues[7])
	assert.Equal(t, "Virginia", r.Results[0].DimensionValues[8])
	assert.Equal(t, "Ashburn", r.Results[0].DimensionValues[9])
	assert.Empty(t, r.Results[0].DimensionValues[10])
	assert.Empty(t, r.Results[0].DimensionValues[11])
	assert.Empty(t, r.Results[0].DimensionValues[12])
	assert.Equal(t, pkg.OSiOS, r.Results[0].DimensionValues[13])
	assert.Equal(t, "16", r.Results[0].DimensionValues[14])
	assert.Equal(t, pkg.BrowserChrome, r.Results[0].DimensionValues[15])
	assert.Equal(t, "141", r.Results[0].DimensionValues[16])
	assert.Equal(t, pkg.PlatformMobile, r.Results[0].DimensionValues[17])
	assert.Equal(t, "Full HD", r.Results[0].DimensionValues[18])
	assert.Empty(t, r.Results[0].DimensionValues[19])
	assert.Empty(t, r.Results[0].DimensionValues[20])
	assert.Empty(t, r.Results[0].DimensionValues[21])
	assert.Empty(t, r.Results[0].DimensionValues[22])
	assert.Empty(t, r.Results[0].DimensionValues[23])
	assert.Empty(t, r.Results[0].DimensionValues[24])
}

func TestQueryComparison(t *testing.T) {
	loadTestData(t, []string{
		"scenario",
		"simple bounced + event (non-interactive)",
		"simple",
		"three page views + event",
		"referrer reset",
	})
	q, _, _ := newQuery()
	req := request.Request{
		SiteID: 1,
		Period: request.Period{
			From:     time.Date(2026, time.January, 2, 0, 0, 0, 0, time.UTC),
			To:       time.Date(2026, time.January, 2, 0, 0, 0, 0, time.UTC),
			Timezone: time.UTC,
			Compare: &request.ComparePeriod{
				From: time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC),
				To:   time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC),
			},
		},
		Dimensions: []dimensions.Dimension{
			dimensions.Day{},
		},
		Metrics: []metrics.Metric{
			metrics.Visitors{},
			metrics.PageViews{},
			metrics.Sessions{},
			metrics.Bounces{},
			metrics.BounceRate{},
			metrics.AvgSessionDuration{},
		},
		OrderBy: []request.OrderBy{
			{
				Dimension: dimensions.Day{},
				Direction: request.DirectionASC,
			},
		},
	}

	// tables
	r := q.Run(req)
	assert.Empty(t, r.Meta.Errors)

	// result dimensions
	assert.Len(t, r.Results, 1)
	assert.Equal(t, time.Date(2026, time.January, 2, 0, 0, 0, 0, time.UTC), r.Results[0].DimensionValues[0])

	// result row
	assert.Equal(t, uint64(2), r.Results[0].MetricValues[0])
	assert.Equal(t, uint64(5), r.Results[0].MetricValues[1])
	assert.Equal(t, uint64(3), r.Results[0].MetricValues[2])
	assert.Equal(t, uint64(2), r.Results[0].MetricValues[3])
	assert.InDelta(t, 0.6666, r.Results[0].MetricValues[4], 0.001)
	assert.InDelta(t, 180, r.Results[0].MetricValues[5], 0.001)

	// compare result row
	assert.Equal(t, uint64(2), r.Results[0].CompareMetricValues[0])
	assert.Equal(t, uint64(3), r.Results[0].CompareMetricValues[1])
	assert.Equal(t, uint64(2), r.Results[0].CompareMetricValues[2])
	assert.Equal(t, uint64(1), r.Results[0].CompareMetricValues[3])
	assert.InDelta(t, 0.5, r.Results[0].CompareMetricValues[4], 0.001)
	assert.InDelta(t, 300, r.Results[0].CompareMetricValues[5], 0.001)
}

func TestQueryFunnel(t *testing.T) {
	loadTestData(t, []string{
		"three page views + event",
	})
	q, _, _ := newQuery()
	r := q.Funnel(request.FunnelRequest{
		SiteID: 1,
		Period: request.Period{
			From:     time.Date(2026, time.January, 2, 0, 0, 0, 0, time.UTC),
			To:       time.Date(2026, time.January, 2, 0, 0, 0, 0, time.UTC),
			Timezone: time.UTC,
		},
		Filter: [][]request.Filter{
			{
				{
					Dimension: dimensions.EntryPath{},
					Values:    []any{"/landing"},
				},
			},
			{
				{
					Dimension: dimensions.Event{},
					Values:    []any{"Contact Button"},
				},
			},
			{
				{
					Dimension: dimensions.Event{},
					Values:    []any{"Contact Button"}, // same as before -> skip
				},
			},
			{
				{
					Dimension: dimensions.Path{},
					Values:    []any{"/about"},
				},
			},
		},
	})
	assert.Empty(t, r.Meta.Errors)
	assert.Len(t, r.Steps, 4)

	// step 1
	assert.Equal(t, uint8(1), r.Steps[0].Step)
	assert.Equal(t, uint64(1), r.Steps[0].Visitors)
	assert.Equal(t, float64(1), r.Steps[0].RelativeVisitors)
	assert.Equal(t, uint64(0), r.Steps[0].PreviousVisitors)
	assert.Equal(t, float64(0), r.Steps[0].RelativePreviousVisitors)
	assert.Equal(t, uint64(0), r.Steps[0].Dropped)
	assert.Equal(t, float64(0), r.Steps[0].DropOff)

	// step 2
	assert.Equal(t, uint8(2), r.Steps[1].Step)
	assert.Equal(t, uint64(1), r.Steps[1].Visitors)
	assert.Equal(t, float64(1), r.Steps[1].RelativeVisitors)
	assert.Equal(t, uint64(1), r.Steps[1].PreviousVisitors)
	assert.Equal(t, float64(1), r.Steps[1].RelativePreviousVisitors)
	assert.Equal(t, uint64(0), r.Steps[1].Dropped)
	assert.Equal(t, float64(0), r.Steps[1].DropOff)

	// step 3
	assert.Equal(t, uint8(3), r.Steps[2].Step)
	assert.Equal(t, uint64(1), r.Steps[2].Visitors)
	assert.Equal(t, float64(1), r.Steps[2].RelativeVisitors)
	assert.Equal(t, uint64(1), r.Steps[2].PreviousVisitors)
	assert.Equal(t, float64(1), r.Steps[2].RelativePreviousVisitors)
	assert.Equal(t, uint64(0), r.Steps[2].Dropped)
	assert.Equal(t, float64(0), r.Steps[2].DropOff)

	// step 4
	assert.Equal(t, uint8(4), r.Steps[3].Step)
	assert.Equal(t, uint64(0), r.Steps[3].Visitors)
	assert.Equal(t, float64(0), r.Steps[3].RelativeVisitors)
	assert.Equal(t, uint64(1), r.Steps[3].PreviousVisitors)
	assert.Equal(t, float64(1), r.Steps[3].RelativePreviousVisitors)
	assert.Equal(t, uint64(1), r.Steps[3].Dropped)
	assert.Equal(t, float64(1), r.Steps[3].DropOff)
}

func TestQueryFunnelSteps(t *testing.T) {
	loadTestData(t, []string{
		"funnel steps",
	})
	q, _, _ := newQuery()
	r := q.Funnel(request.FunnelRequest{
		SiteID: 1,
		Period: request.Period{
			From:     time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC),
			To:       time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC),
			Timezone: time.UTC,
		},
		Filter: [][]request.Filter{
			{
				{
					Dimension: dimensions.EntryPath{},
					Values:    []any{"/"},
				},
			},
			{
				{
					Dimension: dimensions.Path{},
					Values:    []any{"/checkout"},
				},
			},
			{
				{
					Dimension: dimensions.ExitPath{},
					Values:    []any{"/complete"},
				},
			},
		},
	})
	assert.Empty(t, r.Meta.Errors)
	assert.Len(t, r.Steps, 3)

	// step 1
	assert.Equal(t, uint8(1), r.Steps[0].Step)
	assert.Equal(t, uint64(3), r.Steps[0].Visitors)
	assert.Equal(t, float64(1), r.Steps[0].RelativeVisitors)
	assert.Equal(t, uint64(0), r.Steps[0].PreviousVisitors)
	assert.Equal(t, float64(0), r.Steps[0].RelativePreviousVisitors)
	assert.Equal(t, uint64(0), r.Steps[0].Dropped)
	assert.Equal(t, float64(0), r.Steps[0].DropOff)

	// step 2
	assert.Equal(t, uint8(2), r.Steps[1].Step)
	assert.Equal(t, uint64(2), r.Steps[1].Visitors)
	assert.InDelta(t, 0.6666, r.Steps[1].RelativeVisitors, 0.001)
	assert.Equal(t, uint64(3), r.Steps[1].PreviousVisitors)
	assert.InDelta(t, 1, r.Steps[1].RelativePreviousVisitors, 0.001)
	assert.Equal(t, uint64(1), r.Steps[1].Dropped)
	assert.InDelta(t, 0.3333, r.Steps[1].DropOff, 0.001)

	// step 3
	assert.Equal(t, uint8(3), r.Steps[2].Step)
	assert.Equal(t, uint64(1), r.Steps[2].Visitors)
	assert.InDelta(t, 0.3333, r.Steps[2].RelativeVisitors, 0.001)
	assert.Equal(t, uint64(2), r.Steps[2].PreviousVisitors)
	assert.InDelta(t, 0.6666, r.Steps[2].RelativePreviousVisitors, 0.001)
	assert.Equal(t, uint64(1), r.Steps[2].Dropped)
	assert.InDelta(t, 0.5, r.Steps[2].DropOff, 0.001)
}

func TestQueryFunnelStepsOrder(t *testing.T) {
	loadTestData(t, []string{
		"funnel steps",
	})
	q, _, _ := newQuery()
	r := q.Funnel(request.FunnelRequest{
		SiteID: 1,
		Period: request.Period{
			From:     time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC),
			To:       time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC),
			Timezone: time.UTC,
		},
		Filter: [][]request.Filter{
			{
				{
					Dimension: dimensions.EntryPath{},
					Values:    []any{"/"},
				},
			},
			{
				{
					Dimension: dimensions.Path{},
					Values:    []any{"/complete"},
				},
			},
			{
				{
					Dimension: dimensions.Path{},
					Values:    []any{"/checkout"},
				},
			},
		},
	})
	assert.Empty(t, r.Meta.Errors)
	assert.Len(t, r.Steps, 3)

	// step 1
	assert.Equal(t, uint8(1), r.Steps[0].Step)
	assert.Equal(t, uint64(3), r.Steps[0].Visitors)
	assert.Equal(t, float64(1), r.Steps[0].RelativeVisitors)
	assert.Equal(t, uint64(0), r.Steps[0].PreviousVisitors)
	assert.Equal(t, float64(0), r.Steps[0].RelativePreviousVisitors)
	assert.Equal(t, uint64(0), r.Steps[0].Dropped)
	assert.Equal(t, float64(0), r.Steps[0].DropOff)

	// step 2
	assert.Equal(t, uint8(2), r.Steps[1].Step)
	assert.Equal(t, uint64(1), r.Steps[1].Visitors)
	assert.InDelta(t, 0.3333, r.Steps[1].RelativeVisitors, 0.001)
	assert.Equal(t, uint64(3), r.Steps[1].PreviousVisitors)
	assert.InDelta(t, 1, r.Steps[1].RelativePreviousVisitors, 0.001)
	assert.Equal(t, uint64(2), r.Steps[1].Dropped)
	assert.InDelta(t, 0.6666, r.Steps[1].DropOff, 0.001)

	// step 3
	assert.Equal(t, uint8(3), r.Steps[2].Step)
	assert.Equal(t, uint64(0), r.Steps[2].Visitors)
	assert.InDelta(t, 0, r.Steps[2].RelativeVisitors, 0.001)
	assert.Equal(t, uint64(1), r.Steps[2].PreviousVisitors)
	assert.InDelta(t, 0.3333, r.Steps[2].RelativePreviousVisitors, 0.001)
	assert.Equal(t, uint64(1), r.Steps[2].Dropped)
	assert.InDelta(t, 1, r.Steps[2].DropOff, 0.001)
}

func TestQueryFunnelStepEvent(t *testing.T) {
	loadTestData(t, []string{
		"funnel steps",
	})
	q, _, _ := newQuery()
	r := q.Funnel(request.FunnelRequest{
		SiteID: 1,
		Period: request.Period{
			From:     time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC),
			To:       time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC),
			Timezone: time.UTC,
		},
		Filter: [][]request.Filter{
			{
				{
					Dimension: dimensions.EntryPath{},
					Values:    []any{"/"},
				},
			},
			{
				{
					Dimension: dimensions.Path{},
					Values:    []any{"/checkout"},
				},
			},
			{
				{
					Dimension: dimensions.ExitPath{},
					Values:    []any{"/complete"},
				},
			},
			{
				{
					Dimension: dimensions.Event{},
					Values:    []any{"Checkout Completed"},
				},
			},
		},
	})
	assert.Empty(t, r.Meta.Errors)
	assert.Len(t, r.Steps, 4)

	// step 1
	assert.Equal(t, uint8(1), r.Steps[0].Step)
	assert.Equal(t, uint64(3), r.Steps[0].Visitors)
	assert.Equal(t, float64(1), r.Steps[0].RelativeVisitors)
	assert.Equal(t, uint64(0), r.Steps[0].PreviousVisitors)
	assert.Equal(t, float64(0), r.Steps[0].RelativePreviousVisitors)
	assert.Equal(t, uint64(0), r.Steps[0].Dropped)
	assert.Equal(t, float64(0), r.Steps[0].DropOff)

	// step 2
	assert.Equal(t, uint8(2), r.Steps[1].Step)
	assert.Equal(t, uint64(2), r.Steps[1].Visitors)
	assert.InDelta(t, 0.6666, r.Steps[1].RelativeVisitors, 0.001)
	assert.Equal(t, uint64(3), r.Steps[1].PreviousVisitors)
	assert.InDelta(t, 1, r.Steps[1].RelativePreviousVisitors, 0.001)
	assert.Equal(t, uint64(1), r.Steps[1].Dropped)
	assert.InDelta(t, 0.3333, r.Steps[1].DropOff, 0.001)

	// step 3
	assert.Equal(t, uint8(3), r.Steps[2].Step)
	assert.Equal(t, uint64(1), r.Steps[2].Visitors)
	assert.InDelta(t, 0.3333, r.Steps[2].RelativeVisitors, 0.001)
	assert.Equal(t, uint64(2), r.Steps[2].PreviousVisitors)
	assert.InDelta(t, 0.6666, r.Steps[2].RelativePreviousVisitors, 0.001)
	assert.Equal(t, uint64(1), r.Steps[2].Dropped)
	assert.InDelta(t, 0.5, r.Steps[2].DropOff, 0.001)

	// step 4
	assert.Equal(t, uint8(4), r.Steps[3].Step)
	assert.Equal(t, uint64(1), r.Steps[3].Visitors)
	assert.InDelta(t, 0.3333, r.Steps[3].RelativeVisitors, 0.001)
	assert.Equal(t, uint64(1), r.Steps[3].PreviousVisitors)
	assert.InDelta(t, 0.3333, r.Steps[3].RelativePreviousVisitors, 0.001)
	assert.Equal(t, uint64(0), r.Steps[3].Dropped)
	assert.InDelta(t, 0, r.Steps[3].DropOff, 0.001)
}

func TestQueryFunnelExitPathCollapsedSession(t *testing.T) {
	saveFunnelSessionUpdates(t)
	q, _, _ := newQuery()

	for _, exitPath := range []string{"/", "/pricing"} {
		r := q.Funnel(funnelSessionUpdatesRequest(t, []request.Filter{
			{
				Dimension: dimensions.ExitPath{},
				Values:    []any{exitPath},
			},
		}))
		assert.Empty(t, r.Meta.Errors)
		assert.Len(t, r.Steps, 2)
		assert.Equal(t, uint64(1), r.Steps[0].Visitors)
		assert.Equal(t, uint64(0), r.Steps[1].Visitors, exitPath)
	}

	r := q.Funnel(funnelSessionUpdatesRequest(t, []request.Filter{
		{
			Dimension: dimensions.ExitPath{},
			Values:    []any{"/signup"},
		},
	}))
	assert.Empty(t, r.Meta.Errors)
	assert.Len(t, r.Steps, 2)
	assert.Equal(t, uint64(1), r.Steps[0].Visitors)
	assert.Equal(t, uint64(1), r.Steps[1].Visitors)
}

func TestQueryFunnelExitPathCollapsedSessionAfterPath(t *testing.T) {
	saveFunnelSessionUpdates(t)
	q, _, _ := newQuery()
	r := q.Funnel(funnelSessionUpdatesRequest(t,
		[]request.Filter{
			{
				Dimension: dimensions.Path{},
				Values:    []any{"/pricing"},
			},
		},
		[]request.Filter{
			{
				Dimension: dimensions.ExitPath{},
				Values:    []any{"/pricing"},
			},
		},
	))
	assert.Empty(t, r.Meta.Errors)
	assert.Len(t, r.Steps, 3)
	assert.Equal(t, uint64(1), r.Steps[0].Visitors)
	assert.Equal(t, uint64(1), r.Steps[1].Visitors)
	assert.Equal(t, uint64(0), r.Steps[2].Visitors)
}

func TestQueryFunnelExitTitleCollapsedSession(t *testing.T) {
	saveFunnelSessionUpdates(t)
	q, _, _ := newQuery()
	r := q.Funnel(funnelSessionUpdatesRequest(t,
		[]request.Filter{
			{
				Dimension: dimensions.Path{},
				Values:    []any{"/pricing"},
			},
		},
		[]request.Filter{
			{
				Dimension: dimensions.ExitTitle{},
				Values:    []any{"Pricing"},
			},
		},
	))
	assert.Empty(t, r.Meta.Errors)
	assert.Len(t, r.Steps, 3)
	assert.Equal(t, uint64(1), r.Steps[1].Visitors)
	assert.Equal(t, uint64(0), r.Steps[2].Visitors)
}

func TestBuildQueryFilterJSONPath(t *testing.T) {
	input := []string{
		"field",
		"foo.bar",
		"foo.0.bar.9",
		"361",
		"361.0",
	}
	result := []string{
		`."field"`,
		`."foo"."bar"`,
		`."foo"[1]."bar"[10]`,
		`."361"`,
		`."361"[1]`,
	}
	q, _, _ := newQuery()

	for i, in := range input {
		assert.Equal(t, result[i], q.buildQueryFilterJSONPath(in))
	}
}

func TestQueryCRFilterEvent(t *testing.T) {
	loadTestData(t, []string{
		"scenario",
		"simple bounced + event (non-interactive)",
		"simple",
		"three page views + event",
		"referrer reset",
	})
	q, from, to := newQuery()
	req := request.Request{
		SiteID: 1,
		Period: request.Period{
			From:     from,
			To:       to,
			Timezone: time.UTC,
		},
		Metrics: []metrics.Metric{
			metrics.Visitors{},
			metrics.PageViews{},
			metrics.CR{},
		},
		OrderBy: []request.OrderBy{
			{Metric: metrics.Visitors{}},
		},
		Filter: []request.Filter{
			{
				Operator:  request.OperatorMatches,
				Dimension: dimensions.Path{},
				Values:    []any{"^\\/.*$"},
			},
			{
				Dimension: dimensions.Event{},
				Values:    []any{"Contact Button"},
			},
		},
	}
	assert.Empty(t, req.Validate())

	// tables
	r := q.Run(req)
	assert.Empty(t, r.Meta.Errors)
	assert.Equal(t, pkg.TablePageViews, q.primaryTable)
	assert.Empty(t, q.joinTable)
	assert.Len(t, q.primaryFilter, 1)
	assert.Len(t, q.subqueryFilter, 1)

	// query
	query, args := q.buildQuery(req)
	assert.NotEmpty(t, query)
	assert.Len(t, args, 11)
	assert.Equal(t, uint64(1), args[0])
	assert.Equal(t, "2026-01-01", args[1])
	assert.Equal(t, "2026-01-31", args[2])
	assert.Equal(t, uint64(1), args[3])
	assert.Equal(t, "2026-01-01", args[4])
	assert.Equal(t, "2026-01-31", args[5])
	assert.Equal(t, "^\\/.*$", args[6])
	assert.Equal(t, uint64(1), args[7])
	assert.Equal(t, "2026-01-01", args[8])
	assert.Equal(t, "2026-01-31", args[9])
	assert.Equal(t, "Contact Button", args[10])

	// result
	assert.Len(t, r.Results, 1)
	assert.Empty(t, r.Results[0].DimensionValues)
	assert.Len(t, r.Results[0].MetricValues, 3)

	// result metrics
	assert.Equal(t, uint64(3), r.Results[0].MetricValues[0])
	assert.Equal(t, uint64(5), r.Results[0].MetricValues[1])
	assert.Equal(t, 0.75, r.Results[0].MetricValues[2])
}

func TestQueryCRFilterReferrer(t *testing.T) {
	loadTestData(t, []string{
		"scenario",
		"simple bounced + event (non-interactive)",
		"simple",
		"three page views + event",
		"referrer reset",
	})
	q, from, to := newQuery()
	req := request.Request{
		SiteID: 1,
		Period: request.Period{
			From:     from,
			To:       to,
			Timezone: time.UTC,
		},
		Metrics: []metrics.Metric{
			metrics.Visitors{},
			metrics.PageViews{},
			metrics.CR{},
		},
		OrderBy: []request.OrderBy{
			{Metric: metrics.Visitors{}},
		},
		Filter: []request.Filter{
			{
				Operator:  request.OperatorMatches,
				Dimension: dimensions.Path{},
				Values:    []any{"^\\/.*$"},
			},
			{
				Dimension: dimensions.Referrer{},
				Values:    []any{"https://google.com"},
			},
		},
	}
	assert.Empty(t, req.Validate())

	// tables
	r := q.Run(req)
	assert.Empty(t, r.Meta.Errors)
	assert.Equal(t, pkg.TablePageViews, q.primaryTable)
	assert.Empty(t, q.joinTable)
	assert.Len(t, q.primaryFilter, 2)
	assert.Empty(t, q.subqueryFilter)

	// query
	query, args := q.buildQuery(req)
	assert.NotEmpty(t, query)
	assert.Len(t, args, 8)
	assert.Equal(t, uint64(1), args[0])
	assert.Equal(t, "2026-01-01", args[1])
	assert.Equal(t, "2026-01-31", args[2])
	assert.Equal(t, uint64(1), args[3])
	assert.Equal(t, "2026-01-01", args[4])
	assert.Equal(t, "2026-01-31", args[5])
	assert.Equal(t, "^\\/.*$", args[6])
	assert.Equal(t, "https://google.com", args[7])

	// result
	assert.Len(t, r.Results, 1)
	assert.Empty(t, r.Results[0].DimensionValues)
	assert.Len(t, r.Results[0].MetricValues, 3)

	// result metrics
	assert.Equal(t, uint64(2), r.Results[0].MetricValues[0])
	assert.Equal(t, uint64(3), r.Results[0].MetricValues[1])
	assert.Equal(t, 0.5, r.Results[0].MetricValues[2])
}

func TestQueryTimezone(t *testing.T) {
	loadTestData(t, []string{
		"hourly timezone",
	})
	q, _, _ := newQuery()
	tz, err := timezone.Load("CET")
	assert.NoError(t, err)
	assert.NotNil(t, tz)
	from := time.Date(2026, time.January, 16, 0, 0, 0, 0, time.UTC)
	req := request.Request{
		SiteID: 1,
		Period: request.Period{
			From:     from,
			To:       from,
			Timezone: tz,
		},
		Dimensions: []dimensions.Dimension{
			dimensions.Hour{},
		},
		Metrics: []metrics.Metric{
			metrics.Visitors{},
		},
		OrderBy: []request.OrderBy{
			{
				Dimension: dimensions.Hour{},
				Direction: request.DirectionASC,
			},
		},
	}
	req.Validate()

	// tables
	r := q.Run(req)
	assert.Empty(t, r.Meta.Errors)
	assert.Equal(t, pkg.TableSessions, q.primaryTable)
	assert.Empty(t, q.primaryFilter)
	assert.Empty(t, q.subqueryFilter)

	// query
	query, args := q.buildQuery(req)
	assert.NotEmpty(t, query)
	assert.Len(t, args, 4)
	assert.Equal(t, uint64(1), args[0])
	assert.Equal(t, "2026-01-16", args[1])
	assert.Equal(t, "2026-01-16 00:00:00", args[2])
	assert.Equal(t, "2026-01-16 00:00:00", args[3])

	// result dimensions
	assert.Len(t, r.Results, 24)

	for i, result := range r.Results {
		assert.Equal(t, i, result.DimensionValues[0].(time.Time).Hour())
	}

	// result metrics
	for i, result := range r.Results {
		if i == 2 || i == 13 {
			assert.Equal(t, uint64(1), result.MetricValues[0])
		} else {
			assert.Equal(t, uint64(0), result.MetricValues[0])
		}
	}
}

func TestQueryPattern(t *testing.T) {
	loadTestData(t, []string{
		"simple bounced + event (non-interactive)",
		"simple",
		"three page views + event",
		"referrer reset",
	})
	q, from, _ := newQuery()
	tz, err := timezone.Load("CET")
	assert.NoError(t, err)
	assert.NotNil(t, tz)
	from = from.Add(time.Hour * 34)
	to := from.Add(time.Hour)
	req := request.Request{
		SiteID: 1,
		Period: request.Period{
			From:        from,
			To:          to,
			Timezone:    tz,
			IncludeTime: true,
		},
		Metrics: []metrics.Metric{
			metrics.Visitors{},
		},
		Dimensions: []dimensions.Dimension{
			dimensions.Minute{},
		},
		Filter: []request.Filter{
			{
				Dimension: dimensions.Path{},
				Operator:  request.OperatorMatches,
				Values:    []any{"\\/l.*"},
			},
		},
		OrderBy: []request.OrderBy{
			{
				Dimension: dimensions.Minute{},
				Direction: request.DirectionASC,
			},
		},
	}
	req.Validate()

	// tables
	r := q.Run(req)
	assert.Empty(t, r.Meta.Errors)
	assert.Equal(t, pkg.TableSessions, q.primaryTable)
	assert.Empty(t, q.primaryFilter)
	assert.Len(t, q.subqueryFilter, 1)

	// query
	query, args := q.buildQuery(req)
	assert.NotEmpty(t, query)
	assert.Len(t, args, 9)
	assert.Equal(t, uint64(1), args[0])
	assert.Equal(t, "2026-01-02 10:00:00", args[1])
	assert.Equal(t, "2026-01-02 11:00:00", args[2])
	assert.Equal(t, uint64(1), args[3])
	assert.Equal(t, "2026-01-02 10:00:00", args[4])
	assert.Equal(t, "2026-01-02 11:00:00", args[5])
	assert.Equal(t, "\\/l.*", args[6])
	assert.Equal(t, "2026-01-02 10:00:00", args[7])
	assert.Equal(t, "2026-01-02 11:00:00", args[8])

	// result rows
	assert.Len(t, r.Results, 60)

	for i, result := range r.Results {
		if i == 28 {
			assert.Equal(t, uint64(1), result.MetricValues[0], i)
		} else {
			assert.Equal(t, uint64(0), result.MetricValues[0], i)
		}
	}
}

func TestQueryImportedTable(t *testing.T) {
	q, from, to := newQuery()
	req := request.Request{
		SiteID: 1,
		Period: request.Period{
			From:          from,
			To:            to,
			ImportedUntil: from.Add(time.Hour * 24 * 15),
		},
		Metrics: []metrics.Metric{
			metrics.Visitors{},
			metrics.Sessions{},
			metrics.Bounces{},
			metrics.RelativeVisitors{},
			metrics.BounceRate{},
		},
		Dimensions: []dimensions.Dimension{
			dimensions.Day{},
			dimensions.Referrer{},
		},
		Options: &request.Options{
			IncludeImportedStatistics: true,
		},
	}
	req.Validate()
	r := q.Run(req)
	assert.Empty(t, r.Meta.Errors)
	assert.Equal(t, pkg.TableSessions, q.primaryTable)
	assert.Empty(t, q.primaryFilter)
	assert.Equal(t, pkg.TableImportedReferrer, q.importedTable)
	assert.Empty(t, q.subqueryFilter)
}

func TestQueryImportedReferrer(t *testing.T) {
	loadTestData(t, []string{
		"simple",
		"imported referrer",
	})
	q, from, to := newQuery()
	req := request.Request{
		SiteID: 1,
		Period: request.Period{
			From:          from.Add(time.Hour * 24 * -3),
			To:            to,
			ImportedUntil: from,
		},
		Metrics: []metrics.Metric{
			metrics.Visitors{},
			metrics.Sessions{},
			metrics.Bounces{},
			metrics.RelativeVisitors{},
			metrics.BounceRate{},
		},
		Dimensions: []dimensions.Dimension{
			dimensions.Referrer{},
		},
		OrderBy: []request.OrderBy{
			{
				Metric:    metrics.Visitors{},
				Direction: request.DirectionDESC,
			},
		},
		Options: &request.Options{
			IncludeImportedStatistics: true,
		},
	}
	req.Validate()

	// tables
	r := q.Run(req)
	assert.Empty(t, r.Meta.Errors)
	assert.Equal(t, pkg.TableSessions, q.primaryTable)
	assert.Empty(t, q.primaryFilter)
	assert.Equal(t, pkg.TableImportedReferrer, q.importedTable)
	assert.Empty(t, q.subqueryFilter)
	assert.Len(t, r.Results, 2)

	// result row 0
	assert.Equal(t, uint64(12), r.Results[0].MetricValues[0])
	assert.Equal(t, uint64(17), r.Results[0].MetricValues[1])
	assert.Equal(t, uint64(5), r.Results[0].MetricValues[2])
	assert.InDelta(t, 0.923, r.Results[0].MetricValues[3], 0.001)
	assert.InDelta(t, 0.294, r.Results[0].MetricValues[4], 0.001)
	assert.Equal(t, "https://google.com", r.Results[0].DimensionValues[0])

	// result row 1
	assert.Equal(t, uint64(1), r.Results[1].MetricValues[0])
	assert.Equal(t, uint64(1), r.Results[1].MetricValues[1])
	assert.Equal(t, uint64(1), r.Results[1].MetricValues[2])
	assert.InDelta(t, 0.076, r.Results[1].MetricValues[3], 0.001)
	assert.Equal(t, float64(1), r.Results[1].MetricValues[4])
	assert.Equal(t, "https://duckduckgo.com", r.Results[1].DimensionValues[0])
}

func TestQueryImportedEntryPages(t *testing.T) {
	loadTestData(t, []string{
		"simple",
		"imported referrer",
	})
	q, from, to := newQuery()
	req := request.Request{
		SiteID: 1,
		Period: request.Period{
			From:          from.Add(time.Hour * 24 * -3),
			To:            to,
			ImportedUntil: from,
		},
		Metrics: []metrics.Metric{
			metrics.Entries{},
			metrics.EntryRate{},
			metrics.Visitors{},
			metrics.Sessions{},
			metrics.AvgTimeOnPage{},
		},
		Dimensions: []dimensions.Dimension{
			dimensions.EntryPath{},
		},
		OrderBy: []request.OrderBy{
			{
				Metric:    metrics.Visitors{},
				Direction: request.DirectionDESC,
			},
		},
		Options: &request.Options{
			IncludeImportedStatistics: true,
		},
	}
	req.Validate()

	// tables
	r := q.Run(req)
	assert.Empty(t, r.Meta.Errors)
	assert.Equal(t, pkg.TableSessions, q.primaryTable)
	assert.Empty(t, q.primaryFilter)
	assert.Equal(t, pkg.TableImportedEntryPage, q.importedTable)
	assert.Empty(t, q.subqueryFilter)
	assert.Len(t, r.Results, 1)

	// result row
	assert.Equal(t, uint64(1), r.Results[0].MetricValues[0])
	assert.Equal(t, float64(1), r.Results[0].MetricValues[1])
	assert.Equal(t, uint64(1), r.Results[0].MetricValues[2])
	assert.Equal(t, uint64(1), r.Results[0].MetricValues[3])
	assert.InDelta(t, 300, r.Results[0].MetricValues[4], 0.001)
	assert.Equal(t, "/", r.Results[0].DimensionValues[0])
}

func TestQueryImportedExitPages(t *testing.T) {
	loadTestData(t, []string{
		"simple",
		"imported referrer",
	})
	q, from, to := newQuery()
	req := request.Request{
		SiteID: 1,
		Period: request.Period{
			From:          from.Add(time.Hour * 24 * -3),
			To:            to,
			ImportedUntil: from,
		},
		Metrics: []metrics.Metric{
			metrics.Exits{},
			metrics.ExitRate{},
			metrics.Visitors{},
			metrics.Sessions{},
		},
		Dimensions: []dimensions.Dimension{
			dimensions.ExitPath{},
		},
		OrderBy: []request.OrderBy{
			{
				Metric:    metrics.Visitors{},
				Direction: request.DirectionDESC,
			},
		},
		Options: &request.Options{
			IncludeImportedStatistics: true,
		},
	}
	req.Validate()

	// tables
	r := q.Run(req)
	assert.Empty(t, r.Meta.Errors)
	assert.Equal(t, pkg.TableSessions, q.primaryTable)
	assert.Empty(t, q.primaryFilter)
	assert.Equal(t, pkg.TableImportedExitPage, q.importedTable)
	assert.Empty(t, q.subqueryFilter)
	assert.Len(t, r.Results, 1)

	// result row
	assert.Equal(t, uint64(1), r.Results[0].MetricValues[0])
	assert.Equal(t, float64(1), r.Results[0].MetricValues[1])
	assert.Equal(t, uint64(1), r.Results[0].MetricValues[2])
	assert.Equal(t, uint64(1), r.Results[0].MetricValues[3])
	assert.Equal(t, "/pricing", r.Results[0].DimensionValues[0])
}

func TestQueryImportedPageViews(t *testing.T) {
	loadTestData(t, []string{
		"simple",
		"imported visitors",
	})
	q, from, _ := newQuery()
	req := request.Request{
		SiteID: 1,
		Period: request.Period{
			From:          from.Add(time.Hour * 24 * -3),
			To:            time.Date(2026, time.January, 2, 0, 0, 0, 0, time.UTC),
			ImportedUntil: from,
		},
		Metrics: []metrics.Metric{
			metrics.PageViews{},
			metrics.RelativeViews{},
		},
		Dimensions: []dimensions.Dimension{
			dimensions.Day{},
		},
		OrderBy: []request.OrderBy{
			{
				Dimension: dimensions.Day{},
				Direction: request.DirectionASC,
			},
		},
		Options: &request.Options{
			IncludeImportedStatistics: true,
		},
	}
	req.Validate()

	// tables
	r := q.Run(req)
	assert.Empty(t, r.Meta.Errors)
	assert.Equal(t, pkg.TableSessions, q.primaryTable)
	assert.Empty(t, q.primaryFilter)
	assert.Equal(t, pkg.TableImportedVisitors, q.importedTable)
	assert.Empty(t, q.subqueryFilter)
	assert.Len(t, r.Results, 5)

	// result row 0
	assert.Equal(t, uint64(9), r.Results[0].MetricValues[0])
	assert.InDelta(t, 0.45, r.Results[0].MetricValues[1], 0.001)
	assert.Equal(t, time.Date(2025, time.December, 29, 0, 0, 0, 0, time.UTC), r.Results[0].DimensionValues[0])

	// result row 1
	assert.Equal(t, uint64(6), r.Results[1].MetricValues[0])
	assert.InDelta(t, 0.3, r.Results[1].MetricValues[1], 0.001)
	assert.Equal(t, time.Date(2025, time.December, 30, 0, 0, 0, 0, time.UTC), r.Results[1].DimensionValues[0])

	// result row 2
	assert.Equal(t, uint64(3), r.Results[2].MetricValues[0])
	assert.InDelta(t, 0.15, r.Results[2].MetricValues[1], 0.001)
	assert.Equal(t, time.Date(2025, time.December, 31, 0, 0, 0, 0, time.UTC), r.Results[2].DimensionValues[0])

	// result row 3
	assert.Equal(t, uint64(2), r.Results[3].MetricValues[0])
	assert.InDelta(t, 0.1, r.Results[3].MetricValues[1], 0.001)
	assert.Equal(t, time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC), r.Results[3].DimensionValues[0])

	// result row 4 (filled, the period ends on the 2nd)
	assert.Equal(t, uint64(0), r.Results[4].MetricValues[0])
	assert.Equal(t, time.Date(2026, time.January, 2, 0, 0, 0, 0, time.UTC), r.Results[4].DimensionValues[0])
}

func TestQueryImportedPagesJoin(t *testing.T) {
	loadTestData(t, []string{
		"simple",
	})
	assert.NoError(t, client.Exec(context.Background(), `INSERT INTO "imported_page" (client_id, date, path, visitors, views, sessions, bounces) VALUES `+
		`(1, '2025-12-30', '/', 4, 5, 4, 2), (1, '2025-12-31', '/pricing', 3, 3, 3, 3)`))
	q, from, to := newQuery()
	req := request.Request{
		SiteID: 1,
		Period: request.Period{
			From:          from.Add(time.Hour * 24 * -3),
			To:            to,
			ImportedUntil: from,
		},
		Metrics: []metrics.Metric{
			metrics.Visitors{},
			metrics.Sessions{},
			metrics.PageViews{},
			metrics.Bounces{},
			metrics.BounceRate{},
		},
		Dimensions: []dimensions.Dimension{
			dimensions.Path{},
		},
		OrderBy: []request.OrderBy{
			{
				Metric:    metrics.Visitors{},
				Direction: request.DirectionDESC,
			},
			{
				Dimension: dimensions.Path{},
				Direction: request.DirectionASC,
			},
		},
		Options: &request.Options{
			IncludeImportedStatistics: true,
		},
	}
	req.Validate()

	// the bounces are joined from the sessions table, imported statistics must be included in both queries
	r := q.Run(req)
	assert.Empty(t, r.Meta.Errors)
	assert.Equal(t, pkg.TablePageViews, q.primaryTable)
	assert.Equal(t, pkg.TableSessions, q.joinTable)
	assert.Equal(t, pkg.TableImportedPage, q.importedTable)
	assert.Len(t, r.Results, 2)
	assert.Equal(t, "/", r.Results[0].DimensionValues[0])
	assert.Equal(t, uint64(5), r.Results[0].MetricValues[0])
	assert.Equal(t, uint64(5), r.Results[0].MetricValues[1])
	assert.Equal(t, uint64(6), r.Results[0].MetricValues[2])
	assert.Equal(t, uint64(2), r.Results[0].MetricValues[3])
	assert.InDelta(t, 0.4, r.Results[0].MetricValues[4], 0.001)
	assert.Equal(t, "/pricing", r.Results[1].DimensionValues[0])
	assert.Equal(t, uint64(4), r.Results[1].MetricValues[0])
	assert.Equal(t, uint64(4), r.Results[1].MetricValues[1])
	assert.Equal(t, uint64(4), r.Results[1].MetricValues[2])
	assert.Equal(t, uint64(3), r.Results[1].MetricValues[3])
	assert.InDelta(t, 1, r.Results[1].MetricValues[4], 0.001)

	// filtered by path
	req.Filter = []request.Filter{
		{
			Operator:  request.OperatorIs,
			Dimension: dimensions.Path{},
			Values:    []any{"/pricing"},
		},
	}
	q, _, _ = newQuery()
	r = q.Run(req)
	assert.Empty(t, r.Meta.Errors)
	assert.Len(t, r.Results, 1)
	assert.Equal(t, "/pricing", r.Results[0].DimensionValues[0])
	assert.Equal(t, uint64(4), r.Results[0].MetricValues[0])
	assert.Equal(t, uint64(3), r.Results[0].MetricValues[3])
	assert.InDelta(t, 1, r.Results[0].MetricValues[4], 0.001)
}

func TestQueryImportedReferrerFiltered(t *testing.T) {
	loadTestData(t, []string{
		"simple",
		"imported referrer",
	})
	q, from, to := newQuery()
	req := request.Request{
		SiteID: 1,
		Period: request.Period{
			From:          from.Add(time.Hour * 24 * -3),
			To:            to,
			ImportedUntil: from,
		},
		Metrics: []metrics.Metric{
			metrics.Visitors{},
		},
		Dimensions: []dimensions.Dimension{
			dimensions.Referrer{},
		},
		Filter: []request.Filter{
			{
				Dimension: dimensions.Referrer{},
				Values:    []any{"https://duckduckgo.com"},
			},
		},
		OrderBy: []request.OrderBy{
			{
				Metric:    metrics.Visitors{},
				Direction: request.DirectionDESC,
			},
		},
		Options: &request.Options{
			IncludeImportedStatistics: true,
		},
	}
	req.Validate()

	// tables
	r := q.Run(req)
	assert.Empty(t, r.Meta.Errors)
	assert.Equal(t, pkg.TableSessions, q.primaryTable)
	assert.Len(t, q.primaryFilter, 1)
	assert.Equal(t, pkg.TableImportedReferrer, q.importedTable)
	assert.Empty(t, q.subqueryFilter)
	assert.Len(t, r.Results, 1)

	// result row
	assert.Equal(t, uint64(1), r.Results[0].MetricValues[0])
	assert.Equal(t, "https://duckduckgo.com", r.Results[0].DimensionValues[0])
}

func TestQueryImportedReferrerNativeNotRequired(t *testing.T) {
	loadTestData(t, []string{
		"simple",
		"imported referrer",
	})
	q, from, _ := newQuery()
	req := request.Request{
		SiteID: 1,
		Period: request.Period{
			From:          from.Add(time.Hour * 24 * -3),
			To:            from.Add(time.Hour * -24),
			ImportedUntil: from,
		},
		Metrics: []metrics.Metric{
			metrics.Visitors{},
			metrics.Sessions{},
			metrics.Bounces{},
			metrics.RelativeVisitors{},
			metrics.BounceRate{},
		},
		Dimensions: []dimensions.Dimension{
			dimensions.Referrer{},
		},
		OrderBy: []request.OrderBy{
			{
				Metric:    metrics.Visitors{},
				Direction: request.DirectionDESC,
			},
		},
		Options: &request.Options{
			IncludeImportedStatistics: true,
		},
	}
	req.Validate()

	// tables
	r := q.Run(req)
	assert.Empty(t, r.Meta.Errors)
	assert.Equal(t, pkg.TableSessions, q.primaryTable)
	assert.Empty(t, q.primaryFilter)
	assert.Equal(t, pkg.TableImportedReferrer, q.importedTable)
	assert.Empty(t, q.subqueryFilter)
	assert.Len(t, r.Results, 2)

	// result row 0
	assert.Equal(t, uint64(11), r.Results[0].MetricValues[0])
	assert.Equal(t, uint64(16), r.Results[0].MetricValues[1])
	assert.Equal(t, uint64(5), r.Results[0].MetricValues[2])
	assert.Equal(t, float64(1), r.Results[0].MetricValues[3])
	assert.Equal(t, 0.3125, r.Results[0].MetricValues[4])
	assert.Equal(t, "https://google.com", r.Results[0].DimensionValues[0])

	// result row 1
	assert.Equal(t, uint64(1), r.Results[1].MetricValues[0])
	assert.Equal(t, uint64(1), r.Results[1].MetricValues[1])
	assert.Equal(t, uint64(1), r.Results[1].MetricValues[2])
	assert.Equal(t, float64(1), r.Results[1].MetricValues[3])
	assert.Equal(t, float64(1), r.Results[1].MetricValues[4])
	assert.Equal(t, "https://duckduckgo.com", r.Results[1].DimensionValues[0])
}

func TestQueryBuildQueryImported(t *testing.T) {
	loadTestData(t, []string{
		"simple",
		"imported referrer",
	})
	q, from, to := newQuery()
	req := request.Request{
		SiteID: 1,
		Period: request.Period{
			From:          from.Add(time.Hour * 24 * -3),
			To:            to,
			ImportedUntil: from,
		},
		Metrics: []metrics.Metric{
			metrics.Visitors{},
			metrics.Sessions{},
			metrics.Bounces{},
			metrics.RelativeVisitors{},
			metrics.BounceRate{},
		},
		Dimensions: []dimensions.Dimension{
			dimensions.Referrer{},
		},
		Options: &request.Options{
			IncludeImportedStatistics: true,
		},
	}
	req.Validate()
	q.prepare(&req)
	query, args := q.buildQueryImported(req)
	assert.Equal(t, `SELECT toUInt64(sum(visitors)) visitors, toUInt64(sum(sessions)) sessions, toUInt64(sum(bounces)) bounces, toFloat64OrDefault(visitors / greatest(visitors, 1)) relative_visitors, toFloat64OrDefault(bounces / greatest(sessions, 1)) bounce_rate, referrer FROM "imported_referrer" WHERE "imported_referrer"."site_id" = ? AND "imported_referrer"."date" BETWEEN toDate(?) AND toDate(?) GROUP BY referrer `, query)
	assert.Len(t, args, 3)
	assert.Equal(t, uint64(1), args[0])
	assert.Equal(t, "2025-12-29", args[1])
	assert.Equal(t, "2026-01-31", args[2])
}

func TestQueryImportedReferrerFilterIncompatible(t *testing.T) {
	loadTestData(t, []string{
		"simple",
		"imported referrer",
	})
	q, from, to := newQuery()
	req := request.Request{
		SiteID: 1,
		Period: request.Period{
			From:          from.Add(time.Hour * 24 * -3),
			To:            to,
			ImportedUntil: from,
		},
		Metrics: []metrics.Metric{
			metrics.Visitors{},
		},
		Dimensions: []dimensions.Dimension{
			dimensions.Referrer{},
		},
		Filter: []request.Filter{
			{
				Dimension: dimensions.Country{},
				Values:    []any{"gb"},
			},
		},
		OrderBy: []request.OrderBy{
			{
				Metric:    metrics.Visitors{},
				Direction: request.DirectionDESC,
			},
		},
		Options: &request.Options{
			IncludeImportedStatistics: true,
		},
	}
	req.Validate()
	r := q.Run(req)
	assert.Len(t, r.Meta.Errors, 1)
	assert.Equal(t, errors.New("filter dimension 'country' cannot be used with imported statistics for the requested dimensions"), r.Meta.Errors[0])
}

func TestQueryImportedReferrerPeriod(t *testing.T) {
	loadTestData(t, []string{
		"simple",
		"imported referrer",
	})
	q, from, _ := newQuery()
	req := request.Request{
		SiteID: 1,
		Period: request.Period{
			From:          from.Add(time.Hour * 24 * -3),
			To:            time.Date(2026, time.January, 2, 0, 0, 0, 0, time.UTC),
			ImportedUntil: from,
		},
		Metrics: []metrics.Metric{
			metrics.Visitors{},
		},
		Dimensions: []dimensions.Dimension{
			dimensions.Day{},
			dimensions.Referrer{},
		},
		OrderBy: []request.OrderBy{
			{
				Dimension: dimensions.Day{},
				Direction: request.DirectionASC,
			},
			{
				Dimension: dimensions.Referrer{},
				Direction: request.DirectionASC,
			},
		},
		Options: &request.Options{
			IncludeImportedStatistics: true,
		},
	}
	req.Validate()

	// tables
	r := q.Run(req)
	assert.Empty(t, r.Meta.Errors)
	assert.Equal(t, pkg.TableSessions, q.primaryTable)
	assert.Empty(t, q.primaryFilter)
	assert.Equal(t, pkg.TableImportedReferrer, q.importedTable)
	assert.Empty(t, q.subqueryFilter)
	assert.Len(t, r.Results, 6)

	// result row 0
	assert.Equal(t, uint64(5), r.Results[0].MetricValues[0])
	assert.Equal(t, time.Date(2025, time.December, 29, 0, 0, 0, 0, time.UTC), r.Results[0].DimensionValues[0])
	assert.Equal(t, "https://google.com", r.Results[0].DimensionValues[1])

	// result row 1
	assert.Equal(t, uint64(1), r.Results[1].MetricValues[0])
	assert.Equal(t, time.Date(2025, time.December, 30, 0, 0, 0, 0, time.UTC), r.Results[1].DimensionValues[0])
	assert.Equal(t, "https://duckduckgo.com", r.Results[1].DimensionValues[1])

	// result row 2
	assert.Equal(t, uint64(1), r.Results[1].MetricValues[0])
	assert.Equal(t, time.Date(2025, time.December, 30, 0, 0, 0, 0, time.UTC), r.Results[1].DimensionValues[0])
	assert.Equal(t, "https://duckduckgo.com", r.Results[1].DimensionValues[1])

	// result row 3
	assert.Equal(t, uint64(1), r.Results[1].MetricValues[0])
	assert.Equal(t, time.Date(2025, time.December, 30, 0, 0, 0, 0, time.UTC), r.Results[1].DimensionValues[0])
	assert.Equal(t, "https://duckduckgo.com", r.Results[1].DimensionValues[1])

	// result row 4
	assert.Equal(t, uint64(1), r.Results[1].MetricValues[0])
	assert.Equal(t, time.Date(2025, time.December, 30, 0, 0, 0, 0, time.UTC), r.Results[1].DimensionValues[0])
	assert.Equal(t, "https://duckduckgo.com", r.Results[1].DimensionValues[1])

	// result row 5
	assert.Equal(t, uint64(1), r.Results[1].MetricValues[0])
	assert.Equal(t, time.Date(2025, time.December, 30, 0, 0, 0, 0, time.UTC), r.Results[1].DimensionValues[0])
	assert.Equal(t, "https://duckduckgo.com", r.Results[1].DimensionValues[1])
}

func TestQueryImportedCompare(t *testing.T) {
	loadTestData(t, []string{
		"simple",
		"imported referrer",
	})
	q, from, _ := newQuery()
	req := request.Request{
		SiteID: 1,
		Period: request.Period{
			From:          time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC),
			To:            time.Date(2026, time.January, 2, 0, 0, 0, 0, time.UTC),
			ImportedUntil: from,
			Compare: &request.ComparePeriod{
				From: time.Date(2025, time.December, 30, 0, 0, 0, 0, time.UTC),
				To:   time.Date(2025, time.December, 31, 0, 0, 0, 0, time.UTC),
			},
		},
		Metrics: []metrics.Metric{
			metrics.Visitors{},
		},
		Dimensions: []dimensions.Dimension{
			dimensions.Referrer{},
		},
		OrderBy: []request.OrderBy{
			{
				Metric:    metrics.Visitors{},
				Direction: request.DirectionASC,
			},
		},
		Options: &request.Options{
			IncludeImportedStatistics: true,
		},
	}
	req.Validate()

	// tables
	r := q.Run(req)
	assert.Empty(t, r.Meta.Errors)
	assert.Equal(t, pkg.TableSessions, q.primaryTable)
	assert.Empty(t, q.primaryFilter)
	assert.Equal(t, pkg.TableImportedReferrer, q.importedTable)
	assert.Empty(t, q.subqueryFilter)

	// results
	assert.Len(t, r.Results, 2)
	assert.Equal(t, uint64(1), r.Results[0].MetricValues[0])
	assert.Equal(t, uint64(0), r.Results[1].MetricValues[0])
	assert.Equal(t, uint64(6), r.Results[0].CompareMetricValues[0])
	assert.Equal(t, uint64(1), r.Results[1].CompareMetricValues[0])
	assert.Equal(t, "https://google.com", r.Results[0].DimensionValues[0])
	assert.Equal(t, "https://duckduckgo.com", r.Results[1].DimensionValues[0])
}

func TestQueryImportedEntryExitPagesOrderByMetric(t *testing.T) {
	db.CleanupDB(t, client)
	_, from, to := newQuery()

	for _, table := range []string{"imported_entry_page", "imported_exit_page"} {
		column := "entry_path"

		if table == "imported_exit_page" {
			column = "exit_path"
		}

		stmt, err := client.PrepareBatch(context.Background(), fmt.Sprintf(`INSERT INTO "%s" (client_id, date, %s, visitors, sessions)`, table, column))
		assert.NoError(t, err)
		assert.NoError(t, stmt.Append(uint64(1), from.Add(time.Hour*24*2), "/imported", uint32(3), uint32(4)))
		assert.NoError(t, stmt.Send())
	}

	for _, tc := range []struct {
		dimension dimensions.Dimension
		metrics   []metrics.Metric
	}{
		{
			dimension: dimensions.EntryPath{},
			metrics:   []metrics.Metric{metrics.Entries{}, metrics.EntryRate{}, metrics.Visitors{}, metrics.Sessions{}, metrics.AvgTimeOnPage{}},
		},
		{
			dimension: dimensions.ExitPath{},
			metrics:   []metrics.Metric{metrics.Exits{}, metrics.ExitRate{}, metrics.Visitors{}, metrics.Sessions{}},
		},
	} {
		// only imported statistics, and imported + native statistics
		for _, importedUntil := range []time.Time{to.Add(time.Hour * 24), from.Add(time.Hour * 24 * 15)} {
			q := NewQuery(client)
			req := request.Request{
				SiteID: 1,
				Period: request.Period{
					From:          from,
					To:            to,
					ImportedUntil: importedUntil,
					Timezone:      time.UTC,
				},
				Metrics:    tc.metrics,
				Dimensions: []dimensions.Dimension{tc.dimension},
				OrderBy: []request.OrderBy{
					{Metric: tc.metrics[0], Direction: request.DirectionDESC},
					{Dimension: tc.dimension, Direction: request.DirectionASC},
				},
				Options: &request.Options{
					IncludeImportedStatistics: true,
				},
				Pagination: &request.Pagination{Limit: 10},
			}
			assert.Empty(t, req.Validate())
			r := q.Run(req)
			assert.Empty(t, r.Meta.Errors, "%s until %s", tc.dimension, importedUntil)

			if assert.Len(t, r.Results, 1, "%s until %s", tc.dimension, importedUntil) {
				assert.Len(t, r.Results[0].MetricValues, len(tc.metrics))
				assert.Equal(t, uint64(0), r.Results[0].MetricValues[0])
				assert.Equal(t, float64(0), r.Results[0].MetricValues[1])
				assert.Equal(t, uint64(3), r.Results[0].MetricValues[2])
				assert.Equal(t, uint64(4), r.Results[0].MetricValues[3])
				assert.Equal(t, "/imported", r.Results[0].DimensionValues[0])
			}
		}
	}
}

func TestQueryEventMetaValueSearch(t *testing.T) {
	saveMetaDataEvents(t)

	for _, d := range []dimensions.EventMetaValue{{}, {Path: "query"}} {
		q, from, to := newQuery()
		req := request.Request{
			SiteID: 1,
			Period: request.Period{
				From:     from,
				To:       to,
				Timezone: time.UTC,
			},
			Dimensions: []dimensions.Dimension{d},
			Filter: []request.Filter{
				{Dimension: d, Operator: request.OperatorContains, Values: []any{`"kran`}},
				{Dimension: dimensions.Event{}, Values: []any{"searchCompleted"}},
				{Dimension: dimensions.EventMeta{Path: "query"}, Values: []any{"app anmeldung"}},
			},
			OrderBy: []request.OrderBy{{Dimension: d, Direction: request.DirectionASC}},
		}
		assert.Empty(t, req.Validate())
		r := q.Run(req)
		assert.Empty(t, r.Meta.Errors, "path %q", d.Path)
	}

	// search must find values
	q, from, to := newQuery()
	d := dimensions.EventMetaValue{Path: "query"}
	req := request.Request{
		SiteID: 1,
		Period: request.Period{
			From:     from,
			To:       to,
			Timezone: time.UTC,
		},
		Dimensions: []dimensions.Dimension{d},
		Filter: []request.Filter{
			{Dimension: d, Operator: request.OperatorContains, Values: []any{"ANMELD"}},
		},
		OrderBy: []request.OrderBy{{Dimension: d, Direction: request.DirectionASC}},
	}
	assert.Empty(t, req.Validate())
	r := q.Run(req)
	assert.Empty(t, r.Meta.Errors)
	if assert.Len(t, r.Results, 1) {
		assert.Equal(t, "app anmeldung", r.Results[0].DimensionValues[0])
	}
}

func TestQueryEventMetaFilterMixedTypes(t *testing.T) {
	saveMetaDataEvents(t)

	for _, filter := range []request.Filter{
		{Dimension: dimensions.EventMeta{Path: "step"}, Values: []any{"2-kontakt"}},
		{Dimension: dimensions.EventMetaValue{Path: "step"}, Values: []any{"2-kontakt"}},
		{Dimension: dimensions.EventMeta{Path: "step"}, Values: []any{"2-kontakt", "1"}},
		{Dimension: dimensions.EventMeta{Path: "step"}, Operator: request.OperatorIsNot, Values: []any{"2-kontakt"}},
		{Dimension: dimensions.EventMeta{Path: "step"}, Operator: request.OperatorContains, Values: []any{"kontakt"}},
		{Dimension: dimensions.EventMeta{Path: "step"}, Operator: request.OperatorMatches, Values: []any{"^2-"}},
	} {
		q, from, to := newQuery()
		req := request.Request{
			SiteID: 1,
			Period: request.Period{
				From:     from,
				To:       to,
				Timezone: time.UTC,
			},
			Metrics: []metrics.Metric{
				metrics.Visitors{},
				metrics.PageViews{},
				metrics.Sessions{},
				metrics.Bounces{},
				metrics.BounceRate{},
			},
			Filter: []request.Filter{filter},
		}
		assert.Empty(t, req.Validate())
		r := q.Run(req)
		assert.Empty(t, r.Meta.Errors, "%v", filter)
	}

	// the string value must match
	q, from, to := newQuery()
	req := request.Request{
		SiteID: 1,
		Period: request.Period{
			From:     from,
			To:       to,
			Timezone: time.UTC,
		},
		Metrics: []metrics.Metric{metrics.Visitors{}},
		Filter: []request.Filter{
			{Dimension: dimensions.EventMeta{Path: "step"}, Values: []any{"2-kontakt"}},
		},
	}
	assert.Empty(t, req.Validate())
	r := q.Run(req)
	assert.Empty(t, r.Meta.Errors)
	if assert.Len(t, r.Results, 1) {
		assert.Equal(t, uint64(1), r.Results[0].MetricValues[0])
	}

	// the numeric value must match as well
	q, _, _ = newQuery()
	req.Filter = []request.Filter{
		{Dimension: dimensions.EventMeta{Path: "step"}, Values: []any{"1"}},
	}
	r = q.Run(req)
	assert.Empty(t, r.Meta.Errors)
	if assert.Len(t, r.Results, 1) {
		assert.Equal(t, uint64(1), r.Results[0].MetricValues[0])
	}
}

func TestQueryEventMetaNumericKey(t *testing.T) {
	db.CleanupDB(t, client)
	_, from, to := newQuery()
	assert.NoError(t, client.SaveEvents(context.Background(), []model.Event{
		{
			SiteID: 1, VisitorID: 1, SessionID: 1, Time: from.Add(time.Hour),
			Name:     "Flat viewed",
			MetaData: map[string]any{"361": "some value", "event_duration": 2.5},
		},
		{
			SiteID: 1, VisitorID: 2, SessionID: 2, Time: from.Add(time.Hour * 2),
			Name:     "Flat viewed",
			MetaData: map[string]any{"other": "other value", "event_duration": 1},
		},
	}))
	q := NewQuery(client)
	req := request.Request{
		SiteID: 1,
		Period: request.Period{
			From:     from,
			To:       to,
			Timezone: time.UTC,
		},
		Metrics: []metrics.Metric{
			metrics.Events{},
			metrics.Visitors{},
			metrics.PageViews{},
			metrics.CR{},
		},
		Dimensions: []dimensions.Dimension{
			dimensions.Event{},
			dimensions.EventMeta{
				Path:     "event_duration",
				Type:     dimensions.EventMetaTypeFloat,
				Function: dimensions.EventMetaFunctionAvg,
			},
			dimensions.EventMetaValue{
				Path:       "361",
				ColumnName: "event_meta_field",
			},
		},
		Filter: []request.Filter{
			{Dimension: dimensions.Event{}, Values: []any{"Flat viewed"}},
			{Dimension: dimensions.EventMetaKey{}, Values: []any{"361"}},
		},
		OrderBy: []request.OrderBy{
			{Metric: metrics.Visitors{}, Direction: request.DirectionDESC},
			{Metric: metrics.Events{}, Direction: request.DirectionDESC},
		},
	}
	assert.Empty(t, req.Validate())
	r := q.Run(req)
	assert.Empty(t, r.Meta.Errors)

	if assert.Len(t, r.Results, 1) {
		assert.Equal(t, uint64(1), r.Results[0].MetricValues[1])
		assert.Equal(t, "Flat viewed", r.Results[0].DimensionValues[0])
		assert.InDelta(t, 2.5, r.Results[0].DimensionValues[1], 0.001)
		assert.Equal(t, "some value", r.Results[0].DimensionValues[2])
	}
}

func TestQueryEventMetaKeyWithSpaces(t *testing.T) {
	db.CleanupDB(t, client)
	_, from, to := newQuery()
	assert.NoError(t, client.SaveEvents(context.Background(), []model.Event{
		{
			SiteID: 1, VisitorID: 1, SessionID: 1, Time: from.Add(time.Hour),
			Name:     "Event",
			MetaData: map[string]any{"metadata key": "some value"},
		},
		{
			SiteID: 1, VisitorID: 2, SessionID: 2, Time: from.Add(time.Hour * 2),
			Name:     "Event",
			MetaData: map[string]any{"other": "other value"},
		},
	}))

	for _, filter := range []request.Filter{
		{Dimension: dimensions.EventMetaKey{}, Values: []any{"metadata key"}},
		{Dimension: dimensions.EventMeta{Path: "metadata key"}, Values: []any{"some value"}},
		{Dimension: dimensions.EventMetaValue{Path: "metadata key"}, Values: []any{"some value"}},
		{Dimension: dimensions.EventMetaValue{Path: "metadata key"}, Operator: request.OperatorContains, Values: []any{"some"}},
	} {
		q := NewQuery(client)
		req := request.Request{
			SiteID: 1,
			Period: request.Period{
				From:     from,
				To:       to,
				Timezone: time.UTC,
			},
			Metrics: []metrics.Metric{metrics.Visitors{}},
			Dimensions: []dimensions.Dimension{
				dimensions.Event{},
				dimensions.EventMetaValue{Path: "metadata key"},
			},
			Filter: []request.Filter{filter},
		}
		assert.Empty(t, req.Validate(), "%v", filter)
		r := q.Run(req)
		assert.Empty(t, r.Meta.Errors, "%v", filter)

		if assert.Len(t, r.Results, 1, "%v", filter) {
			assert.Equal(t, uint64(1), r.Results[0].MetricValues[0])
			assert.Equal(t, "Event", r.Results[0].DimensionValues[0])
			assert.Equal(t, "some value", r.Results[0].DimensionValues[1])
		}
	}
}

func TestQueryFunnelStepPathAndEvent(t *testing.T) {
	loadTestData(t, []string{
		"funnel steps",
	})
	q, _, _ := newQuery()
	r := q.Funnel(request.FunnelRequest{
		SiteID: 1,
		Period: request.Period{
			From:     time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC),
			To:       time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC),
			Timezone: time.UTC,
		},
		Filter: [][]request.Filter{
			{
				{
					Dimension: dimensions.EntryPath{},
					Values:    []any{"/"},
				},
			},
			{
				{
					Dimension: dimensions.Path{},
					Values:    []any{"/complete"},
				},
				{
					Dimension: dimensions.Event{},
					Values:    []any{"Checkout Completed"},
				},
			},
		},
	})
	assert.Empty(t, r.Meta.Errors)
	if assert.Len(t, r.Steps, 2) {
		assert.Equal(t, uint64(3), r.Steps[0].Visitors)
		assert.Equal(t, uint64(1), r.Steps[1].Visitors)
	}
}

func saveMetaDataEvents(t *testing.T) {
	db.CleanupDB(t, client)
	_, from, _ := newQuery()
	events := []model.Event{
		{
			SiteID: 1, VisitorID: 1, SessionID: 1, Time: from.Add(time.Hour),
			Name:     "searchCompleted",
			Path:     "/",
			MetaData: map[string]any{"query": "app anmeldung", "step": 1},
		},
		{
			SiteID: 1, VisitorID: 2, SessionID: 2, Time: from.Add(time.Hour * 2),
			Name:     "searchCompleted",
			Path:     "/",
			MetaData: map[string]any{"query": `"kran`, "step": "2-kontakt"},
		},
	}
	assert.NoError(t, client.SaveEvents(context.Background(), events))
	sessions := []model.Session{
		{Sign: 1, Version: 1, SiteID: 1, VisitorID: 1, SessionID: 1, Time: from.Add(time.Hour), Start: from.Add(time.Hour), EntryPath: "/", ExitPath: "/", PageViews: 1, IsBounce: true},
		{Sign: 1, Version: 1, SiteID: 1, VisitorID: 2, SessionID: 2, Time: from.Add(time.Hour * 2), Start: from.Add(time.Hour * 2), EntryPath: "/", ExitPath: "/", PageViews: 1, IsBounce: true},
	}
	assert.NoError(t, client.SaveSessions(context.Background(), sessions))
}

func newQuery() (*Query, time.Time, time.Time) {
	q := NewQuery(client)
	from := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2026, time.January, 31, 0, 0, 0, 0, time.UTC)
	return q, from, to
}

func funnelSessionUpdatesRequest(_ *testing.T, steps ...[]request.Filter) request.FunnelRequest {
	filter := [][]request.Filter{
		{
			{
				Dimension: dimensions.EntryPath{},
				Values:    []any{"/"},
			},
		},
	}
	filter = append(filter, steps...)
	return request.FunnelRequest{
		SiteID: 1,
		Period: request.Period{
			From:     time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC),
			To:       time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC),
			Timezone: time.UTC,
		},
		Filter: filter,
	}
}

func saveFunnelSessionUpdates(t *testing.T) {
	loadTestData(t, []string{"none"})
	start := time.Date(2026, time.January, 1, 8, 0, 0, 0, time.UTC)
	pages := []struct {
		path  string
		title string
	}{
		{"/", "Home"},
		{"/pricing", "Pricing"},
		{"/signup", "Signup"},
	}
	newSession := func(i int, sign int8) model.Session {
		return model.Session{
			SiteID:          1,
			VisitorID:       20,
			SessionID:       20,
			Time:            start.Add(time.Minute * time.Duration(i)),
			Hostname:        "example.com",
			Sign:            sign,
			Version:         uint16(i + 1),
			Start:           start,
			DurationSeconds: uint32(i * 60),
			PageViews:       uint16(i + 1),
			IsBounce:        i == 0,
			EntryPath:       "/",
			ExitPath:        pages[i].path,
			EntryTitle:      "Home",
			ExitTitle:       pages[i].title,
		}
	}
	pageViews := make([]model.PageView, 0, len(pages))

	for i, page := range pages {
		if i > 0 {
			assert.NoError(t, client.SaveSessions(context.Background(), []model.Session{newSession(i-1, -1)}))
		}

		assert.NoError(t, client.SaveSessions(context.Background(), []model.Session{newSession(i, 1)}))
		pageViews = append(pageViews, model.PageView{
			SiteID:    1,
			VisitorID: 20,
			SessionID: 20,
			Time:      start.Add(time.Minute * time.Duration(i)),
			Hostname:  "example.com",
			Path:      page.path,
			Title:     page.title,
		})
	}

	assert.NoError(t, client.SavePageViews(context.Background(), pageViews))
}

func TestQuerySampling(t *testing.T) {
	db.CleanupDB(t, client)
	q, from, to := newQuery()
	const n = 20_000
	sessions := make([]model.Session, 0, n)

	for i := range n {
		sessions = append(sessions, model.Session{
			Sign:      1,
			Version:   1,
			SiteID:    1,
			VisitorID: uint64(i+1) * 0x9E3779B97F4A7C15, // spread visitor IDs across the uint64 range
			SessionID: uint32(i + 1),
			Time:      from.Add(time.Hour),
			Start:     from.Add(time.Hour),
			EntryPath: "/",
			ExitPath:  "/",
			PageViews: 2,
			IsBounce:  i%2 == 0,
		})
	}

	assert.NoError(t, client.SaveSessions(context.Background(), sessions))
	req := request.Request{
		SiteID: 1,
		Period: request.Period{
			From:     from,
			To:       to,
			Timezone: time.UTC,
		},
		Metrics: []metrics.Metric{
			metrics.Visitors{},
			metrics.PageViews{},
			metrics.Sessions{},
			metrics.Bounces{},
			metrics.BounceRate{},
		},
		Options: &request.Options{
			Sample: n / 10,
		},
	}
	assert.Empty(t, req.Validate())
	r := q.Run(req)
	assert.Empty(t, r.Meta.Errors)

	if assert.Len(t, r.Results, 1) {
		// the sampled values must be extrapolated to the full data set
		assert.InEpsilon(t, float64(n), float64(r.Results[0].MetricValues[0].(uint64)), 0.2)
		assert.InEpsilon(t, float64(n*2), float64(r.Results[0].MetricValues[1].(uint64)), 0.2)
		assert.InEpsilon(t, float64(n), float64(r.Results[0].MetricValues[2].(uint64)), 0.2)
		assert.InEpsilon(t, float64(n/2), float64(r.Results[0].MetricValues[3].(uint64)), 0.2)
		assert.InDelta(t, 0.5, r.Results[0].MetricValues[4], 0.1)
	}
}
