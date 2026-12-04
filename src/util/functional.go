package util

type (
	ForEachFunction[T any]         func(T)
	ForEachErrorFunction[T any]    func(T) error
	ForEachStoppingFunction[T any] func(T) bool
)

func PermutationDo[T any](k int, values []T, doer func(permutation []T)) {
	c := []int{}
	for i := 0; i < k; i++ {
		c = append(c, 0)
	}

	array := values

	doer(array)

	i := 1
	for i < k {
		if c[i] >= i {
			c[i] = 0
			i += 1
			continue
		}

		if i%2 == 0 {
			array[0], array[i] = array[i], array[0]
		} else {
			array[c[i]], array[i] = array[i], array[c[i]]
		}
		doer(append([]T(nil), array...))

		c[i] += 1
		i = 1
	}
}

func CombinationDo[T any](values []T, k int, doer func([]T)) {
	if k == 0 {
		doer([]T{})
		return
	}

	for _, v := range values {
		CombinationDo(values, k-1, func(km1 []T) {
			doer(append([]T{v}, km1...))
		})
	}
}

func CombinationNoRepeatDo[T any](values []T, k int, doer func([]T)) {
	if k == 0 {
		doer([]T{})
		return
	}
	n := len(values)
	if k < 0 || n < k {
		return
	}

	// idx holds the current combination as ascending indices into values
	idx := make([]int, k)
	for i := range idx {
		idx[i] = i
	}

	for {
		combo := make([]T, k) // fresh slice, so callers may retain it
		for i, j := range idx {
			combo[i] = values[j]
		}
		doer(combo)

		// find the rightmost index that can still be advanced
		i := k - 1
		for i >= 0 && idx[i] == n-k+i {
			i--
		}
		if i < 0 {
			return
		}
		idx[i]++
		for j := i + 1; j < k; j++ {
			idx[j] = idx[j-1] + 1
		}
	}
}

func PairWiseDo[T any](values []T, doer func(a, b T)) {
	if len(values) < 2 {
		return
	}

	prev := values[0]
	for _, val := range values[1:] {
		doer(prev, val)
		prev = val
	}
}

func ForEach[T any](values []T, forEach ForEachFunction[T]) {
	for _, value := range values {
		forEach(value)
	}
}

func ForEachError[T any](values []T, forEach ForEachErrorFunction[T]) error {
	for _, value := range values {
		err := forEach(value)
		if err != nil {
			return err
		}
	}
	return nil
}

func ForEachStopping[T any](values []T, forEach ForEachStoppingFunction[T]) bool {
	for _, value := range values {
		if !forEach(value) {
			return true
		}
	}
	return false
}
