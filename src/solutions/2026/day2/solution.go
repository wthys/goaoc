package day2

import (
	"cmp"
	"slices"
	"strings"

	"github.com/wthys/goaoc/collections/defaultmap"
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
	return "2"
}

func createMatrix() defaultmap.DefaultMap[rune, map[rune]int] {
	matrix := defaultmap.ForKey(rune('a'), func() map[rune]int {
		return map[rune]int{}
	})
	for ia, a := range "roygbv" {
		for ib, b := range "roygbv" {
			diff := (ib - ia + 6) % 6
			if diff == 0 {
				diff = 6
			}
			to := matrix.Get(a)
			to[b] = diff
			matrix.Set(a, to)
		}
	}
	return matrix
}

func pathLength(program string) int {
	matrix := createMatrix()
	length := 0
	whole := []rune("r" + program)
	util.PairWiseDo(whole, func(a, b rune) {
		dist, _ := matrix.Get(a)[b]
		length += dist
	})
	return length
}

func (s solution) Part1(input []string, opts solver.Options) (string, error) {
	length := 0
	for _, program := range input {
		if len(program) == 0 {
			continue
		}

		length = pathLength(program)
		opts.Debugf("%v => %v\n", program, length)
	}

	return solver.Solved(length)
}

// WayPointIndex
type WPI struct {
	wp  rune
	idx int
}

func (s solution) Part2(input []string, opts solver.Options) (string, error) {
	length := 0
	for _, program := range input {
		if len(program) == 0 {
			continue
		}

		length = 0
		counts := defaultmap.ForKey(rune('r'), func() int { return 0 })
		for _, wp := range program {
			counts.Set(wp, counts.Get(wp)+1)
		}

		shortened := []WPI{}

		counts.ForEach(func(wp rune, count int) {
			length += (count - 1) * 6
			shortened = append(shortened, WPI{wp, strings.Index("rvbgyo", string(wp))})
		})

		slices.SortFunc(shortened, func(a, b WPI) int {
			return cmp.Compare(a.idx, b.idx)
		})

		prog := ""
		for _, wpi := range shortened {
			prog += string(wpi.wp)
		}

		length += pathLength(prog)

		opts.Debugf("%v -> %v\n", program, length)

	}
	return solver.Solved(length)
}
