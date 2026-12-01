package day1

import (
	"slices"
	"cmp"

	"github.com/wthys/goaoc/solver"
	"github.com/wthys/goaoc/util"
	"github.com/wthys/goaoc/collections/defaultmap"
)

type solution struct{}

func init() {
	solver.Register(solution{})
}

func (s solution) Year() string {
	return "2026"
}

func (s solution) Day() string {
	return "1"
}

type (
	Freq struct {
		id int
		n int
	}
)

func (s solution) Part1(input []string, opts solver.Options) (string, error) {
	nums := readInput(input)

	counts := defaultmap.ForKey(10, func() int { return 0 })

	for _, id := range nums {
		orig := counts.Get(id)
		counts.Set(id, orig + 1)
	}

	freqs := []Freq{}

	counts.ForEach(func(id int, n int) {
		freqs = append(freqs, Freq{id, n})
	})

	opts.Debugf("before %v\n", freqs)

	slices.SortFunc(freqs, func(a, b Freq) int {
		return cmp.Compare(b.n, a.n)
	})

	opts.Debugf("after %v\n", freqs)

	a := freqs[0].id
	b := freqs[1].id
	c := freqs[2].id

	opts.Debugf("%v x %v x %v = %v\n", a, b, c, a*b*c)

	return solver.Solved(a*b*c)
}

func (s solution) Part2(input []string, opts solver.Options) (string, error) {
	nums := readInput(input)

	counts := defaultmap.ForKey(10, func() int { return 0 })

	for _, id := range nums {
		orig := counts.Get(id)
		counts.Set(id, orig + 1)
	}

	freqs := []Freq{}

	counts.ForEach(func(id int, n int) {
		freqs = append(freqs, Freq{id, n})
	})

	opts.Debugf("before %v\n", freqs)

	slices.SortFunc(freqs, func(a, b Freq) int {
		return cmp.Compare(a.n, b.n)
	})

	opts.Debugf("after %v\n", freqs)

	a := freqs[0].id
	b := freqs[1].id
	c := freqs[2].id

	opts.Debugf("%v x %v x %v = %v\n", a, b, c, a*b*c)

	return solver.Solved(a*b*c)
}

func readInput(input []string) []int {
	ids := []int{}
	for _, val := range input {
		id := util.ExtractInts(val)
		if len(id) != 1 {
			continue
		}
		ids = append(ids, id[0])
	}

	return ids
}