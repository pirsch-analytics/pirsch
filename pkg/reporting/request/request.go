package request

import (
	"context"
	"encoding/json/v2"
	"errors"
	"regexp"
	"slices"

	"github.com/pirsch-analytics/pirsch/v7/pkg/reporting/dimensions"
	"github.com/pirsch-analytics/pirsch/v7/pkg/reporting/metrics"
)

var (
	metaKeyValidKeySegment = regexp.MustCompile(`^[\p{L}\p{N}_ -]+$`)
	columnNameValid        = regexp.MustCompile(`^[a-zA-Z_][a-zA-Z0-9_]*$`)
)

// Request generates a report.Report.
type Request struct {
	// Ctx can be used to set a timeout or to cancel queries.
	Ctx context.Context

	// SiteID is the site ID for the request.
	SiteID uint64

	// Period is the period and timezone for the report.Report.
	Period Period

	// Metrics is a list of result fields for the report.Report.
	Metrics []metrics.Metric

	// Dimensions is a list of attributes for the Request.
	Dimensions []dimensions.Dimension

	// Filter filters the results for a report.Report.
	// Top-level filters are connected using the AND operator by default.
	// To use other operators, they need to be set in the Filter recursively.
	Filter []Filter

	// OrderBy sorts the result fields of a report.Report.
	OrderBy []OrderBy

	// Pagination limits the number of results for a report.Report.
	Pagination *Pagination

	// Options are optional fields for the Request.
	Options *Options
}

// Validate validates the Request and returns an error if a report.Report cannot be constructed for the specified fields.
func (r *Request) Validate() []error {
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

	errs = append(errs, r.validateFields()...)

	if len(errs) > 0 {
		return errs
	}

	return nil
}

// validateFields validates the dimensions, metrics, filters, and order and whether they can be combined.
func (r *Request) validateFields() []error {
	errs := make([]error, 0)

	if len(r.Dimensions) == 0 && len(r.Metrics) == 0 {
		errs = append(errs, errors.New("at least one dimension or metric is required"))
	}

	errs = append(errs, validateDimensions(r.Dimensions)...)
	errs = append(errs, validateMetrics(r.Metrics)...)

	// the following checks require all dimensions and metrics to be set
	if slices.Contains(r.Dimensions, nil) || slices.Contains(r.Metrics, nil) {
		return errs
	}

	for _, f := range r.Filter {
		errs = append(errs, validateFilterValues(f)...)
	}

	errs = append(errs, validateOrderBy(r.OrderBy, r.Dimensions, r.Metrics)...)

	if r.Options != nil && r.Options.IncludeImportedStatistics && !r.Period.ImportedUntil.IsZero() {
		if err := validateImportedStatistics(r.Dimensions); err != nil {
			errs = append(errs, err)
		} else {
			if err := validateImportedStatisticsFilter(r.Dimensions, r.Filter); err != nil {
				errs = append(errs, err)
			}

			if err := validateImportedStatisticsMetrics(r.Dimensions, r.Metrics); err != nil {
				errs = append(errs, err)
			}
		}
	}

	// the combination can only be checked if the fields are valid on their own
	if len(errs) == 0 {
		errs = append(errs, r.validateCombination()...)
	}

	return errs
}

// String implements the fmt.Stringer interface.
func (r *Request) String() string {
	b, _ := json.Marshal(r)
	return string(b)
}
