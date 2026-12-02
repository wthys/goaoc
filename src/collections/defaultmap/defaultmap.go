// Package defaultmap provides a map that returns a default value for missing keys. Getting a value for a missing key sets it based on the provided DefaultFunc
package defaultmap

type (
	// DefaultMap is a map that always has a value for any key, determined by the provided DefaultFunc (with no knowledge of the key)
	DefaultMap[K comparable, V any] struct {
		data        map[K]V
		defaultFunc DefaultFunc[V]
	}

	// DefaultFunc generates a default value of a specific type.
	DefaultFunc[V any] func() V
)

// ForKey creates a DefaultMap for the given key type using the provided defaultFunc
func ForKey[K comparable, V any](_ K, defaultFunc DefaultFunc[V]) DefaultMap[K, V] {
	return DefaultMap[K, V]{
		map[K]V{},
		defaultFunc,
	}
}

// Len returns the amount of stored values. This includes any requested missing keys.
func (dm DefaultMap[K, V]) Len() int {
	return len(dm.data)
}

// Set sets the value for a key to value. It returns the old value and if there was an old value.
func (dm DefaultMap[K, V]) Set(key K, value V) (V, bool) {
	old, ok := dm.data[key]
	dm.data[key] = value
	return old, ok
}

// Get returns the current value for key. If none was set, a default value is generated from the provided DefaultFunc and set as the current value.
func (dm DefaultMap[K, V]) Get(key K) V {
	value, ok := dm.data[key]
	if ok {
		return value
	}
	value = dm.defaultFunc()
	dm.data[key] = value
	return value
}

// ForEach iterates over all requested and set keys. The forEach function receives key and value.
func (dm DefaultMap[K, V]) ForEach(forEach func(K, V)) {
	for key, value := range dm.data {
		forEach(key, value)
	}
}

// Entries returns a raw `map[K]V` from the requested and set keys.
func (dm DefaultMap[K, V]) Entries() map[K]V {
	return dm.data
}
