package request

import (
	"encoding/json/v2"
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/pirsch-analytics/pirsch/v7/pkg/reporting/dimensions"
)

const (
	OperatorGroupAnd Operator = iota
	OperatorGroupOr
	OperatorGroupNot

	OperatorIs
	OperatorIsNot
	OperatorContains
	OperatorContainsNot
	OperatorMatches
	OperatorMatchesNot
	OperatorGreater
	OperatorGreaterOrEqual
	OperatorLess
	OperatorLessOrEqual
)

// Operator is an operator for a Filter.
type Operator int

// IsComparison returns true if the Operator is a numeric comparison (greater, less, ...).
func (o Operator) IsComparison() bool {
	return o == OperatorGreater ||
		o == OperatorGreaterOrEqual ||
		o == OperatorLess ||
		o == OperatorLessOrEqual
}

// isEquality returns true if the Operator compares a dimension for equality.
// This is the default for filters on a dimension, unless another operator is set.
func (o Operator) isEquality() bool {
	switch o {
	case OperatorIsNot, OperatorContains, OperatorContainsNot, OperatorMatches, OperatorMatchesNot:
		return false
	default:
		return !o.IsComparison()
	}
}

// Filter filters for a Dimension connected by a logical Operator.
type Filter struct {
	Operator  Operator
	Dimension dimensions.Dimension
	Values    []any
	Filter    []Filter
}

// NumericValues converts the Filter Values to uint64 for numeric dimensions.
// Accepted values are integers, integral floats (as decoded from JSON), numeric strings and booleans (true = 1, false = 0).
func (f *Filter) NumericValues() ([]any, error) {
	values := make([]any, 0, len(f.Values))

	for _, v := range f.Values {
		n, err := f.numericFilterValue(v)

		if err != nil {
			return nil, fmt.Errorf("filter value for dimension '%s': %w", f.Dimension.String(), err)
		}

		if _, ok := f.Dimension.(dimensions.Bounced); ok && n > 1 {
			return nil, fmt.Errorf("filter value for dimension '%s' must be true/false or 0/1", f.Dimension.String())
		}

		values = append(values, n)
	}

	return values, nil
}

// FloatValues converts the Filter Values to float64 to compare them numerically (e.g. for event metadata).
// Accepted values are numbers and numeric strings.
func (f *Filter) FloatValues() ([]any, error) {
	values := make([]any, 0, len(f.Values))

	for _, v := range f.Values {
		n, err := f.anyToFloatFilterValue(v)

		if err != nil {
			return nil, fmt.Errorf("filter value for dimension '%s': %w", f.Dimension.String(), err)
		}

		values = append(values, n)
	}

	return values, nil
}

// String implements the fmt.Stringer interface.
func (f *Filter) String() string {
	b, _ := json.Marshal(f)
	return string(b)
}

func (f *Filter) numericFilterValue(v any) (uint64, error) {
	switch n := v.(type) {
	case bool:
		if n {
			return 1, nil
		}

		return 0, nil
	case int:
		return f.signedFilterValue(int64(n))
	case int8:
		return f.signedFilterValue(int64(n))
	case int16:
		return f.signedFilterValue(int64(n))
	case int32:
		return f.signedFilterValue(int64(n))
	case int64:
		return f.signedFilterValue(n)
	case uint:
		return uint64(n), nil
	case uint8:
		return uint64(n), nil
	case uint16:
		return uint64(n), nil
	case uint32:
		return uint64(n), nil
	case uint64:
		return n, nil
	case float32:
		return f.floatFilterValue(float64(n))
	case float64:
		return f.floatFilterValue(n)
	case string:
		s := strings.TrimSpace(n)

		switch strings.ToLower(s) {
		case "true":
			return 1, nil
		case "false":
			return 0, nil
		}

		u, err := strconv.ParseUint(s, 10, 64)

		if err != nil {
			return 0, fmt.Errorf("'%s' is not a positive integer", n)
		}

		return u, nil
	}

	return 0, fmt.Errorf("unsupported value type %T", v)
}

func (f *Filter) signedFilterValue(n int64) (uint64, error) {
	if n < 0 {
		return 0, fmt.Errorf("value %d must not be negative", n)
	}

	return uint64(n), nil
}

func (f *Filter) anyToFloatFilterValue(v any) (float64, error) {
	switch n := v.(type) {
	case int:
		return float64(n), nil
	case int8:
		return float64(n), nil
	case int16:
		return float64(n), nil
	case int32:
		return float64(n), nil
	case int64:
		return float64(n), nil
	case uint:
		return float64(n), nil
	case uint8:
		return float64(n), nil
	case uint16:
		return float64(n), nil
	case uint32:
		return float64(n), nil
	case uint64:
		return float64(n), nil
	case float32:
		return float64(n), nil
	case float64:
		if math.IsNaN(n) || math.IsInf(n, 0) {
			return 0, fmt.Errorf("value %v is not a valid number", n)
		}

		return n, nil
	case string:
		parsed, err := strconv.ParseFloat(strings.TrimSpace(n), 64)

		if err != nil || math.IsNaN(parsed) || math.IsInf(parsed, 0) {
			return 0, fmt.Errorf("'%s' is not a number", n)
		}

		return parsed, nil
	}

	return 0, fmt.Errorf("unsupported value type %T", v)
}

func (f *Filter) floatFilterValue(n float64) (uint64, error) {
	if n < 0 || n != math.Trunc(n) || n > math.MaxUint64 {
		return 0, fmt.Errorf("value %v must be a positive integer", n)
	}

	return uint64(n), nil
}
