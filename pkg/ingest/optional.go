package ingest

// Optional holds an optional value.
type Optional[T any] struct {
	value T
	ok    bool
}

// Some returns a set Optional.
func Some[T any](value T) Optional[T] {
	return Optional[T]{value: value, ok: true}
}

// None returns an empty Optional.
func None[T any]() Optional[T] {
	return Optional[T]{}
}

// Get returns the value and true if the value is set.
// It must only be used if it returns true.
func (o *Optional[T]) Get() (T, bool) {
	return o.value, o.ok
}

// IsSet reports whether a value is present.
func (o Optional[T]) IsSet() bool {
	return o.ok
}

// Or returns the value if set, otherwise the default value.
func (o Optional[T]) Or(v T) T {
	if o.ok {
		return o.value
	}

	return v
}

// Set sets the value.
func (o *Optional[T]) Set(value T) {
	o.value = value
	o.ok = true
}

// Unset unsets and returns the value.
func (o *Optional[T]) Unset() T {
	v := o.value
	var zero T
	o.value = zero
	o.ok = false
	return v
}
