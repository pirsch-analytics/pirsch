package session

import (
	"fmt"
	"time"

	"github.com/pirsch-analytics/pirsch/v7/pkg/model"
)

// Mutex locks a session.
type Mutex interface {
	// Lock acquires the lock or returns an error if it cannot be acquired.
	Lock() error

	// Unlock releases the lock.
	Unlock()
}

// Cache is a session cache.
type Cache interface {
	// Get returns a session for a given client ID, fingerprint, and offset.
	Get(uint64, uint64, time.Time) *model.Session

	// Put stores a session for given client ID and fingerprint.
	Put(uint64, uint64, *model.Session)

	// Clear clears the cache.
	Clear()

	// NewMutex creates a new mutex for given client ID and fingerprint.
	NewMutex(uint64, uint64) Mutex
}

func getSessionKey(siteID, fingerprint uint64) string {
	return fmt.Sprintf("%d_%d", siteID, fingerprint)
}
