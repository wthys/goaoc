package day102

import (
	"fmt"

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
			if robot == SENTINEL {
				break
			}
			dijkstra := pathfinding.ConstructDijkstra(robot, robot_neejber_func(region.path))

			dist := INF
			for _, shelter := range region.shelters {
				if shelter == SENTINEL {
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

		paired := POI{}
		for idx, robot := range region.robots {
			if robot == SENTINEL {
				paired[idx] = robot
				break
			}
			paired[idx] = pairs[robot]
		}

		grid := buildGrid(region.path)
		start := grid.ToState(region.robots)
		dest := grid.ToState(paired)
		length := bfs(start, dest, grid.step)

		opts.Debugf("%v  =>  %v  = %v\n", region.robots, paired, length)
		total *= length
	}
	return solver.Solved(total)
}

type (
	Direction byte
)

const (
	UP Direction = iota
	DOWN
	LEFT
	RIGHT
)

var DIRS = []Direction{UP, DOWN, LEFT, RIGHT}
var DMAP = map[Direction]L.Location{
	UP:    L.New(0, -1),
	DOWN:  L.New(0, 1),
	LEFT:  L.New(-1, 0),
	RIGHT: L.New(1, 0),
}

type State [MaxRobots]uint16

func collective_move(s State, dir Direction, step [][4]uint16) State {
	for i, c := range s {
		s[i] = step[c][dir]
	}
	return s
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

const MaxRobots = 12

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
	region := Region{set.New[L.Location](), POI{}, POI{}}
	building := false
	robots := 0
	shelters := 0
	y := 0
	for _, line := range input {
		if len(line) == 0 {
			if building {
				region.robots[robots] = SENTINEL
				region.shelters[shelters] = SENTINEL
				regions = append(regions, region)
				region = Region{set.New[L.Location](), POI{}, POI{}}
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

type Grid struct {
	index map[L.Location]uint16 // cell -> small int (only used at setup)
	step  [][4]uint16           // step[cell][dir] -> next cell
	dummy uint16                // parking cell for unused robot slots
}

func buildGrid(path *set.Set[L.Location]) Grid {
	g := Grid{index: map[L.Location]uint16{}}
	cells := path.Values()
	for i, p := range cells {
		g.index[p] = uint16(i)
	}
	g.dummy = uint16(len(cells))
	g.step = make([][4]uint16, len(cells)+1)
	for i, p := range cells {
		for _, dir := range DIRS {
			if j, ok := g.index[p.Add(DMAP[dir])]; ok {
				g.step[i][dir] = j
			} else {
				g.step[i][dir] = uint16(i) // blocked: stay put
			}
		}
	}
	g.step[g.dummy] = [4]uint16{g.dummy, g.dummy, g.dummy, g.dummy}
	return g
}

var SENTINEL = L.New(-1, -1)

func (g Grid) ToState(locs POI) State {
	var s State
	unused := false
	for i := 0; i < MaxRobots; i++ {
		loc := locs[i]
		if unused || loc == SENTINEL {
			unused = true
			s[i] = g.dummy
			continue
		}
		c, ok := g.index[loc]
		if !ok {
			panic(fmt.Sprintf("location %v is not a path cell", loc))
		}
		s[i] = c
	}
	return s
}

func bfs(start, dest State, step [][4]uint16) int {
	seen := map[State]struct{}{start: {}}
	frontier := []State{start}
	for depth := 0; len(frontier) > 0; depth++ {
		var next []State
		for _, s := range frontier {
			if s == dest {
				return depth
			}
			for _, dir := range DIRS {
				n := collective_move(s, dir, step)
				if _, ok := seen[n]; ok {
					continue // also covers n == s
				}
				seen[n] = struct{}{}
				next = append(next, n)
			}
		}
		frontier = next
	}
	return -1
}
