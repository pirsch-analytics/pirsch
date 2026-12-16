package report

import (
	"encoding/json/v2"

	"github.com/pirsch-analytics/pirsch/v7/pkg/reporting/request"
)

// FunnelReport returns the results for a request.FunnelRequest.
type FunnelReport struct {
	// Request is the request.FunnelRequest for this report.
	Request request.FunnelRequest

	// Steps is an ordered list of funnel steps.
	Steps []FunnelStep

	// Meta contains metadata information for this report.
	Meta Meta
}

// FunnelStep is the statistics for a funnel step.
type FunnelStep struct {
	// Step is the number of the step starting at 1.
	Step uint8

	// Visitors is the unique number of visitors.
	Visitors uint64

	// RelativeVisitors is the relative number of visitors.
	RelativeVisitors float64

	// PreviousVisitors is the unique number of visitors from the previous step.
	PreviousVisitors uint64

	// RelativePreviousVisitors is the relative number of visitors from the previous step.
	RelativePreviousVisitors float64

	// Dropped is the unique number of visitors dropped from the previous step.
	Dropped uint64

	// DropOff is the relative number of visitors dropped from the previous step.
	DropOff float64
}

// FunnelNextReport returns the results for a request.FunnelNextRequest.
type FunnelNextReport struct {
	// Request is the request.FunnelNextRequest for this report.
	Request request.FunnelNextRequest

	// Visitors is the unique number of visitors that reached the last step.
	Visitors uint64

	// NoFurtherAction is the unique number of visitors without a page view or event following the last step.
	NoFurtherAction uint64

	// Actions is the list of page views and events following the last step, ordered by visitors.
	Actions []FunnelNextAction

	// Meta contains metadata information for this report.
	Meta Meta
}

// FunnelNextAction is a page view or event following the last step of a funnel.
type FunnelNextAction struct {
	// Path is the path for page views. It's empty for events.
	Path string

	// Event is the event name for events. It's empty for page views.
	Event string

	// Visitors is the unique number of visitors.
	Visitors uint64
}

// String implements the fmt.Stringer interface.
func (f *FunnelReport) String() string {
	b, _ := json.Marshal(f)
	return string(b)
}

// String implements the fmt.Stringer interface.
func (s *FunnelStep) String() string {
	b, _ := json.Marshal(s)
	return string(b)
}

// String implements the fmt.Stringer interface.
func (f *FunnelNextReport) String() string {
	b, _ := json.Marshal(f)
	return string(b)
}

// String implements the fmt.Stringer interface.
func (f *FunnelNextAction) String() string {
	b, _ := json.Marshal(f)
	return string(b)
}
