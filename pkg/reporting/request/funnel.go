package request

import (
	"context"
	"encoding/json/v2"
	"errors"
	"fmt"

	"github.com/pirsch-analytics/pirsch/v7/pkg/reporting/dimensions"
)

// FunnelRequest generates a funnel.
type FunnelRequest struct {
	// Ctx can be used to set a timeout or to cancel queries.
	Ctx context.Context

	// SiteID is the site ID for the request.
	SiteID uint64

	// Period is the period and timezone for the report.FunnelReport.
	Period Period

	// Filter filters the results for a report.FunnelReport per step.
	// Top-level filters are connected using the AND operator by default.
	// To use other operators, they need to be set in the Filter recursively.
	Filter [][]Filter

	// Consecutive requires each step to directly follow the previous step,
	// without any other page views or events in between.
	Consecutive bool

	// Reverse reverses the direction of the funnel, so that each step must happen before the previous step.
	Reverse bool

	// Options are optional fields for the FunnelRequest.
	Options *Options
}

// FunnelNextRequest generates a breakdown of the page views and events directly following
// (or preceding if Reverse is set) the last step of a funnel.
type FunnelNextRequest struct {
	FunnelRequest

	// Search filters the next page views and events by path or event name (contains).
	Search string

	// Pagination limits the number of results for the report.FunnelNextReport.
	Pagination *Pagination
}

// Validate validates the FunnelRequest and returns an error if a report.FunnelReport cannot be constructed for the specified fields.
func (r *FunnelRequest) Validate() []error {
	if r.Ctx == nil {
		r.Ctx = context.Background()
	}

	if r.Options == nil {
		r.Options = new(Options)
	}

	errs := make([]error, 0)

	if err := r.Period.validate(); err != nil {
		errs = append(errs, err)
	}

	if err := validateSiteID(r.SiteID); err != nil {
		errs = append(errs, err)
	}

	if len(r.Filter) < 2 {
		errs = append(errs, errors.New("funnels must have at least two filter steps"))
	} else {
		errs = append(errs, r.validateSteps()...)
	}

	if r.Options != nil && r.Options.IncludeImportedStatistics && !r.Period.ImportedUntil.IsZero() {
		errs = append(errs, errors.New("funnels do not support imported statistics"))
	}

	if len(errs) > 0 {
		return errs
	}

	return nil
}

func (r *FunnelRequest) validateSteps() []error {
	errs := make([]error, 0)

	for i, filter := range r.Filter {
		if len(filter) == 0 {
			errs = append(errs, fmt.Errorf("funnel step %d filters must not be empty", i+1))
			continue
		}

		step := r.stepRequest(filter)

		for _, err := range step.validateFields() {
			errs = append(errs, fmt.Errorf("funnel step %d: %w", i+1, err))
		}
	}

	return errs
}

// stepRequest returns the Request used to select the sessions for a funnel step.
func (r *FunnelRequest) stepRequest(filter []Filter) Request {
	options := Options{}

	if r.Options != nil {
		options.Sample = r.Options.Sample
	}

	return Request{
		SiteID:     r.SiteID,
		Period:     r.Period,
		Dimensions: []dimensions.Dimension{dimensions.VisitorID{}, dimensions.SessionID{}},
		Filter:     filter,
		Options:    &options,
	}
}

// String implements the fmt.Stringer interface.
func (r *FunnelRequest) String() string {
	b, _ := json.Marshal(r)
	return string(b)
}

// Validate validates the FunnelNextRequest and returns an error if a report.FunnelNextReport cannot be constructed for the specified fields.
func (r *FunnelNextRequest) Validate() []error {
	if r.Ctx == nil {
		r.Ctx = context.Background()
	}

	if r.Options == nil {
		r.Options = new(Options)
	}

	errs := make([]error, 0)

	if err := r.Period.validate(); err != nil {
		errs = append(errs, err)
	}

	if err := validateSiteID(r.SiteID); err != nil {
		errs = append(errs, err)
	}

	if len(r.Filter) == 0 {
		errs = append(errs, errors.New("at least one funnel step is required"))
	} else {
		errs = append(errs, r.validateSteps()...)
	}

	if r.Options != nil && r.Options.IncludeImportedStatistics && !r.Period.ImportedUntil.IsZero() {
		errs = append(errs, errors.New("funnels do not support imported statistics"))
	}

	if len(errs) > 0 {
		return errs
	}

	return nil
}

// String implements the fmt.Stringer interface.
func (r *FunnelNextRequest) String() string {
	b, _ := json.Marshal(r)
	return string(b)
}
