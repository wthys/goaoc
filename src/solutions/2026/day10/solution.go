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
		for _, robot := range region.robots {
			if robot == L.New(-1, -1) {
				break
			}
			dijkstra := pathfinding.ConstructDijkstra(robot, robot_neejber_func(region.path))

			dist := INF
			for _, shelter := range region.shelters {
				if shelter == L.New(-1, -1) {
					break
				}
				length := dijkstra.ShortestPathLengthTo(shelter)
				dist = util.Min(dist, length)
			}
			regioninstr += dist
		}
		total *= regioninstr
	}
	return solver.Solved(total)
}

const INF = 1_000_000_000_000

func (s solution) Part2(input []string, opts solver.Options) (string, error) {
	regions := readInput(input)

	total := 1
	for _, region := range regions {
		neejbers := robot_neejber_func(region.path)
		pairs := map[L.Location]L.Location{}

		for _, robot := range region.robots {
			dijkstra := pathfinding.ConstructDijkstra(robot, neejbers)

			for _, shelter := range region.shelters {
				length := dijkstra.ShortestPathLengthTo(shelter)
				if length < INF {
					pairs[robot] = shelter
					break
				}
			}
		}

		bcast_neejbers := func(rs POI) []POI {
			nbhs := []POI{}

			for _, dir := range DIRS {
				nxt := collective_move(rs, dir, region.path)
				if rs == nxt {
					continue
				}
				nbhs = append(nbhs, nxt)
			}

			return nbhs
		}

		dest := POI{}
		for idx, robot := range region.robots {
			if robot == L.New(-1, -1) {
				dest[idx] = robot
				break
			}
			dest[idx] = pairs[robot]
		}

		dijkstra := pathfinding.ConstructDijkstra(region.robots, bcast_neejbers)

		length := dijkstra.ShortestPathLengthTo(dest)
		opts.Debugf("%v  =>  %v  = %v\n", region.robots, dest, length)
		total *= length
	}
	return solver.Solved(total)
}

type (
	Direction byte
)

const (
	UP    Direction = 1
	DOWN  Direction = 2
	LEFT  Direction = 3
	RIGHT Direction = 4
)

var DIRS = []Direction{UP, DOWN, LEFT, RIGHT}
var DMAP = map[Direction]L.Location{
	UP:    L.New(0, -1),
	DOWN:  L.New(0, 1),
	LEFT:  L.New(-1, 0),
	RIGHT: L.New(1, 0),
}

func collective_move(robots POI, dir Direction, path *set.Set[L.Location]) POI {
	nxt := POI{}
	for idx, robot := range robots {
		nxt[idx] = robot_move(robot, dir, path)
	}
	return nxt
}

func robot_move(pos L.Location, dir Direction, path *set.Set[L.Location]) L.Location {
	nxt := pos.Add(DMAP[dir])
	if !robot_neejbers(pos, path).Has(nxt) {
		return pos
	}
	return nxt
}

func robot_neejber_func(path *set.Set[L.Location]) func(L.Location) []L.Location {
	cache := map[L.Location][]L.Location{}
	return func(pos L.Location) []L.Location {
		if nbhs, ok := cache[pos]; ok {
			return nbhs
		}
		nbhs := robot_neejbers(pos, path).Values()
		cache[pos] = nbhs
		return nbhs
	}
}

func robot_neejbers(robot L.Location, path *set.Set[L.Location]) *set.Set[L.Location] {
	return path.Intersect(set.NewFromSlice(robot.OrthoNeejbers()))
}

type (
	Region struct {
		path     *set.Set[L.Location]
		robots   POI
		shelters POI
	}

	POI [16]L.Location
)

func readInput(input []string) []Region {
	regions := []Region{}
	region := Region{set.New[L.Location](), [16]L.Location{}, [16]L.Location{}}
	building := false
	robots := 0
	shelters := 0
	y := 0
	for _, line := range input {
		if len(line) == 0 {
			if building {
				region.robots[robots] = L.New(-1, -1)
				region.shelters[shelters] = L.New(-1, -1)
				regions = append(regions, region)
				region = Region{set.New[L.Location](), [16]L.Location{}, [16]L.Location{}}
				building = false
				robots = 0
				shelters = 0
				y = 0
			}
			continue
		}

		building = true
		for x, s := range line {
			pos := L.New(x, y)
			switch s {
			case '.':
				region.path.Add(pos)
			case '@':
				region.robots[robots] = pos
				robots += 1
				region.path.Add(pos)
			case 'S':
				region.shelters[shelters] = pos
				shelters += 1
				region.path.Add(pos)
			}
		}
		y += 1
	}

	return regions
}
