package day25

import (
	"github.com/wthys/goaoc/solver"
	"github.com/wthys/goaoc/util"
)

type solution struct{}

func init() {
	solver.Register(solution{})
}

func (s solution) Year() string {
	return "2024"
}

func (s solution) Day() string {
	return "25"
}

func (s solution) Part1(input []string, opts solver.Options) (string, error) {
	keys, locks := readInput(input)

	opts.Debugf("keys = %v\nlocks = %v\n", keys, locks)

	combinations := 0
	for _, key := range keys {
		for _, lock := range locks {
			if key.Add(lock).Fits() {
				opts.Debugf("_ %v fits %v\n", key, lock)
				combinations += 1
			}
		}
	}

	return solver.Solved(combinations)
}

func (s solution) Part2(input []string, opts solver.Options) (string, error) {
	return solver.NotImplemented()
}

type Pattern [5]int

var SPINE = Pattern{-1, -1, -1, -1, -1}

func (p Pattern) Add(o Pattern) Pattern {
	out := Pattern{}
	for idx, v := range p {
		out[idx] = v + o[idx]
	}
	return out
}

func (p Pattern) Fits() bool {
	for _, v := range p {
		if v > 5 {
			return false
		}
	}
	return true
}

type MODE int

const (
	BUILDING MODE = iota
	KEY
	LOCK
)

func readInput(input []string) (keys []Pattern, locks []Pattern) {
	keys = []Pattern{}
	locks = []Pattern{}

	pattern := Pattern{}
	mode := BUILDING
	for _, line := range input {
		if len(line) == 0 {
			if mode == KEY {
				keys = append(keys, pattern.Add(SPINE))
			} else {
				locks = append(locks, pattern.Add(SPINE))
			}
			mode = BUILDING
			pattern = Pattern{}
			continue
		}

		if mode == BUILDING {
			mode = util.IIf(line == "#####", LOCK, KEY)
		}

		for idx, v := range line {
			if v == '#' {
				pattern[idx] += 1
			}
		}
	}
	if mode != BUILDING {
		if mode == KEY {
			keys = append(keys, pattern.Add(SPINE))
		} else {
			locks = append(locks, pattern.Add(SPINE))
		}
	}
	return
}
