package ingest

import (
	"log/slog"
	"time"

	"github.com/pirsch-analytics/pirsch/v7/pkg/db"
)

// PipeOptions is the configuration for a Pipe.
type PipeOptions struct {
	// Storage is the data storage to be used for this Pipe.
	Storage db.Storage

	// RequestChannelBufferSize is the channel buffer size for the data ingestion.
	// Defaults to 200.
	RequestChannelBufferSize int

	// Worker is the number of workers collecting and storing requests in batch.
	Worker int

	// WorkerBufferSize sets the size for the data ingestion buffer per type (session, page view, event, request) per Worker.
	WorkerBufferSize int

	// WorkerTimeout sets the maximum waiting time before the worker buffers are flushed.
	WorkerTimeout time.Duration

	// LogRequest will enable request logging if set to true, including the User-Agent, header, visitor ID, ...
	LogRequest bool

	// LogIP will log the request IP in the Storage if set to true.
	// This option depends on LogRequest.
	LogIP bool

	// Logger is the logger for the Pipe.
	// If not set, the default slog.Logger will be used.
	Logger *slog.Logger
}

func (options *PipeOptions) validate() {
	if options.RequestChannelBufferSize < 1 {
		options.RequestChannelBufferSize = 200
	}

	if options.Worker < 1 {
		options.Worker = 10
	}

	if options.WorkerBufferSize < 1 {
		options.WorkerBufferSize = 100
	}

	if options.WorkerTimeout <= 0 {
		options.WorkerTimeout = time.Second * 5
	}

	if options.Logger == nil {
		options.Logger = slog.Default()
	}
}
