package query

import (
	"context"
	"fmt"
	"math/rand/v2"
	"os"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/pirsch-analytics/pirsch/v7/pkg"
	"github.com/pirsch-analytics/pirsch/v7/pkg/reporting/dimensions"
	"github.com/pirsch-analytics/pirsch/v7/pkg/reporting/metrics"
	"github.com/pirsch-analytics/pirsch/v7/pkg/reporting/report"
	"github.com/pirsch-analytics/pirsch/v7/pkg/reporting/request"
)

const (
	randomRequestsDefault = 300
	randomRequestTimeout  = time.Second * 30
)

var (
	randomTimezones = []string{"UTC", "Europe/Berlin", "America/New_York", "Asia/Kolkata", "Pacific/Auckland"}
	randomStrings   = []string{"/", "/pricing", "/landing", "Home", "Contact Button", "en", "de", "us", "Chrome",
		"Windows", "example.com", "https://google.com", "Google", "Search", "Organic Search", "Full HD",
		"Virginia", "Munich", "Paid", "Main", "", "author", "Marvin Blum", "hero", "%_\\", "it's", `"quoted"`,
		"'; DROP TABLE session_v7; --", "ü", "(a|b", "[0-9]+", strings.Repeat("x", 300)}
	randomMetaPaths   = []string{"price", "position", "label", "ab-test", "ab-test.0", "items.0.price", "0", "0.price", "", "a..b", `x") OR 1=1 --`}
	randomColumnNames = []string{"", "", "price_sum", "meta_value", "1bad"}
	randomTagKeys     = []string{"", "author", "ab-test", "it's"}
	randomEventNames  = []string{"", "Contact Button", "CTA", "it's"}
	errorNumbers      = regexp.MustCompile(`\d+`)
	errorQuoted       = regexp.MustCompile("`[^`]*`|'[^']*'|\"[^\"]*\"|\\([^)]*\\)")
)

// TestQueryRandomRequests generates random requests, funnels, and funnel next requests and makes sure that
// every request passing the validation can be executed without errors.
// Requests that cannot be executed must be rejected by the validation instead.
//
// Set PIRSCH_RANDOM_REQUESTS to change the number of generated requests
// and PIRSCH_RANDOM_SEED to reproduce a previous run.
func TestQueryRandomRequests(t *testing.T) {
	seed, n := randomRequestsConfig(t)
	t.Logf("seed: %d, requests: %d", seed, n)
	loadTestData(t, nil)
	g := &randomRequestGenerator{rng: rand.New(rand.NewPCG(seed, seed))}
	failures := make(map[string]*randomRequestFailure)
	rejections := make(map[string]int)
	kinds := make(map[string]int)
	kindsAccepted := make(map[string]int)
	executableRejections := make(map[string]string)
	executableRejectionsCount := make(map[string]int)
	var accepted, rejected int

	for i := range n {
		var kind, description, query string
		var validationErrs, errs []error
		var executable bool

		switch g.rng.IntN(10) {
		case 0:
			req := g.funnelRequest()
			kind, description = "funnel", describeFunnelRequest(req)
			validationErrs, errs = runRandomFunnel(req)
		case 1:
			req := g.funnelNextRequest()
			kind, description = "funnel next", describeFunnelRequest(req.FunnelRequest)+fmt.Sprintf(" search=%q pagination=%s", req.Search, describePagination(req.Pagination))
			validationErrs, errs = runRandomFunnelNext(req)
		default:
			req := g.request()
			kind, description = "request", describeRequest(req)
			validationErrs, errs, query, executable = runRandomRequest(req)
		}

		kinds[kind]++

		if len(validationErrs) > 0 {
			rejected++
			reason := randomErrorKey(validationErrs[0].Error())
			rejections[reason]++

			// only report requests rejected for a single reason
			if executable && len(validationErrs) == 1 {
				if _, ok := executableRejections[reason]; !ok {
					executableRejections[reason] = description
				}

				executableRejectionsCount[reason]++
			}

			continue
		}

		accepted++
		kindsAccepted[kind]++

		if len(errs) > 0 {
			key := kind + ": " + randomErrorKey(errs[len(errs)-1].Error())

			if f, ok := failures[key]; ok {
				f.count++
			} else {
				failures[key] = &randomRequestFailure{
					count:       1,
					iteration:   i,
					description: description,
					err:         strings.Join(errorStrings(errs), "; "),
					query:       query,
				}
			}
		}
	}

	failed := 0

	for _, f := range failures {
		failed += f.count
	}

	t.Logf("accepted: %d, rejected: %d, failed: %d (%d distinct)", accepted, rejected, failed, len(failures))

	for _, kind := range []string{"request", "funnel", "funnel next"} {
		t.Logf("%s: %d accepted of %d", kind, kindsAccepted[kind], kinds[kind])
	}

	reasons := make([]string, 0, len(rejections))

	for reason := range rejections {
		reasons = append(reasons, reason)
	}

	slices.SortFunc(reasons, func(a, b string) int {
		return rejections[b] - rejections[a]
	})

	for _, reason := range reasons[:min(len(reasons), 20)] {
		t.Logf("rejected %dx: %s", rejections[reason], reason)
	}

	// requests that were rejected but could have been executed (for information only)
	for reason, example := range executableRejections {
		t.Logf("rejected but executable %dx: %s\n\texample: %s", executableRejectionsCount[reason], reason, example)
	}
	keys := make([]string, 0, len(failures))

	for key := range failures {
		keys = append(keys, key)
	}

	slices.SortFunc(keys, func(a, b string) int {
		return failures[b].count - failures[a].count
	})

	for _, key := range keys {
		f := failures[key]
		t.Errorf("%dx %s\n\titeration: %d\n\trequest: %s\n\terror: %s\n\tquery: %s",
			f.count, key, f.iteration, f.description, f.err, f.query)
	}
}

