// Provides general utilities
package util

import (
	"fmt"
	"regexp"
	"strconv"

	"golang.org/x/exp/constraints"
)

type Number interface {
	constraints.Integer | constraints.Float
}

// Sign returns the sign of a Number. Either -1 for negative, 0 for 0 and 1 for positive numbers.
func Sign[T Number](val T) T {
	if val == 0 {
		return 0
	}
	return val / Abs(val)
}

// Abs returns the absolute value of a Number. Always positive (or 0).
func Abs[T Number](val T) T {
	if val < T(0) {
		return -val
	}
	return val
}

// IIf acts like the ternary `?:` operator, the yes value is returned when condition is true, no is returned otherwise
func IIf[T any](condition bool, yes, no T) T {
	if condition {
		return yes
	}
	return no
}

// Humanize makes a large integer more humanly readable by using K/M/G suffixes accordingly
func Humanize(val int) string {
	if val < 1000 {
		return fmt.Sprint(val)
	}

	val = val / 1000
	if val < 1000 {
		return fmt.Sprintf("%vK", val)
	}

	val = val / 1000
	if val < 1000 {
		return fmt.Sprintf("%vM", val)
	}

	return fmt.Sprintf("%vG", val/1000)
}

// Max returns the largest of all provided Number values.
func Max[T Number](values ...T) T {
	if len(values) == 0 {
		panic("need at least one value")
	}
	best := values[0]

	if len(values) == 1 {
		return best
	}

	for _, value := range values[1:] {
		if value > best {
			best = value
		}
	}

	return best
}

// Min returns the smallest of all provided Number values
func Min[T Number](values ...T) T {
	if len(values) == 0 {
		panic("need at least one value")
	}
	best := values[0]

	if len(values) == 1 {
		return best
	}

	for _, value := range values[1:] {
		if value < best {
			best = value
		}
	}

	return best
}

// GCD returns the greatest common divisor (GCD) via Euclidean algorithm
func GCD(a, b int) int {
	for b != 0 {
		t := b
		b = a % b
		a = t
	}
	return a
}

// LCM finds the Least Common Multiple (LCM) via GCD
func LCM(a, b int, integers ...int) int {
	result := a * b / GCD(a, b)

	for i := 0; i < len(integers); i++ {
		result = LCM(result, integers[i])
	}

	return result
}

// ExtractInts returns all integers in the string as a slice. A substring is considered an integer if it matches `[-+]?[0-9]+`.
// Any errors in parsing the ints will cause a panic.
func ExtractInts(line string) []int {
	values, err := StringsToInts(ExtractRegex("[-+]?[0-9]+", line))
	if err != nil {
		panic(err)
	}
	return values
}

// ExtractRegex returns all substrings that match a regexp pattern.
func ExtractRegex(pattern, line string) []string {
	return regexp.MustCompile(pattern).FindAllString(line, -1)
}

// StringsToInts transformts a slice of string into a slice of int, each string corresponding to an int in the output. Any error will result in a nil list and the parse error being returned.
func StringsToInts(values []string) ([]int, error) {
	ints := []int{}
	for _, value := range values {
		v, err := StringToInt(value)
		if err != nil {
			return nil, err
		}
		ints = append(ints, v)
	}
	return ints, nil
}

// StringToInt converts a string to an int. Will return an error if there is an issue.
func StringToInt(value string) (int, error) {
	return strconv.Atoi(value)
}
