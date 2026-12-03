package set

import (
	"fmt"
	"strings"
)

type (
	empty struct{}

	Set[T comparable] struct {
		contents map[T]empty
	}

	// ForEachFunction consumes a value from the Set
	ForEachFunction[T comparable] func(value T)

	// ForEachStoppingFuncion consumes a value from the Set and returns if the iteration should stop (true) or not (false)
	ForEachStoppingFunction[T comparable] func(value T) bool

	// MapFunction takes a T value and returns an R value.
	MapFunction[T comparable, R comparable] func(value T) R
)

// New creates a new Set containing the provided values
func New[T comparable](values ...T) *Set[T] {
	return NewFromSlice(values)
}

// NewFromSlice creates a new Set based on a slice
func NewFromSlice[T comparable](values []T) *Set[T] {
	set := Set[T]{map[T]empty{}}
	return set.AddAll(values)
}

// NewFor creates an empty Set to contain elements like the argument
func NewFor[T comparable](_ T) *Set[T] {
	return &Set[T]{map[T]empty{}}
}

// String returns a string representation of the Set.
func (s Set[T]) String() string {
	str := strings.Builder{}
	fmt.Fprint(&str, "<")
	s.ForEach(func(value T) {
		fmt.Fprintf(&str, " %v", value)
	})
	fmt.Fprint(&str, " >")
	return str.String()
}

// Values returns the values in the Set as a new slice.
func (s Set[T]) Values() []T {
	vals := []T{}
	s.ForEach(func(value T) {
		vals = append(vals, value)
	})
	return vals
}

// Add adds a value to the Set and returns the Set for fluent access.
func (s *Set[T]) Add(value T) *Set[T] {
	(*s).contents[value] = empty{}
	return s
}

// AddAll adds all values to the Set and returns the Set for fluent access.
func (s *Set[T]) AddAll(values []T) *Set[T] {
	for _, value := range values {
		s.Add(value)
	}
	return s
}

// Has checks if the Set contains the value.
func (s Set[T]) Has(value T) bool {
	_, ok := s.contents[value]
	return ok
}

// Len returns the amount of elements in the Set.
func (s Set[T]) Len() int {
	return len(s.contents)
}

// IsEmpty checks if the Set is empty or not
func (s Set[T]) IsEmpty() bool {
	return len(s.contents) == 0
}

// Equals checks if this and the other Set have exactly the same values.
func (s *Set[T]) Equals(other *Set[T]) bool {
	if s.Len() != other.Len() {
		return false
	}

	same := true
	s.ForEachStopping(func(v T) bool {
		if !other.Has(v) {
			same = false
		}
		return same
	})

	return same
}

// Remove removes the value from the Set and returns the Set for fluent access. If the value was not present, nothing changes.
func (s *Set[T]) Remove(value T) *Set[T] {
	delete((*s).contents, value)
	return s
}

// Intersect returns a new Set that contains only the elements common to both this and the other Set.
func (s Set[T]) Intersect(other *Set[T]) *Set[T] {
	common := New[T]()

	s.ForEach(func(value T) {
		if other.Has(value) {
			common.Add(value)
		}
	})

	return common
}

// Union returns a new Set contain all values from both this and the other Set.
func (s Set[T]) Union(other *Set[T]) *Set[T] {
	union := New[T]()
	adder := func(value T) {
		union.Add(value)
	}

	s.ForEach(adder)
	other.ForEach(adder)

	return union
}

// Subtract returns a new Set that has only the values from this Set that are not in the other Set.
func (s Set[T]) Subtract(other *Set[T]) *Set[T] {
	sub := New[T]()

	s.ForEach(func(value T) {
		if !other.Has(value) {
			sub.Add(value)
		}
	})

	return sub
}

// Iterates over all elements as long as the result of the forEach function is true.
// Returns true when it was stopped early, false otherwise.
func (s Set[T]) ForEachStopping(forEach ForEachStoppingFunction[T]) bool {
	for value, _ := range s.contents {
		if !forEach(value) {
			return true
		}
	}
	return false
}

// Iterates over all elements and presents each to forEach.
func (s Set[T]) ForEach(forEach ForEachFunction[T]) {
	for value, _ := range s.contents {
		forEach(value)
	}
}