type randomRequestFailure struct {
	count       int
	iteration   int
	description string
	err         string
	query       string
}

func randomRequestsConfig(t *testing.T) (uint64, int) {
	seed := uint64(time.Now().UnixNano())
	n := randomRequestsDefault

	if s := os.Getenv("PIRSCH_RANDOM_SEED"); s != "" {
		v, err := strconv.ParseUint(s, 10, 64)

		if err != nil {
			t.Fatal(err)
		}

		seed = v
	}

	if s := os.Getenv("PIRSCH_RANDOM_REQUESTS"); s != "" {
		v, err := strconv.Atoi(s)

		if err != nil {
			t.Fatal(err)
		}

		n = v
	}

	return seed, n
}

func runRandomRequest(req request.Request) (validationErrs []error, errs []error, query string, executable bool) {
	defer func() {
		if r := recover(); r != nil {
			errs = []error{fmt.Errorf("panic: %v", r)}
		}
	}()

	ctx, cancel := context.WithTimeout(context.Background(), randomRequestTimeout)
	defer cancel()
	req.Ctx = ctx
	validate := req

	if validationErrs = validate.Validate(); len(validationErrs) > 0 {
		executable = runUnvalidatedRequest(req)
		return
	}

	r := NewQuery(client).Run(req)

	if len(r.Meta.Errors) > 0 {
		errs = r.Meta.Errors
		primary, _, secondary, _, _ := NewQuery(client).DryRun(req)
		query = strings.TrimSpace(primary + " ### " + secondary)
	}

	return
}

// runUnvalidatedRequest runs the request without validation and returns true if it could be executed successfully.
func runUnvalidatedRequest(req request.Request) (ok bool) {
	defer func() {
		if r := recover(); r != nil {
			ok = false
		}
	}()

	// set the defaults
	req.Validate()
	q := NewQuery(client)
	q.primaryTable, q.joinTable = req.Tables()

	if err := q.prepareImported(&req); err != nil {
		return false
	}

	for _, filter := range req.Filter {
		if err := q.classifyFilter(filter); err != nil {
			return false
		}
	}

	var r report.Report

	if q.joinTable != "" {
		r = q.runWithJoin(req)
	} else {
		r = q.run(req)
	}

	if len(r.Meta.Errors) == 0 && req.Period.Compare != nil {
		if err := q.runWithComparison(req, &r); err != nil {
			return false
		}
	}

	return len(r.Meta.Errors) == 0
}

