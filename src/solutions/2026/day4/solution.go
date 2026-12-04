package day4

import (
	"github.com/wthys/goaoc/solver"
)

type solution struct{}

func init() {
	solver.Register(solution{})
}

func (s solution) Year() string {
	return "2026"
}

func (s solution) Day() string {
	return "4"
}

func (s solution) Part1(input []string, opts solver.Options) (string, error) {
	instrCount := 0
	for _, pattern := range input {
		if len(pattern) == 0 {
			continue
		}
		size := minInstr(pattern)
		opts.Debugf("[%v] => %v\n", pattern, size)
		instrCount += size
	}
	return solver.Solved(instrCount)
}

func (s solution) Part2(input []string, opts solver.Options) (string, error) {
	pattern := ""
	for _, code := range input {
		pattern += code
	}

	size := minInstr(pattern)

	opts.Debugf("[%v] => %v\n", pattern, size)

	return solver.Solved(size)
}

type barcode struct {
	color rune
	idx   int
}

// minInstr calculates the minimum instruction set size to generate the pattern. Returns the minimum size or -1 when nothing could be found.
func minInstr(pattern string) int {
	codes := []barcode{}

	length := len(pattern)

	for idx, color := range pattern {
		if color != '?' {
			codes = append(codes, barcode{color, idx})
		}
	}

	for size := 1; size <= length; size++ {
		mods := map[int]rune{}
		bail := false
		for _, code := range codes {
			color, ok := mods[code.idx%size]
			if !ok {
				mods[code.idx%size] = code.color
			} else if color != code.color {
				bail = true
				break
			}
		}

		if !bail {
			return size
		}
	}

	return -1
}
