package query

import (
	"context"
	"testing"
	"time"

	"github.com/pirsch-analytics/pirsch/v7/pkg/db"
	"github.com/pirsch-analytics/pirsch/v7/pkg/model"
	"github.com/pirsch-analytics/pirsch/v7/pkg/reporting/dimensions"
	"github.com/pirsch-analytics/pirsch/v7/pkg/reporting/report"
	"github.com/pirsch-analytics/pirsch/v7/pkg/reporting/request"
	"github.com/stretchr/testify/assert"
)

func TestQueryFunnelConsecutive(t *testing.T) {
	period := saveJourneyData(t)
	q, _, _ := newQuery()
	req := request.FunnelRequest{
		SiteID: 1,
		Period: period,
		Filter: [][]request.Filter{
			journeyEntryStep(t, "/"),
			journeyPathStep(t, "/pricing"),
		},
	}
	r := q.Funnel(req)
	assert.Empty(t, r.Meta.Errors)

	if assert.Len(t, r.Steps, 2) {
		assert.Equal(t, uint64(2), r.Steps[0].Visitors)
		assert.Equal(t, uint64(2), r.Steps[1].Visitors)
	}

	req.Consecutive = true
	r = NewQuery(client).Funnel(req)
	assert.Empty(t, r.Meta.Errors)

	if assert.Len(t, r.Steps, 2) {
		assert.Equal(t, uint64(2), r.Steps[0].Visitors)
		assert.Equal(t, uint64(1), r.Steps[1].Visitors)
	}

	req.Filter = append(req.Filter, journeyEventStep(t, "CTA"), journeyPathStep(t, "/signup"))
	r = NewQuery(client).Funnel(req)
	assert.Empty(t, r.Meta.Errors)

	if assert.Len(t, r.Steps, 4) {
		assert.Equal(t, uint64(1), r.Steps[2].Visitors)
		assert.Equal(t, uint64(1), r.Steps[3].Visitors)
	}
}

func TestQueryFunnelReverse(t *testing.T) {
	period := saveJourneyData(t)
	r := NewQuery(client).Funnel(request.FunnelRequest{
		SiteID:      1,
		Period:      period,
		Consecutive: true,
		Reverse:     true,
		Filter: [][]request.Filter{
			journeyExitStep(t, "/signup"),
			journeyEventStep(t, "CTA"),
			journeyPathStep(t, "/pricing"),
			journeyPathStep(t, "/"),
		},
	})
	assert.Empty(t, r.Meta.Errors)

	if assert.Len(t, r.Steps, 4) {
		for _, step := range r.Steps {
			assert.Equal(t, uint64(1), step.Visitors)
		}
	}
}

func TestQueryFunnelNext(t *testing.T) {
	period := saveJourneyData(t)
	next := func(req request.FunnelNextRequest) report.FunnelNextReport {
		req.SiteID = 1
		req.Period = period
		req.Consecutive = true
		r := NewQuery(client).FunnelNext(req)
		assert.Empty(t, r.Meta.Errors)
		return r
	}

	r := next(request.FunnelNextRequest{
		Filter: [][]request.Filter{journeyEntryStep(t, "/")},
	})
	assert.Equal(t, uint64(2), r.Visitors)
	assert.Equal(t, uint64(0), r.NoFurtherAction)
	assert.Equal(t, []report.FunnelNextAction{
		{Path: "/about", Visitors: 1},
		{Path: "/pricing", Visitors: 1},
	}, r.Actions)

	r = next(request.FunnelNextRequest{
		Filter: [][]request.Filter{journeyEntryStep(t, "/")},
		Search: "pri",
	})
	assert.Equal(t, []report.FunnelNextAction{{Path: "/pricing", Visitors: 1}}, r.Actions)

	r = next(request.FunnelNextRequest{
		Filter: [][]request.Filter{journeyEntryStep(t, "/"), journeyPathStep(t, "/pricing")},
	})
	assert.Equal(t, uint64(1), r.Visitors)
	assert.Equal(t, []report.FunnelNextAction{{Event: "CTA", Visitors: 1}}, r.Actions)

	r = next(request.FunnelNextRequest{
		Filter: [][]request.Filter{journeyEntryStep(t, "/"), journeyPathStep(t, "/about"), journeyPathStep(t, "/pricing")},
	})
	assert.Equal(t, uint64(1), r.Visitors)
	assert.Equal(t, uint64(1), r.NoFurtherAction)
	assert.Empty(t, r.Actions)

	r = next(request.FunnelNextRequest{
		Filter: [][]request.Filter{journeyExitStep(t, "/")}, Reverse: true,
	})
	assert.Equal(t, uint64(1), r.Visitors)
	assert.Equal(t, []report.FunnelNextAction{{Path: "/pricing", Visitors: 1}}, r.Actions)
}

