package day12

import (
	"fmt"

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
	return "2024"
}

func (s solution) Day() string {
	return "12"
}

func (s solution) Part1(input []string, opts solver.Options) (string, error) {
	garden, err := parseInput(input)
	if err != nil {
		return solver.Error(err)
	}

	regs := regions(garden)

	total := 0
	for _, region := range regs {
		count := map[L.Location]int{}
		edge := edge(region)
		edge.ForEach(func(loc L.Location) {
			for _, neejber := range loc.OrthoNeejbers() {
				count[neejber] += 1
			}
		})

		A := region.Len()
		S := 0
		region.ForEach(func(loc L.Location) {
			n, _ := count[loc]
			S += n
		})
		cost := A * S
		total += cost
	}

	return solver.Solved(total)
}

func (s solution) Part2(input []string, opts solver.Options) (string, error) {
	garden, err := parseInput(input)
	if err != nil {
		return solver.Error(err)
	}

	regs := regions(garden)

	total := 0
	for _, region := range regs {
		A := region.Len()
		S := 0
		for _, dir := range L.New(0, 0).OrthoNeejbers() {
			S += countDirectedSides(region, dir)
		}

		cost := A * S

		opts.IfDebugDo(func(_ solver.Options) {
			b, _ := garden.Bounds()
			E := edge(region)
			E.ForEach(func(loc L.Location) {
				b = b.Accomodate(loc)
			})
			garden.PrintBoundsFuncWithLoc(b, func(loc L.Location, v rune, _ error) string {
				if region.Has(loc) {
					return string(v)
				}

				if E.Has(loc) {
					return "+"
				}

				return "."
			})
			fmt.Printf("== A=%v, S=%v, COST=%v ==\n", A, S, cost)
		})
		total += cost
	}

	return solver.Solved(total)
}

type Regions []*S.Set[L.Location]

func parseInput(input []string) (*G.Grid[rune], error) {
	garden := G.WithDefault('.')

	for y, line := range input {
		for x, plot := range line {
			loc := L.New(x, y)
			garden.Set(loc, plot)
		}
	}

	if garden.Len() == 0 {
		return nil, fmt.Errorf("no garden found")
	}

	return garden, nil
}

func regions(g *G.Grid[rune]) Regions {
	out := Regions{}
	seen := map[L.Location]bool{}
	g.ForEach(func(start L.Location, v rune) {
		if v == '.' || seen[start] {
			return
		}
		seen[start] = true
		cells := []L.Location{start}
		for i := 0; i < len(cells); i++ { // slice doubles as the queue
			for _, n := range cells[i].OrthoNeejbers() {
				if seen[n] {
					continue
				}
				if p, _ := g.Get(n); p != v {
					continue
				}
				seen[n] = true
				cells = append(cells, n)
			}
		}
		region := S.New[L.Location]()
		region.AddAll(cells)
		out = append(out, region)
	})
	return out
}

func edge(region *S.Set[L.Location]) *S.Set[L.Location] {
	regionEdge := S.New[L.Location]()
	region.ForEach(func(loc L.Location) {
		regionEdge.AddAll(loc.OrthoNeejbers())
	})

	return regionEdge.Subtract(region)
}

func countDirectedSides(region *S.Set[L.Location], dir L.Location) int {
	d := dir.Unit()
	sides := G.WithDefault('.')
	region.ForEach(func(loc L.Location) {
		if !region.Has(L.New(loc.X-d.X, loc.Y-d.Y)) {
			sides.Set(loc, '1')
		}
	})
	return len(regions(sides))
}
