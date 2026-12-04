package day3

import (
	"github.com/wthys/goaoc/solver"
	"github.com/wthys/goaoc/util"

	"github.com/wthys/goaoc/collections/set"
	G "github.com/wthys/goaoc/grid"
	L "github.com/wthys/goaoc/location"
)

type solution struct{}

func init() {
	solver.Register(solution{})
}

func (s solution) Year() string {
	return "2026"
}

func (s solution) Day() string {
	return "3"
}

func otherCorners(loc L.Location, size int) []L.Location {
	return []L.Location{
		loc.Add(L.New(0, size)),
		loc.Add(L.New(size, 0)),
		loc.Add(L.New(size, size)),
	}
}

func (s solution) Part1(input []string, opts solver.Options) (string, error) {
	trees := readInput(input)
	bounds := G.BoundsFromSlice(trees.Values())

	maxsize := util.Min(bounds.Height(), bounds.Width())

	squares := 0
	opts.Debugf("checking trees within %v\n", bounds)
	for size := 1; size <= maxsize; size++ {
		trees.ForEach(func(topleft L.Location) {
			others := otherCorners(topleft, size)
			opts.Debugf(" checking size %v: %v and %v", size, topleft, others)
			for _, other := range others {
				if !trees.Has(other) {
					opts.Debugf(": NOT FOUND\n")
					return
				}
			}
			opts.Debugf(": DETECTED\n")
			squares += 1
		})
	}

	return solver.Solved(squares)
}

func (s solution) Part2(input []string, opts solver.Options) (string, error) {
	trees := readInput(input)

	squares := []*set.Set[L.Location]{}
	util.CombinationNoRepeatDo(trees.Values(), 2, func(locs []L.Location) {
		a := locs[0]
		b := locs[1]
		diff := b.Subtract(a).Rotate90(1)

		opts.IfDebugDo(func(_ solver.Options) {
			opts.Debugf(" checking %v->%v, adding %v", a, b, diff)
		})

		c := b.Add(diff)
		d := a.Add(diff)
		if !trees.Has(c) || !trees.Has(d) {
			opts.Debugf(": NOT FOUND\n")
			return
		}

		s := set.NewFromSlice(L.Locations{a, b, c, d})
		for _, found := range squares {
			if s.Equals(found) {
				return
			}
		}

		opts.Debugf(": DETECTED %v\n", s)
		squares = append(squares, s)
	})

	return solver.Solved(len(squares))
}

func readInput(input []string) *set.Set[L.Location] {
	trees := set.NewFor(L.New(0, 0))
	for y, line := range input {
		for x, sq := range line {
			if sq == rune('#') {
				trees.Add(L.New(x, y))
			}
		}
	}
	return trees
}