func runRandomFunnel(req request.FunnelRequest) (validationErrs []error, errs []error) {
	defer func() {
		if r := recover(); r != nil {
			errs = []error{fmt.Errorf("panic: %v", r)}
		}
	}()

	ctx, cancel := context.WithTimeout(context.Background(), randomRequestTimeout)
	defer cancel()
	req.Ctx = ctx
	validate := req

	if validationErrs = validate.Validate(); len(validationErrs) > 0 {
		return
	}

	errs = NewQuery(client).Funnel(req).Meta.Errors
	return
}

func runRandomFunnelNext(req request.FunnelNextRequest) (validationErrs []error, errs []error) {
	defer func() {
		if r := recover(); r != nil {
			errs = []error{fmt.Errorf("panic: %v", r)}
		}
	}()

	ctx, cancel := context.WithTimeout(context.Background(), randomRequestTimeout)
	defer cancel()
	req.Ctx = ctx
	validate := req

	if validationErrs = validate.Validate(); len(validationErrs) > 0 {
		return
	}

	errs = NewQuery(client).FunnelNext(req).Meta.Errors
	return
}

type randomRequestGenerator struct {
	rng *rand.Rand

	// table is the table most dimensions and metrics are picked for, so that most requests are valid.
	table string
}

func (g *randomRequestGenerator) requestDimension(imported bool) dimensions.Dimension {
	for range 50 {
		d := g.dimension()

		if g.chance(5) {
			return d
		}

		switch d.(type) {
		case dimensions.SessionEvents, dimensions.TimeOnPage, dimensions.Step:
			continue
		}

		if imported && len(d.TableImported()) == 0 && g.chance(80) {
			continue
		}

		if !slices.Contains(d.Table(), g.table) && g.chance(80) {
			continue
		}

		return d
	}

	return g.dimension()
}

func (g *randomRequestGenerator) filterDimension() dimensions.Dimension {
	for range 50 {
		d := g.dimension()

		if g.chance(5) {
			return d
		}

		switch d.(type) {
		case dimensions.Day, dimensions.Week, dimensions.Weekday, dimensions.Month, dimensions.Year,
			dimensions.Hour, dimensions.Minute, dimensions.Tags, dimensions.Step:
			continue
		}

		return d
	}

	return g.dimension()
}

func (g *randomRequestGenerator) operator(d dimensions.Dimension) request.Operator {
	if g.chance(10) || d == nil {
		return request.Operator(g.rng.IntN(int(request.OperatorLessOrEqual) + 1))
	}

	// the default operator for dimensions is checking for equality
	if g.chance(20) {
		return request.OperatorIs
	} else if g.chance(25) {
		return request.Operator(0)
	}

	switch d.(type) {
	case dimensions.EventMeta, dimensions.EventMetaValue:
		return request.Operator(int(request.OperatorIs) + g.rng.IntN(int(request.OperatorLessOrEqual-request.OperatorIs)+1))
	case dimensions.EventMetaKey, dimensions.TagKey:
		return pickRandom(g.rng, []request.Operator{request.OperatorIs, request.OperatorIsNot})
	case dimensions.Time, dimensions.Start:
		return pickRandom(g.rng, []request.Operator{request.OperatorIs, request.OperatorIsNot})
	}

	if d.Numeric() {
		return pickRandom(g.rng, []request.Operator{request.OperatorIs, request.OperatorIsNot, request.OperatorGreater,
			request.OperatorGreaterOrEqual, request.OperatorLess, request.OperatorLessOrEqual})
	}

	return pickRandom(g.rng, []request.Operator{request.OperatorIs, request.OperatorIsNot, request.OperatorContains,
		request.OperatorContainsNot, request.OperatorMatches, request.OperatorMatchesNot})
}

