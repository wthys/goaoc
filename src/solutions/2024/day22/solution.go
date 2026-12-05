package day22

import (
	"fmt"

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
	return "22"
}

func (s solution) Part1(input []string, opts solver.Options) (string, error) {
	initials, err := parseInput(input)
	if err != nil {
		return solver.Error(err)
	}

	total := 0
	for _, initial := range initials {
		nth := NthSecret(initial, 2000)
		opts.Debugf("__ %v --(x2000)--> %v\n", initial, nth)
		total += nth
	}

	return solver.Solved(total)
}

func next(s int) int {
	s = ((s << 6) ^ s) & 0xFFFFFF
	s = ((s >> 5) ^ s) & 0xFFFFFF
	s = ((s << 11) ^ s) & 0xFFFFFF
	return s
}

const size = 19 * 19 * 19 * 19

func (s solution) Part2(input []string, opts solver.Options) (string, error) {
	initials, err := parseInput(input)
	if err != nil {
		return solver.Error(err)
	}

	totals := make([]int32, size)
	seenBy := make([]int32, size) // stores buyerIdx+1

	for i, secret := range initials {
		key := 0
		prev := secret % 10
		for n := 0; n < 2000; n++ {
			secret = next(secret)
			price := secret % 10
			key = (key*19 + (price - prev + 9)) % size
			prev = price
			if n >= 3 && seenBy[key] != int32(i+1) {
				seenBy[key] = int32(i + 1)
				totals[key] += int32(price)
			}
		}
	}

	most := int32(0)
	for _, t := range totals {
		if t > most {
			most = t
		}
	}
	return solver.Solved(int(most))
}

func parseInput(input []string) ([]int, error) {
	seeds := []int{}
	for _, line := range input {
		seeds = append(seeds, util.ExtractInts(line)...)
	}

	if len(seeds) == 0 {
		return nil, fmt.Errorf("no initial numbers found")
	}

	return seeds, nil
}

const (
	MODULO = 16777216
)

func NextSecret(current int) int {
	stage1 := ((current * 64) ^ current) % MODULO
	stage2 := ((stage1 / 32) ^ stage1) % MODULO
	stage3 := ((stage2 * 2048) ^ stage2) % MODULO
	return stage3
}

func NthSecret(secret int, n int) int {
	if n <= 0 {
		return secret
	}

	return NthSecret(NextSecret(secret), n-1)
}
