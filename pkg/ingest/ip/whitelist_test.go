package ip

import (
	"net/http"
	"testing"

	"github.com/pirsch-analytics/pirsch/v7/pkg/ingest"
	"github.com/stretchr/testify/assert"
)

func TestDefaultWhitelist(t *testing.T) {
	v4, v6 := defaultWhitelist()
	assert.NotEmpty(t, v4)
	assert.NotEmpty(t, v6)
	assert.True(t, isDefaultWhitelisted("172.224.226.1"))
	assert.False(t, isDefaultWhitelisted("79.192.0.1"))
	assert.False(t, isDefaultWhitelisted("invalid"))

	list := NewList()
	list.Update([]string{"172.224.226.1", "79.192.0.1"}, nil, nil, nil, nil, nil)
	f := NewBotFilter([]Filter{list})
	r, _ := http.NewRequest(http.MethodGet, "/", nil)
	cancel, err := f.Step(&ingest.Request{Request: r, IP: "172.224.226.1"})
	assert.NoError(t, err)
	assert.False(t, cancel)
	cancel, err = f.Step(&ingest.Request{Request: r, IP: "79.192.0.1"})
	assert.NoError(t, err)
	assert.True(t, cancel)
}
