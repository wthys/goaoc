package day102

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
	return "10"
}

func (s solution) Part1(input []string, opts solver.Options) (string, error) {
	return solver.NotImplemented()
}

func (s solution) Part2(input []string, opts solver.Options) (string, error) {
	return solver.NotImplemented()
}
