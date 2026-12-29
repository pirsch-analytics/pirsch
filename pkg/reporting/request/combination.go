package request

import (
	"fmt"
	"reflect"
	"slices"

	"github.com/pirsch-analytics/pirsch/v7/pkg"
	"github.com/pirsch-analytics/pirsch/v7/pkg/reporting/dimensions"
	"github.com/pirsch-analytics/pirsch/v7/pkg/reporting/metrics"
)

// selectField is a dimension or metric selected in a query.
type selectField struct {
	name       string
	value      any
	column     string
	expression string
	args       []any // arguments to tell apart identical expressions
	plain      bool
	shadows    bool
}

// validateCombination checks whether the dimensions, metrics, and filters can be combined into valid queries.
// This requires all fields to be valid on their own.
func (r *Request) validateCombination() []error {
	primary, join := r.Tables()

	if err := r.validateDimensionTables(primary); err != nil {
		return []error{err}
	}

	if errs := r.validateMetricTables(primary, join); len(errs) > 0 {
		return errs
	}

	primaryMetrics := make([]metrics.Metric, 0, len(r.Metrics))
	joinMetrics := make([]metrics.Metric, 0)

	for _, m := range r.Metrics {
		if join != "" && m.JoinTable() == join {
			joinMetrics = append(joinMetrics, m)
		} else {
			primaryMetrics = append(primaryMetrics, m)
		}
	}

	errs := r.validateSelect(primary, primaryMetrics)

	if len(joinMetrics) > 0 {
		errs = append(errs, r.validateSelect(join, joinMetrics)...)
	}

	return errs
}

// validateDimensionTables checks that all dimensions can be selected from the primary table.
func (r *Request) validateDimensionTables(primary string) error {
	for _, d := range r.Dimensions {
		if dimensionAvailable(d, primary) {
			continue
		}

		for _, other := range r.Dimensions {
			if !tablesIntersect(d.Table(), other.Table()) {
				return fmt.Errorf("dimensions '%s' and '%s' cannot be combined", d.String(), other.String())
			}
		}

		return fmt.Errorf("dimension '%s' cannot be combined with the other dimensions", d.String())
	}

	return nil
}

// validateMetricTables checks that all metrics can be calculated from the primary or join table
// and that all dimensions are available in the join table for metrics that need to be joined.
func (r *Request) validateMetricTables(primary, join string) []error {
	errs := make([]error, 0)

	for _, m := range r.Metrics {
		joinTable := m.JoinTable()

		if joinTable == "" || joinTable == primary {
			continue
		}

		if joinTable == join {
			for _, d := range r.Dimensions {
				if !dimensionAvailable(d, join) {
					errs = append(errs, fmt.Errorf("metric '%s' cannot be combined with dimension '%s'", m.String(), d.String()))
					break
				}
			}

			continue
		}

		// only one table can be joined
		for _, other := range r.Metrics {
			if other.JoinTable() == join {
				errs = append(errs, fmt.Errorf("metric '%s' cannot be combined with metric '%s'", m.String(), other.String()))
				break
			}
		}
	}

	return errs
}

// validateSelect checks that the selected dimensions and metrics for a query on given table do not interfere.
func (r *Request) validateSelect(table string, selectMetrics []metrics.Metric) []error {
	fields := r.selectFields(table, selectMetrics)
	errs := make([]error, 0)

	// columns must be unique, unless they select the same value
	for i, a := range fields {
		for _, b := range fields[i+1:] {
			if a.column == b.column && !(a.plain && b.plain) && (a.expression != b.expression || !reflect.DeepEqual(a.args, b.args)) && !reflect.DeepEqual(a.value, b.value) {
				errs = append(errs, fmt.Errorf("%s and %s cannot be combined, as both use the column '%s'", a.name, b.name, a.column))
			}
		}
	}

	// columns hiding a table column must not be used by other fields
	for _, a := range fields {
		if !a.shadows {
			continue
		}

		for _, b := range fields {
			if a.column != b.column && !isRequiredMetric(b.value, a.value) && referencesColumn(b.expression, a.column) {
				errs = append(errs, fmt.Errorf("%s and %s cannot be combined", a.name, b.name))
			}
		}
	}

	// metrics that are not aggregated must be grouped by a dimension
	aggregated := len(r.Dimensions) > 0 || table == pkg.TableSessions || slices.ContainsFunc(fields, func(f selectField) bool {
		_, ok := f.value.(metrics.Metric)
		return ok && !f.plain
	})

	if aggregated {
		for _, m := range fields {
			if _, ok := m.value.(metrics.Metric); !ok || !m.plain {
				continue
			}

			if !slices.ContainsFunc(fields, func(d selectField) bool {
				_, ok := d.value.(dimensions.Dimension)
				return ok && d.plain && d.column == m.column
			}) {
				errs = append(errs, fmt.Errorf("%s is not aggregated and requires a dimension for the column '%s'", m.name, m.column))
			}
		}
	}

	return errs
}