func saveJourneyData(t *testing.T) request.Period {
	db.CleanupDB(t, client)
	day := time.Date(2026, time.January, 1, 10, 0, 0, 0, time.UTC)
	pageViews := []model.PageView{
		{SiteID: 1, VisitorID: 1, SessionID: 1, Time: day, Path: "/"},
		{SiteID: 1, VisitorID: 1, SessionID: 1, Time: day.Add(time.Minute), Path: "/pricing"},
		{SiteID: 1, VisitorID: 1, SessionID: 1, Time: day.Add(time.Minute * 3), Path: "/signup"},
		{SiteID: 1, VisitorID: 2, SessionID: 2, Time: day, Path: "/"},
		{SiteID: 1, VisitorID: 2, SessionID: 2, Time: day.Add(time.Minute), Path: "/about"},
		{SiteID: 1, VisitorID: 2, SessionID: 2, Time: day.Add(time.Minute * 2), Path: "/pricing"},
		{SiteID: 1, VisitorID: 3, SessionID: 3, Time: day, Path: "/pricing"},
		{SiteID: 1, VisitorID: 3, SessionID: 3, Time: day.Add(time.Minute), Path: "/"},
	}
	assert.NoError(t, client.SavePageViews(context.Background(), pageViews))
	events := []model.Event{
		{SiteID: 1, VisitorID: 1, SessionID: 1, Time: day.Add(time.Minute * 2), Name: "CTA", Path: "/pricing"},
	}
	assert.NoError(t, client.SaveEvents(context.Background(), events))
	sessions := []model.Session{
		{Sign: 1, Version: 1, SiteID: 1, VisitorID: 1, SessionID: 1, Time: day.Add(time.Minute * 3), Start: day, EntryPath: "/", ExitPath: "/signup", PageViews: 3},
		{Sign: 1, Version: 1, SiteID: 1, VisitorID: 2, SessionID: 2, Time: day.Add(time.Minute * 2), Start: day, EntryPath: "/", ExitPath: "/pricing", PageViews: 3},
		{Sign: 1, Version: 1, SiteID: 1, VisitorID: 3, SessionID: 3, Time: day.Add(time.Minute), Start: day, EntryPath: "/pricing", ExitPath: "/", PageViews: 2},
	}
	assert.NoError(t, client.SaveSessions(context.Background(), sessions))
	return request.Period{
		From:     day,
		To:       day,
		Timezone: time.UTC,
	}
}

func journeyEntryStep(_ *testing.T, path string) []request.Filter {
	return []request.Filter{
		{Dimension: dimensions.EntryPath{}, Values: []any{path}},
		{Dimension: dimensions.Path{}, Values: []any{path}},
	}
}

func journeyExitStep(_ *testing.T, path string) []request.Filter {
	return []request.Filter{
		{Dimension: dimensions.ExitPath{}, Values: []any{path}},
		{Dimension: dimensions.Path{}, Values: []any{path}},
	}
}

func journeyPathStep(_ *testing.T, path string) []request.Filter {
	return []request.Filter{{Dimension: dimensions.Path{}, Values: []any{path}}}
}

func journeyEventStep(_ *testing.T, name string) []request.Filter {
	return []request.Filter{{Dimension: dimensions.Event{}, Values: []any{name}}}
}
