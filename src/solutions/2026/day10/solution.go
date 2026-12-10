package day102

import (
	"github.com/wthys/goaoc/collections/set"
	L "github.com/wthys/goaoc/location"
	"github.com/wthys/goaoc/pathfinding"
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
	return "10"
}

func (s solution) Part1(input []string, opts solver.Options) (string, error) {
	regions := readInput(input)

	total := 1
	for _, region := range regions {
		regioninstr := 0
		path := set.NewFromSlice(region.path)
		for _, robot := range region.robots {
			dijkstra := pathfinding.ConstructDijkstra(robot, func(pos L.Location) []L.Location {
				return path.Intersect(set.NewFromSlice(pos.OrthoNeejbers())).Values()
			})

			dist := 1_000_000_000_000_000
			for _, shelter := range region.shelters {
				length := dijkstra.ShortestPathLengthTo(shelter)
				dist = util.Min(dist, length)
			}
			regioninstr += dist
		}
		total *= regioninstr
	}
	return solver.Solved(total)
}

func (s solution) Part2(input []string, opts solver.Options) (string, error) {
	return solver.NotImplemented()
}

type (
	Region struct {
		crystals L.Locations
		path     L.Locations
		robots   L.Locations
		shelters L.Locations
	}
)

func readInput(input []string) []Region {
	regions := []Region{}
	region := Region{}
	building := false
	y := 0
	for _, line := range input {
		if len(line) == 0 {
			if building {
				regions = append(regions, region)
				region = Region{}
				building = false
				y = 0
			}
			continue
		}

		building = true
		for x, s := range line {
			pos := L.New(x, y)
			switch s {
			case '.':
				region.path = append(region.path, pos)
			case '#':
				region.crystals = append(region.crystals, pos)
			case '@':
				region.robots = append(region.robots, pos)
				region.path = append(region.path, pos)
			case 'S':
				region.shelters = append(region.shelters, pos)
				region.path = append(region.path, pos)
			}
		}
		y += 1
	}

	return regions
}