func (r *Request) selectFields(table string, selectMetrics []metrics.Metric) []selectField {
	fields := make([]selectField, 0, len(r.Dimensions)+len(selectMetrics))
	dimensionOptions := &dimensions.DimensionExpressionOptions{
		Timezone:    r.Period.Timezone,
		WeekdayMode: int(r.Period.WeekdayMode),
	}

	for _, d := range r.Dimensions {
		expression := d.Expression(dimensionOptions)
		args := d.Args()
		shadows := expression != ""

		switch dim := d.(type) {
		case dimensions.Start, dimensions.Time:
			// the timezone conversion keeps the type and value
			shadows = false
		case dimensions.Referrer:
			shadows = dim.Any
		case dimensions.EventMeta:
			// values are selected from a subcolumn and cast depending on the path, type, and function
			if dim.Path != "" {
				expression = "meta_data.value"
				args = []any{dim}
			}
		case dimensions.EventMetaValue:
			if dim.Path != "" {
				expression = "meta_data.value"
				args = []any{dim}
			}
		}

		fields = append(fields, selectField{
			name:       fmt.Sprintf("dimension '%s'", d.String()),
			value:      d,
			column:     d.Column(table),
			expression: expression,
			args:       args,
			plain:      expression == "",
			shadows:    shadows,
		})
	}

	for _, m := range selectMetrics {
		expression, _ := m.Expression(&metrics.MetricExpressionOptions{
			Table:  table,
			Sample: r.Options != nil && r.Options.Sample > 0,
		})

		// the time on page is joined on the path
		if _, ok := m.(metrics.AvgTimeOnPage); ok {
			if table == pkg.TableSessions {
				expression += " entry_path"
			} else {
				expression += " path"
			}
		}

		fields = append(fields, selectField{
			name:       fmt.Sprintf("metric '%s'", m.String()),
			value:      m,
			column:     m.Column(),
			expression: expression,
			plain:      expression == "",
			shadows:    expression != "",
		})
	}

	return fields
}

func isRequiredMetric(value, required any) bool {
	m, ok := value.(metrics.Metric)

	if !ok {
		return false
	}

	r := requiredMetric(m)
	return r != nil && reflect.TypeOf(r) == reflect.TypeOf(required)
}

// referencesColumn returns true if the SQL expression references the column without a table qualifier.
func referencesColumn(expression, column string) bool {
	if column == "" {
		return false
	}

	for i := 0; i+len(column) <= len(expression); i++ {
		if expression[i:i+len(column)] != column {
			continue
		}

		before, after := i-1, i+len(column)

		// quoted identifiers
		if before >= 0 && expression[before] == '"' {
			if after >= len(expression) || expression[after] != '"' {
				continue
			}

			before--
			after++
		}

		if before >= 0 && (isIdentifierChar(expression[before]) || expression[before] == '.') {
			continue
		}

		// subcolumns are resolved from the table column
		if after < len(expression) && (isIdentifierChar(expression[after]) || expression[after] == '.') {
			continue
		}

		return true
	}

	return false
}

func isIdentifierChar(c byte) bool {
	return c == '_' || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9')
}

// dimensionAvailable returns true if the dimension can be selected from given table.
// Besides the tables listed by the dimension, it can be selected from all tables containing its column,
// which can be mapped to a different column for the table (like the path to the entry path for sessions).
func dimensionAvailable(d dimensions.Dimension, table string) bool {
	if slices.Contains(d.Table(), table) {
		return true
	}

	return d.Expression(&dimensions.DimensionExpressionOptions{}) == "" && slices.Contains(tableColumns[table], d.Column(table))
}

func tablesIntersect(a, b []string) bool {
	for _, t := range a {
		if slices.Contains(b, t) {
			return true
		}
	}

	return false
}
