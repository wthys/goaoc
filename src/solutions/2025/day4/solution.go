package day4

import (
	S "github.com/wthys/goaoc/collections/set"
	G "github.com/wthys/goaoc/grid"
	L "github.com/wthys/goaoc/location"
	"github.com/wthys/goaoc/solver"
)

type solution struct{}

func init() {
	solver.Register(solution{})
}

func (s solution) Year() string {
	return "2025"
}

func (s solution) Day() string {
	return "4"
}

func (s solution) Part1(input []string, opts solver.Options) (string, error) {
	rolls := readInput(input)

	reachable := S.NewFor(L.New(0, 0))
	rolls.ForEach(func(pos L.Location) {
		if S.New(pos.Neejbers()...).Intersect(rolls).Len() < 4 {
			reachable.Add(pos)
		}
	})

	return solver.Solved(reachable.Len())
}

func (s solution) Part2(input []string, opts solver.Options) (string, error) {
	rolls := readInput(input)

	counts := map[L.Location]int{}
	rolls.ForEach(func(pos L.Location) {
		n := 0
		for _, nb := range pos.Neejbers() {
			if rolls.Has(nb) {
				n++
			}
		}
		counts[pos] = n
	})

	queue := []L.Location{}
	queued := map[L.Location]bool{}
	for pos, n := range counts {
		if n < 4 {
			queue = append(queue, pos)
			queued[pos] = true
		}
	}

	removed := 0
	for len(queue) > 0 {
		pos := queue[len(queue)-1]
		queue = queue[:len(queue)-1]
		removed++

		for _, nb := range pos.Neejbers() {
			if _, ok := counts[nb]; !ok || queued[nb] {
				continue
			}
			counts[nb]--
			if counts[nb] < 4 {
				queue = append(queue, nb)
				queued[nb] = true
			}
		}
	}

	return solver.Solved(removed)
}

func readInput(input []string) *S.Set[L.Location] {
	rolls := S.NewFor(L.New(0, 0))
	for y, line := range input {
		for x, c := range line {
			if string(c) == "@" {
				rolls.Add(L.New(x, y))
			}
		}
	}

	return rolls
}

func visualiseRolls(rolls *S.Set[L.Location], poi *S.Set[L.Location]) {
	grid := G.WithDefault(".")

	if rolls != nil {
		rolls.ForEach(func(loc L.Location) {
			grid.Set(loc, "@")
		})
	}

	if poi != nil {
		poi.ForEach(func(loc L.Location) {
			grid.Set(loc, "x")
		})
	}

	grid.Print()
}
