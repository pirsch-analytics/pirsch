package integration

import (
	"testing"

	"github.com/pirsch-analytics/pirsch/v7/pkg/db"
	"github.com/pirsch-analytics/pirsch/v7/pkg/ingest"
	"github.com/pirsch-analytics/pirsch/v7/pkg/ingest/channel"
	"github.com/pirsch-analytics/pirsch/v7/pkg/ingest/gad"
	"github.com/pirsch-analytics/pirsch/v7/pkg/ingest/geo"
	"github.com/pirsch-analytics/pirsch/v7/pkg/ingest/header"
	"github.com/pirsch-analytics/pirsch/v7/pkg/ingest/ip"
	"github.com/pirsch-analytics/pirsch/v7/pkg/ingest/language"
	"github.com/pirsch-analytics/pirsch/v7/pkg/ingest/referrer"
	"github.com/pirsch-analytics/pirsch/v7/pkg/ingest/screen"
	"github.com/pirsch-analytics/pirsch/v7/pkg/ingest/session"
	"github.com/pirsch-analytics/pirsch/v7/pkg/ingest/ua"
	"github.com/pirsch-analytics/pirsch/v7/pkg/ingest/utm"
	"github.com/stretchr/testify/assert"
)

type pipelineOptions struct {
	worker int
}

func newPipeline(t *testing.T, options pipelineOptions) (*ingest.Pipe, *db.Mock, *session.MemCache) {
	s := db.NewMock()
	c := session.NewMemCache(s, 1000)
	ipFilter := ip.NewList()
	ipFilter.Update([]string{"89.123.21.128"}, nil, nil, nil, nil, nil)
	geoDB, _ := geo.NewGeo("", "", "")
	assert.NoError(t, geoDB.UpdateFromFile("../../../test/GeoIP2-City-Test.mmdb"))
	return ingest.NewPipe(ingest.PipeOptions{
		Storage:    s,
		Worker:     options.worker,
		LogRequest: true,
	}).Use(ip.NewIP(ip.DefaultHeaderParser, nil),
		referrer.NewReferrer(referrer.Groups),
		ua.NewUserAgent(),
		geoDB,
		channel.NewChannel(channel.List),
		language.NewLanguage(),
		screen.NewScreen(screen.Classes),
		utm.NewUTM(),
		gad.NewGAD(),
		header.NewBotFilter(),
		ip.NewBotFilter([]ip.Filter{ipFilter}),
		referrer.NewBotFilter(),
		ua.NewBotFilter(),
		session.NewSession(1, 2, "salt", c, 200)), s, c
}