func (g *randomRequestGenerator) requiredMetric(m metrics.Metric) metrics.Metric {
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

func (g *randomRequestGenerator) request() request.Request {
	req := request.Request{
		SiteID:  1,
		Period:  g.period(),
		Options: g.options(),
	}
	imported := req.Options != nil && req.Options.IncludeImportedStatistics
	g.table = pickRandom(g.rng, []string{pkg.TableSessions, pkg.TablePageViews, pkg.TableEvents})

	for range g.count(0, 4) {
		req.Dimensions = append(req.Dimensions, g.requestDimension(imported))
	}

	for range g.count(0, 5) {
		m := g.metric()
		req.Metrics = append(req.Metrics, m)

		if required := g.requiredMetric(m); required != nil && g.chance(80) {
			req.Metrics = append(req.Metrics, required)
		}
	}

	if len(req.Dimensions) == 0 && len(req.Metrics) == 0 && g.chance(95) {
		req.Metrics = append(req.Metrics, metrics.Visitors{})
	}

	if g.chance(1) {
		req.Dimensions = append(req.Dimensions, nil)
	}

	if g.chance(1) {
		req.Metrics = append(req.Metrics, nil)
	}

	for range g.count(0, 3) {
		req.Filter = append(req.Filter, g.filter(2))
	}

	for range g.count(0, 2) {
		order := g.orderBy(req.Dimensions, req.Metrics)

		if g.chance(90) && slices.ContainsFunc(req.OrderBy, func(o request.OrderBy) bool {
			return reflect.DeepEqual(o.Dimension, order.Dimension) && reflect.DeepEqual(o.Metric, order.Metric)
		}) {
			continue
		}

		req.OrderBy = append(req.OrderBy, order)
	}

	req.Pagination = g.pagination()

	if imported {
		req.Period.ImportedUntil = time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	} else if g.chance(5) {
		req.Period.ImportedUntil = time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	}

	if g.chance(2) {
		req.SiteID = 0
	}

	return req
}

func (g *randomRequestGenerator) funnelRequest() request.FunnelRequest {
	req := request.FunnelRequest{
		SiteID:      1,
		Period:      g.period(),
		Consecutive: g.chance(30),
		Reverse:     g.chance(20),
		Options:     g.options(),
	}
	req.Period.Compare = nil
	g.table = ""

	if req.Options != nil && req.Options.IncludeImportedStatistics {
		req.Options.IncludeImportedStatistics = g.chance(10)

		if req.Options.IncludeImportedStatistics {
			req.Period.ImportedUntil = time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
		}
	}

	steps := g.count(2, 4)

	if g.chance(5) {
		steps = g.count(0, 1)
	}

	for range steps {
		step := make([]request.Filter, 0)

		for range g.count(1, 2) {
			step = append(step, g.filter(1))
		}

		if g.chance(3) {
			step = nil
		}

		req.Filter = append(req.Filter, step)
	}

	return req
}

func (g *randomRequestGenerator) funnelNextRequest() request.FunnelNextRequest {
	req := request.FunnelNextRequest{
		FunnelRequest: g.funnelRequest(),
		Pagination:    g.pagination(),
	}

	if g.chance(30) {
		req.Search = pickRandom(g.rng, randomStrings)
	}

	return req
}

func (g *randomRequestGenerator) period() request.Period {
	from := time.Date(2025, time.December, 25, 0, 0, 0, 0, time.UTC).AddDate(0, 0, g.rng.IntN(12))
	to := from.AddDate(0, 0, g.rng.IntN(40))
	period := request.Period{
		From:        from,
		To:          to,
		WeekdayMode: request.WeekdayMode(g.rng.IntN(3)),
		IncludeTime: g.chance(20),
	}

	if period.IncludeTime {
		period.From = period.From.Add(time.Hour * time.Duration(g.rng.IntN(24)))
		period.To = period.To.Add(time.Hour * time.Duration(g.rng.IntN(24)))
	}

	switch g.rng.IntN(20) {
	case 0:
		period.From = time.Time{}
	case 1:
		period.To = time.Time{}
	case 2:
		period.From, period.To = period.To, period.From
	}

	if !g.chance(20) {
		tz, _ := time.LoadLocation(pickRandom(g.rng, randomTimezones))
		period.Timezone = tz
	}

	if g.chance(15) {
		period.Compare = &request.ComparePeriod{
			From: from.AddDate(0, 0, -31),
			To:   to.AddDate(0, 0, -31),
		}
	}

	return period
}

func (g *randomRequestGenerator) options() *request.Options {
	if g.chance(40) {
		return nil
	}

	options := new(request.Options)

	if g.chance(15) {
		options.Sample = uint(pickRandom(g.rng, []int{1, 10, 1000, 100_000}))
	}

	options.IncludeImportedStatistics = g.chance(30)
	return options
}

func (g *randomRequestGenerator) pagination() *request.Pagination {
	if !g.chance(25) {
		return nil
	}

	return &request.Pagination{
		Offset: g.rng.IntN(5) - 1,
		Limit:  g.rng.IntN(10) - 1,
	}
}

func (g *randomRequestGenerator) dimension() dimensions.Dimension {
	all := []func() dimensions.Dimension{
		func() dimensions.Dimension { return dimensions.Bounced{} },
		func() dimensions.Dimension { return dimensions.Browser{} },
		func() dimensions.Dimension { return dimensions.BrowserVersion{} },
		func() dimensions.Dimension { return dimensions.Channel{} },
		func() dimensions.Dimension { return dimensions.City{} },
		func() dimensions.Dimension { return dimensions.Country{Any: g.chance(30)} },
		func() dimensions.Dimension { return dimensions.Day{} },
		func() dimensions.Dimension { return dimensions.Duration{} },
		func() dimensions.Dimension { return dimensions.EntryPath{} },
		func() dimensions.Dimension { return dimensions.EntryTitle{} },
		func() dimensions.Dimension { return dimensions.Event{} },
		func() dimensions.Dimension {
			return dimensions.EventMeta{
				Path:       pickRandom(g.rng, randomMetaPaths),
				Type:       dimensions.EventMetaType(g.rng.IntN(3)),
				ColumnName: pickRandom(g.rng, randomColumnNames),
				Function:   dimensions.EventMetaFunction(g.rng.IntN(4)),
			}
		},
		func() dimensions.Dimension { return dimensions.EventMetaKey{Any: g.chance(30)} },
		func() dimensions.Dimension {
			return dimensions.EventMetaValue{
				Path:       pickRandom(g.rng, randomMetaPaths),
				Type:       dimensions.EventMetaType(g.rng.IntN(3)),
				ColumnName: pickRandom(g.rng, randomColumnNames),
			}
		},
		func() dimensions.Dimension { return dimensions.EventPath{} },
		func() dimensions.Dimension { return dimensions.ExitPath{} },
		func() dimensions.Dimension { return dimensions.ExitTitle{} },
		func() dimensions.Dimension { return dimensions.Hostname{} },
		func() dimensions.Dimension { return dimensions.Hour{} },
		func() dimensions.Dimension { return dimensions.Language{} },
		func() dimensions.Dimension { return dimensions.Minute{} },
		func() dimensions.Dimension { return dimensions.Month{} },
		func() dimensions.Dimension { return dimensions.OS{} },
		func() dimensions.Dimension { return dimensions.OSVersion{} },
		func() dimensions.Dimension { return dimensions.PageViews{} },
		func() dimensions.Dimension { return dimensions.Path{} },
		func() dimensions.Dimension { return dimensions.Platform{} },
		func() dimensions.Dimension { return dimensions.Referrer{Any: g.chance(30)} },
		func() dimensions.Dimension { return dimensions.ReferrerIcon{} },
		func() dimensions.Dimension { return dimensions.ReferrerName{} },
		func() dimensions.Dimension { return dimensions.Region{Any: g.chance(30)} },
		func() dimensions.Dimension { return dimensions.ScreenClass{} },
		func() dimensions.Dimension {
			return dimensions.SessionEvents{Event: pickRandom(g.rng, randomEventNames)}
		},
		func() dimensions.Dimension { return dimensions.SessionID{} },
		func() dimensions.Dimension { return dimensions.SiteID{} },
		func() dimensions.Dimension { return dimensions.Start{} },
		func() dimensions.Dimension { return dimensions.Step{Number: g.rng.IntN(3)} },
		func() dimensions.Dimension { return dimensions.TagKey{} },
		func() dimensions.Dimension { return dimensions.Tags{} },
		func() dimensions.Dimension { return dimensions.TagValue{Key: pickRandom(g.rng, randomTagKeys)} },
		func() dimensions.Dimension { return dimensions.Time{} },
		func() dimensions.Dimension { return dimensions.TimeOnPage{} },
		func() dimensions.Dimension { return dimensions.Title{} },
		func() dimensions.Dimension { return dimensions.UTMCampaign{} },
		func() dimensions.Dimension { return dimensions.UTMContent{} },
		func() dimensions.Dimension { return dimensions.UTMMedium{} },
		func() dimensions.Dimension { return dimensions.UTMSource{} },
		func() dimensions.Dimension { return dimensions.UTMTerm{} },
		func() dimensions.Dimension { return dimensions.VisitorID{} },
		func() dimensions.Dimension { return dimensions.Weekday{} },
		func() dimensions.Dimension { return dimensions.Week{} },
		func() dimensions.Dimension { return dimensions.Year{} },
	}
	return all[g.rng.IntN(len(all))]()
}

func (g *randomRequestGenerator) metric() metrics.Metric {
	all := []func() metrics.Metric{
		func() metrics.Metric { return metrics.AvgSessionDuration{} },
		func() metrics.Metric { return metrics.AvgTimeOnPage{} },
		func() metrics.Metric { return metrics.Bounced{Min: g.chance(70)} },
		func() metrics.Metric { return metrics.BounceRate{} },
		func() metrics.Metric { return metrics.Bounces{} },
		func() metrics.Metric { return metrics.Browser{Any: g.chance(70)} },
		func() metrics.Metric { return metrics.BrowserVersion{Any: g.chance(70)} },
		func() metrics.Metric { return metrics.Channel{Any: g.chance(70)} },
		func() metrics.Metric { return metrics.City{Any: g.chance(70)} },
		func() metrics.Metric { return metrics.Country{Any: g.chance(70)} },
		func() metrics.Metric { return metrics.CR{} },
		func() metrics.Metric { return metrics.Duration{Max: g.chance(70)} },
		func() metrics.Metric { return metrics.Entries{} },
		func() metrics.Metric { return metrics.EntryPath{Any: g.chance(70)} },
		func() metrics.Metric { return metrics.EntryRate{} },
		func() metrics.Metric { return metrics.EntryTitle{Any: g.chance(70)} },
		func() metrics.Metric { return metrics.Events{} },
		func() metrics.Metric { return metrics.ExitPath{Any: g.chance(70)} },
		func() metrics.Metric { return metrics.ExitRate{} },
		func() metrics.Metric { return metrics.Exits{} },
		func() metrics.Metric { return metrics.ExitTitle{Any: g.chance(70)} },
		func() metrics.Metric { return metrics.Extended{Max: g.chance(70)} },
		func() metrics.Metric { return metrics.Hostname{Any: g.chance(70)} },
		func() metrics.Metric { return metrics.Language{Any: g.chance(70)} },
		func() metrics.Metric { return metrics.OS{Any: g.chance(70)} },
		func() metrics.Metric { return metrics.OSVersion{Any: g.chance(70)} },
		func() metrics.Metric { return metrics.PageViews{Max: g.chance(20)} },
		func() metrics.Metric { return metrics.Platform{Any: g.chance(70)} },
		func() metrics.Metric { return metrics.Referrer{Any: g.chance(70)} },
		func() metrics.Metric { return metrics.ReferrerIcon{Any: g.chance(70)} },
		func() metrics.Metric { return metrics.ReferrerName{Any: g.chance(70)} },
		func() metrics.Metric { return metrics.Region{Any: g.chance(70)} },
		func() metrics.Metric { return metrics.RelativeViews{} },
		func() metrics.Metric { return metrics.RelativeVisitors{} },
		func() metrics.Metric { return metrics.ScreenClass{Any: g.chance(70)} },
		func() metrics.Metric { return metrics.Sessions{} },
		func() metrics.Metric { return metrics.Start{Min: g.chance(70)} },
		func() metrics.Metric { return metrics.Time{Max: g.chance(70)} },
		func() metrics.Metric { return metrics.UTMCampaign{Any: g.chance(70)} },
		func() metrics.Metric { return metrics.UTMContent{Any: g.chance(70)} },
		func() metrics.Metric { return metrics.UTMMedium{Any: g.chance(70)} },
		func() metrics.Metric { return metrics.UTMSource{Any: g.chance(70)} },
		func() metrics.Metric { return metrics.UTMTerm{Any: g.chance(70)} },
		func() metrics.Metric { return metrics.Visitors{} },
	}

	// the most common metrics are picked more often
	if g.chance(30) {
		return pickRandom(g.rng, []metrics.Metric{metrics.Visitors{}, metrics.Sessions{}, metrics.PageViews{}, metrics.Bounces{}})
	}

	for range 50 {
		m := all[g.rng.IntN(len(all))]()

		if g.table == "" || m.JoinTable() != "" || slices.Contains(m.Table(), g.table) || g.chance(20) {
			return m
		}
	}

	return all[g.rng.IntN(len(all))]()
}

func (g *randomRequestGenerator) filter(depth int) request.Filter {
	if depth > 0 && g.chance(20) {
		group := request.Filter{
			Operator: pickRandom(g.rng, []request.Operator{request.OperatorGroupAnd, request.OperatorGroupOr, request.OperatorGroupNot}),
		}

		// the dimension and values are ignored for groups
		if g.chance(5) {
			group.Dimension = g.filterDimension()
			group.Values = []any{g.value(group.Dimension)}
		}

		for range g.count(0, 3) {
			group.Filter = append(group.Filter, g.filter(depth-1))
		}

		return group
	}

	f := request.Filter{}

	if !g.chance(2) {
		f.Dimension = g.filterDimension()
	}

	f.Operator = g.operator(f.Dimension)

	for range g.count(0, 3) {
		f.Values = append(f.Values, g.value(f.Dimension))
	}

	return f
}

func (g *randomRequestGenerator) value(d dimensions.Dimension) any {
	// wrong or unusual types
	if g.chance(3) {
		return pickRandom(g.rng, []any{"abc", -1, 1.5, true, uint64(3), "", "12", nil})
	}

	switch d.(type) {
	case dimensions.Bounced:
		return pickRandom(g.rng, []any{true, false, 0, 1, "true"})
	case dimensions.Duration, dimensions.PageViews, dimensions.SessionEvents, dimensions.TimeOnPage,
		dimensions.VisitorID, dimensions.SessionID, dimensions.SiteID, dimensions.Platform, dimensions.Weekday:
		return pickRandom(g.rng, []any{0, 1, 2, 3, 60, uint64(4), "2", float64(1)})
	case dimensions.Day, dimensions.Week, dimensions.Month, dimensions.Year, dimensions.Hour,
		dimensions.Minute, dimensions.Time, dimensions.Start:
		return pickRandom(g.rng, []any{"2026-01-01", "2026-01-01 08:00:00", time.Date(2026, time.January, 1, 8, 0, 0, 0, time.UTC)})
	case dimensions.EventMetaKey:
		return pickRandom(g.rng, []any{"price", "position", "label", "ab-test", "a..b", "x\"y"})
	case dimensions.EventMeta, dimensions.EventMetaValue:
		return pickRandom(g.rng, []any{"hero", "text", 99.54, "67.9", 2, "Get in touch"})
	case dimensions.TagKey, dimensions.Tags:
		return pickRandom(g.rng, []any{"author", "ab-test"})
	}

	return pickRandom(g.rng, randomStrings)
}

func (g *randomRequestGenerator) orderBy(requestDimensions []dimensions.Dimension, requestMetrics []metrics.Metric) request.OrderBy {
	order := request.OrderBy{
		Direction: pickRandom(g.rng, []request.Direction{request.DirectionASC, request.DirectionDESC, ""}),
	}

	switch {
	case g.chance(10):
		if g.chance(50) {
			order.Dimension = g.dimension()
		} else {
			order.Metric = g.metric()
		}
	case len(requestDimensions) > 0 && (len(requestMetrics) == 0 || g.chance(50)):
		order.Dimension = pickRandom(g.rng, requestDimensions)
	case len(requestMetrics) > 0:
		order.Metric = pickRandom(g.rng, requestMetrics)
	}

	return order
}

func (g *randomRequestGenerator) count(min, max int) int {
	return min + g.rng.IntN(max-min+1)
}

func (g *randomRequestGenerator) chance(percent int) bool {
	return g.rng.IntN(100) < percent
}

func pickRandom[T any](rng *rand.Rand, list []T) T {
	return list[rng.IntN(len(list))]
}

func describeRequest(req request.Request) string {
	var b strings.Builder
	b.WriteString(fmt.Sprintf("dimensions=%s metrics=%s filter=%s order=%s pagination=%s options=%s period=%s",
		describeDimensions(req.Dimensions),
		describeMetrics(req.Metrics),
		describeFilters(req.Filter),
		describeOrderBy(req.OrderBy),
		describePagination(req.Pagination),
		describeOptions(req.Options),
		describePeriod(req.Period)))

	if req.SiteID != 1 {
		b.WriteString(fmt.Sprintf(" site=%d", req.SiteID))
	}

	return b.String()
}

func describeFunnelRequest(req request.FunnelRequest) string {
	steps := make([]string, 0, len(req.Filter))

	for _, step := range req.Filter {
		steps = append(steps, describeFilters(step))
	}

	return fmt.Sprintf("steps=[%s] consecutive=%t reverse=%t options=%s period=%s",
		strings.Join(steps, " "), req.Consecutive, req.Reverse, describeOptions(req.Options), describePeriod(req.Period))
}

func describeDimensions(list []dimensions.Dimension) string {
	parts := make([]string, 0, len(list))

	for _, d := range list {
		parts = append(parts, fmt.Sprintf("%#v", d))
	}

	return "[" + strings.Join(parts, " ") + "]"
}

func describeMetrics(list []metrics.Metric) string {
	parts := make([]string, 0, len(list))

	for _, m := range list {
		parts = append(parts, fmt.Sprintf("%#v", m))
	}

	return "[" + strings.Join(parts, " ") + "]"
}

func describeFilters(list []request.Filter) string {
	parts := make([]string, 0, len(list))

	for _, f := range list {
		if len(f.Filter) > 0 {
			parts = append(parts, fmt.Sprintf("group(op=%d %s)", f.Operator, describeFilters(f.Filter)))
		} else if f.Dimension != nil {
			parts = append(parts, fmt.Sprintf("%#v(op=%d values=%#v)", f.Dimension, f.Operator, f.Values))
		} else {
			parts = append(parts, fmt.Sprintf("nil(op=%d values=%#v)", f.Operator, f.Values))
		}
	}

	return "[" + strings.Join(parts, " ") + "]"
}

func describeOrderBy(list []request.OrderBy) string {
	parts := make([]string, 0, len(list))

	for _, o := range list {
		if o.Dimension != nil {
			parts = append(parts, fmt.Sprintf("%#v %s", o.Dimension, o.Direction))
		} else if o.Metric != nil {
			parts = append(parts, fmt.Sprintf("%#v %s", o.Metric, o.Direction))
		} else {
			parts = append(parts, "nil")
		}
	}

	return "[" + strings.Join(parts, ", ") + "]"
}

func describePagination(p *request.Pagination) string {
	if p == nil {
		return "nil"
	}

	return fmt.Sprintf("%+v", *p)
}

func describeOptions(o *request.Options) string {
	if o == nil {
		return "nil"
	}

	return fmt.Sprintf("%+v", *o)
}

func describePeriod(p request.Period) string {
	tz := "nil"

	if p.Timezone != nil {
		tz = p.Timezone.String()
	}

	compare := "nil"

	if p.Compare != nil {
		compare = fmt.Sprintf("%s..%s", p.Compare.From.Format(time.DateTime), p.Compare.To.Format(time.DateTime))
	}

	return fmt.Sprintf("{%s..%s tz=%s weekday=%d time=%t compare=%s imported=%s}",
		p.From.Format(time.DateTime), p.To.Format(time.DateTime), tz, p.WeekdayMode, p.IncludeTime, compare, p.ImportedUntil.Format(time.DateOnly))
}

func errorStrings(errs []error) []string {
	result := make([]string, 0, len(errs))

	for _, err := range errs {
		result = append(result, err.Error())
	}

	return result
}

// randomErrorKey normalizes an error message, so that similar errors are grouped together.
func randomErrorKey(msg string) string {
	if i := strings.LastIndexByte(strings.TrimSpace(msg), '\n'); i >= 0 {
		msg = strings.TrimSpace(msg)[i+1:]
	}

	for _, sep := range []string{" In scope", " In query", ": while ", ". Maybe you meant", ". Expected"} {
		if i := strings.Index(msg, sep); i >= 0 {
			msg = msg[:i]
		}
	}

	msg = errorQuoted.ReplaceAllString(msg, "X")
	msg = errorNumbers.ReplaceAllString(msg, "N")

	if len(msg) > 160 {
		msg = msg[:160]
	}

	return msg
}
