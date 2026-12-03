package ingest_test

import (
	"errors"
	"net/http"
	"sync"
	"testing"
	"time"

	"github.com/pirsch-analytics/pirsch/v7/pkg/db"
	"github.com/pirsch-analytics/pirsch/v7/pkg/ingest"
	"github.com/pirsch-analytics/pirsch/v7/pkg/ingest/session"
	"github.com/pirsch-analytics/pirsch/v7/pkg/model"
	"github.com/stretchr/testify/assert"
)

// TestSessionConcurrentEventsWithoutLock reproduces two nodes processing two events of the same session with the same timestamp
// at the same time, while the session lock is not held (the RedisMutex used to continue without a lock on error).
// Both nodes read the same session state, so that it is canceled twice, which leaves a -1 without a matching +1 in session_v7.
func TestSessionConcurrentEventsWithoutLock(t *testing.T) {
	storage := db.NewMock()
	cache := newSharedCache(storage, noLock{})
	runConcurrentEvents(t, storage, cache)
	assert.Len(t, storage.Events(), 2)
	assert.NotEmpty(t, inconsistentSessionStates(storage.Sessions()))
}

// TestSessionConcurrentEventsLockError makes sure requests are rejected if the session lock cannot be acquired.
func TestSessionConcurrentEventsLockError(t *testing.T) {
	storage := db.NewMock()
	cache := newSharedCache(storage, nil)
	nodeA := newNode(storage, cache)
	accepted, err := nodeA.Process(newRequest(time.Now().UTC(), "/contact", ""))
	assert.NoError(t, err)
	assert.True(t, accepted)
	cache.lock = errorLock{}
	accepted, err = nodeA.Process(newRequest(time.Now().UTC(), "/contact", "Enquiry sent"))
	assert.ErrorIs(t, err, errLock)
	assert.False(t, accepted)
	nodeA.Stop()
	assert.Len(t, storage.Sessions(), 1)
	assert.Empty(t, storage.Events())
}

// TestSessionConcurrentEventsWithLock is the same as TestSessionConcurrentEventsWithoutLock, but with a working lock.
func TestSessionConcurrentEventsWithLock(t *testing.T) {
	storage := db.NewMock()
	cache := newSharedCache(storage, nil)
	runConcurrentEvents(t, storage, cache)
	assert.Len(t, storage.Events(), 2)
	assert.Empty(t, inconsistentSessionStates(storage.Sessions()))
}

func runConcurrentEvents(t *testing.T, storage db.Storage, cache *sharedCache) {
	nodeA := newNode(storage, cache)
	nodeB := newNode(storage, cache)
	start := time.Now().UTC().Add(-time.Minute)

	// page view on node A
	accepted, err := nodeA.Process(newRequest(start, "/contact", ""))
	assert.NoError(t, err)
	assert.True(t, accepted)

	// two events with the same timestamp arrive at the same time on both nodes
	eventTime := start.Add(time.Second * 30)

	if _, ok := cache.lock.(noLock); ok {
		cache.barrier(2)
	}

	var wg sync.WaitGroup
	wg.Go(func() {
		_, err := nodeA.Process(newRequest(eventTime, "/contact", "Enquiry sent"))
		assert.NoError(t, err)
	})
	wg.Go(func() {
		_, err := nodeB.Process(newRequest(eventTime, "/contact", "Enquiry sent: Data"))
		assert.NoError(t, err)
	})
	wg.Wait()

	// next page view on node B
	_, err = nodeB.Process(newRequest(start.Add(time.Second*40), "/dashboard", ""))
	assert.NoError(t, err)
	nodeA.Stop()
	nodeB.Stop()
}

// inconsistentSessionStates returns all session versions that have been canceled more often than they have been stored.
// ClickHouse keeps such rows as a -1 without a matching +1 when collapsing the session table.
func inconsistentSessionStates(sessions []model.Session) []uint16 {
	sign := make(map[uint16]int)

	for _, s := range sessions {
		sign[s.Version] += int(s.Sign)
	}

	var versions []uint16

	for version, sum := range sign {
		if sum < 0 || sum > 1 {
			versions = append(versions, version)
		}
	}

	return versions
}

func newNode(storage db.Storage, cache session.Cache) *ingest.Pipe {
	return ingest.NewPipe(ingest.PipeOptions{Storage: storage}).
		Use(session.NewSession(1, 2, "salt", cache, 100))
}

func newRequest(t time.Time, path, event string) *ingest.Request {
	r, _ := http.NewRequest(http.MethodGet, "https://example.com"+path, nil)
	r.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/146.0.0.0 Safari/537.36 Edg/146.0.0.0")
	return &ingest.Request{
		Request:   r,
		SiteID:    1,
		IP:        "1.2.3.4",
		Time:      t,
		Path:      path,
		EventName: event,
		Browser:   "Edge",
	}
}

// sharedCache shares the session state between nodes (like Redis does).
// The lock can be replaced to simulate failures. The barrier makes sure concurrent requests read the session before any of them updated it.
type sharedCache struct {
	*session.MemCache
	lock session.Mutex
	wg   *sync.WaitGroup
	m    sync.Mutex
}

func newSharedCache(storage db.Storage, lock session.Mutex) *sharedCache {
	return &sharedCache{
		MemCache: session.NewMemCache(storage, 100),
		lock:     lock,
	}
}

func (c *sharedCache) barrier(n int) {
	c.m.Lock()
	defer c.m.Unlock()
	c.wg = new(sync.WaitGroup)
	c.wg.Add(n)
}

func (c *sharedCache) Get(siteID, fingerprint uint64, maxAge time.Time) *model.Session {
	s := c.MemCache.Get(siteID, fingerprint, maxAge)
	c.m.Lock()
	wg := c.wg
	c.m.Unlock()

	if wg != nil {
		wg.Done()
		wg.Wait()
		c.m.Lock()
		c.wg = nil
		c.m.Unlock()
	}

	return s
}

func (c *sharedCache) NewMutex(siteID, fingerprint uint64) session.Mutex {
	if c.lock != nil {
		return c.lock
	}

	return c.MemCache.NewMutex(siteID, fingerprint)
}

type noLock struct{}

func (noLock) Lock() error { return nil }
func (noLock) Unlock()     {}

var errLock = errors.New("lock error")

type errorLock struct{}

func (errorLock) Lock() error { return errLock }
func (errorLock) Unlock()     {}
