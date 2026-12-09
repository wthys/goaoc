package day8

import (
	"fmt"
	"math"
	"slices"
	"strings"

	"github.com/wthys/goaoc/solver"
	"github.com/wthys/goaoc/util"
)

type solution struct{}

func init() {
	solver.Register(solution{})
}

func (s solution) Year() string {
	return "2026"
}

func (s solution) Day() string {
	return "8"
}

func (s solution) Part1(input []string, opts solver.Options) (string, error) {
	gen := readInput(input)

	pswd := gen.seed
	n := 1
	for len(pswd) < gen.length+gen.start {
		pswd = step(pswd, n)
		n += 1
	}

	result := pswd[gen.start-1 : gen.start+gen.length-1]
	quick := password(gen)

	if quick != result {
		return solver.Error(fmt.Errorf("naive (%q) and quick (%q) don't agree...", result, quick))
	}

	return solver.Solved(result)
}

func (s solution) Part2(input []string, opts solver.Options) (string, error) {
	gen := readInput(input)

	gen.start += 100000000000000

	return solver.Solved(password(gen))
}

type (
	Generator struct {
		seed   string
		start  int
		length int
	}
)

func readInput(input []string) Generator {
	seed := strings.TrimSpace(strings.Split(input[0], ":")[1])
	start := util.ExtractInts(input[1])[0]
	length := util.ExtractInts(input[2])[0]

	return Generator{seed, start, length}
}

func step(seed string, n int) string {
	ns := []rune(seed[n-1 : 2*n-1])
	slices.Reverse(ns)
	return seed + string(ns)
}

// calculates the nth char in the generated string, courtesy of Claude
func nthChar(seed string, N int) byte {
	s := len(seed)
	for N > s {
		m := N - s // how far past the seed

		// smallest n with n(n+1)/2 >= m
		n := int((math.Sqrt(float64(8*m+1)) - 1) / 2)
		for n*(n+1)/2 < m { // correct float rounding errors
			n++
		}
		for n > 1 && (n-1)*n/2 >= m {
			n--
		}

		j := N - (s + n*(n-1)/2) // offset within block n (1..n)
		N = 2*n - j              // source position
	}
	return seed[N-1]
}

func password(gen Generator) string {
	var pswd strings.Builder
	start := gen.start
	for n := start; n < start+gen.length; n++ {
		pswd.WriteByte(nthChar(gen.seed, n))
	}
	return pswd.String()
}
