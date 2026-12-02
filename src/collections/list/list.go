package list

import (
	"fmt"
	"strings"
)

type (
	List[T comparable] struct {
		length int
		head   *listItem[T]
		tail   *listItem[T]
	}

	listItem[T comparable] struct {
		value T
		prev  *listItem[T]
		next  *listItem[T]
		owner *List[T]
	}

	// IterFunc is a function that takes a value and returns true if the iteration should continue, false if it should stop.
	IterFunc[T comparable] func(T) bool

	// IterIndexFunc is a function that takes an index and value and returns true if the iteration should continue, false if it should stop.
	IterIndexFunc[T comparable] func(int, T) bool
)

// New creates a new List containing the provided values
func New[T comparable](values ...T) *List[T] {
	l := Empty[T]()
	for _, val := range values {
		l.Add(val)
	}
	return l
}

// NewFor creates a new empty List for elements matching the type of the provided value.
func NewFor[T comparable](_ T) *List[T] {
	return Empty[T]()
}

// Empty create a new empty List.
func Empty[T comparable]() *List[T] {
	return &List[T]{0, nil, nil}
}

// All provides an IterFunc that will not stop iteration in ForEach
func All[T comparable](all func(T)) IterFunc[T] {
	return func(v T) bool {
		all(v)
		return true
	}
}

// AllIndex provides an IterIndexFunc that will not stop iteration in ForEachIndex
func AllIndex[T comparable](all func(int, T)) IterIndexFunc[T] {
	return func(idx int, v T) bool {
		all(idx, v)
		return true
	}
}

// First provides an IterFunc that will stop iteration after the first value in ForEach
func First[T comparable](first func(T)) IterFunc[T] {
	return func(v T) bool {
		first(v)
		return false
	}
}

// newItem creates a new listItem owned by the List
func (l *List[T]) newItem(value T) *listItem[T] {
	return &listItem[T]{value, nil, nil, l}
}

// Get fetches the element at the given index and returns v and found. When found is false, v should be ignored because it was not found.
func (l *List[T]) Get(idx int) (v T, found bool) {
	value := *new(T)
	if idx < 0 || idx >= l.length {
		return value, false
	}

	finder := func(i int, v T) bool {
		if i == idx {
			value = v
			return false
		}
		return true
	}

	if idx <= l.length {
		l.ForEachIndex(finder)
	} else {
		l.ForEachIndexReverse(finder)
	}
	return value, true
}

// Add adds a value to the end of the List
func (l *List[T]) Add(value T) {
	l.Append(value)
}

// Append adds a value to the end of the List and returns the List for fluent access.
func (l *List[T]) Append(value T) *List[T] {
	item := l.newItem(value)
	item.prev = l.tail
	if l.length == 0 {
		l.head = item
		l.tail = item
	} else {
		l.tail.next = item
	}
	l.tail = item
	l.length++
	return l
}

// Prepend adds a value to the start of the List and returns the List for fluent access.
func (l *List[T]) Prepend(value T) *List[T] {
	item := l.newItem(value)
	item.next = l.head
	if l.length == 0 {
		l.head = item
		l.tail = item
	} else {
		l.head.prev = item
	}
	l.head = item
	l.length++
	return l
}

// PopFront removes the first value in the List. Returns the value and a boolean. If the boolean is false, the value must be ignored because there was no value.
func (l *List[T]) PopFront() (T, bool) {
	item := remove(l.head)
	if item == nil {
		return *new(T), false
	}
	return item.value, true
}

// PeekFront returns the first value in the List without removing it. Returns the value and if there was a value. If it was not there, value must be ignored.
func (l *List[T]) PeekFront() (T, bool) {
	if l.head == nil {
		return *new(T), false
	}
	return l.head.value, true
}

// PopBack removes the last value in the List and returns it and if there was a value.
func (l *List[T]) PopBack() (T, bool) {
	item := remove(l.tail)
	if item == nil {
		return *new(T), false
	}
	return item.value, true
}

// PeekBack returns the last value in the List without removing it. Returns the value and if there was a value. If it was not there, value must be ignored.
func (l *List[T]) PeekBack() (T, bool) {
	if l.tail == nil {
		return *new(T), false
	}
	return l.tail.value, true
}

// ForEachIndex iterates over all elements in the List and presents the index and value to foreach in order. The bool return of foreach determines if the iteration continues (true) or not (false).
func (l *List[T]) ForEachIndex(foreach IterIndexFunc[T]) {
	item := l.head
	idx := 0
	for item != nil {
		if !foreach(idx, item.value) {
			break
		}
		item = item.next
		idx++
	}
}

// ForEachIndexReverse iterates over all elements in the List and presents the decreasing index and value to foreach in reverse order. The bool return of foreach determines if the iteration continues (true) or not (false).
func (l *List[T]) ForEachIndexReverse(foreach IterIndexFunc[T]) {
	item := l.tail
	idx := 0
	for item != nil {
		if !foreach(idx, item.value) {
			break
		}
		item = item.prev
		idx++
	}
}

// ForEach iterates over all elements in the List and presents each value to foreach in order. The bool return of foreach determines if the iteration continues (true) or not (false).
func (l *List[T]) ForEach(foreach IterFunc[T]) {
	l.ForEachIndex(func(_ int, v T) bool {
		return foreach(v)
	})
}

// ForEachReverse iterates over all elements in the List and presents each value to foreach in reverse order. The bool return of foreach determines if the iteration continues (true) or not (false)
func (l *List[T]) ForEachReverse(foreach IterFunc[T]) {
	l.ForEachIndexReverse(func(_ int, v T) bool {
		return foreach(v)
	})
}

// Has checks if the List contains the given value.
func (l *List[T]) Has(value T) bool {
	found := false
	l.ForEach(func(v T) bool {
		if v == value {
			found = true
		}
		return !found
	})
	return found
}

// Len returns the number of items in the List.
func (l *List[T]) Len() int {
	return l.length
}

// IsEmpty checks if the List has any values.
func (l *List[T]) IsEmpty() bool {
	return l.head == nil
}

// String returns the String representation of the List.
func (l *List[T]) String() string {
	var b strings.Builder
	b.WriteString("[")
	l.ForEach(All(func(v T) {
		b.WriteString(fmt.Sprintf(" %v", v))
	}))
	b.WriteString(" ]")
	return b.String()
}

// Values returns all values in the List as a new slice.
func (l *List[T]) Values() []T {
	values := make([]T, l.length)
	l.ForEachIndex(AllIndex(func(idx int, v T) {
		values[idx] = v
	}))
	return values
}

// Equals checks if the other List contains exactly the same values.
func (l *List[T]) Equals(other *List[T]) bool {
	if other == nil {
		return false
	}

	if l.Len() != other.Len() {
		return false
	}

	left := l.head
	right := other.head
	for left != nil {
		if left.value != right.value {
			return false
		}
		left = left.next
		right = right.next
	}
	return true
}

// remove removes a listItem from the List.
func remove[T comparable](item *listItem[T]) *listItem[T] {
	if item == nil {
		return nil
	}

	owner := item.owner
	if owner == nil {
		item.prev = nil
		item.next = nil
		return item
	}

	prev := item.prev
	next := item.next

	if prev != nil {
		prev.next = next
	} else {
		owner.head = next
	}

	if next != nil {
		next.prev = prev
	} else {
		owner.tail = prev
	}

	item.prev = nil
	item.next = nil
	owner.length--
	return item
}
