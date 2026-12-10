package day102

import (
	"fmt"
	"strings"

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

		// pair each robot with the first shelter it can reach
		pairs := map[L.Location]L.Location{}
		for _, robot := range region.robots {
			if robot == SENTINEL {
				break
			}
			dijkstra := pathfinding.ConstructDijkstra(robot, neejbers)

			found := false
			for _, shelter := range region.shelters {
				if shelter == SENTINEL {
					break
				}
				if dijkstra.ShortestPathLengthTo(shelter) < INF {
					pairs[robot] = shelter
					found = true
					break
				}
			}
			if !found {
				return "", fmt.Errorf("robot %v cannot reach any shelter", robot)
			}
		}

		grid := buildGrid(region.path)
		start := grid.ToState(region.robots)

		paired := POI{}
		for idx, robot := range region.robots {
			if robot == SENTINEL {
				paired[idx] = robot
				break
			}
			paired[idx] = pairs[robot]
		}
		dest := grid.ToState(paired)

		bcast_neejbers := func(rs State) []State {
			nbhs := make([]State, 0, len(DIRS))
			for _, dir := range DIRS {
				nxt := collective_move(rs, dir, grid.step)
				if rs == nxt {
					continue
				}
				nbhs = append(nbhs, nxt)
			}
			return nbhs
		}

		// the heuristic is called once per queued state, so this counts generated states
		generated := 0
		h := grid.heuristic(dest)
		counting := func(node, goal State) int {
			generated++
			return h(node, goal)
		}

		astar := pathfinding.NewSimpleAStar[State](
			start,
			bcast_neejbers,
			pathfinding.WeightConstant[State](1),
			nil, // heuristic: only used by the ExitFunc methods
			counting,
			nil, // id: let the searcher assign ids
		)

		length := astar.ShortestPathLengthTo(dest)
		if length < 0 {
			return "", fmt.Errorf("no path found for region with robots %v", region.robots)
		}
		opts.Debugf("%v  =>  %v  = %v (generated %d)\n", region.robots, paired, length, generated)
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

// distancesTo returns the single-robot distance from every cell to target.
func (g Grid) distancesTo(target uint16) []int {
	dist := make([]int, len(g.step))
	for i := range dist {
		dist[i] = INF
	}
	dist[target] = 0
	queue := []uint16{target}
	for head := 0; head < len(queue); head++ {
		c := queue[head]
		for _, dir := range DIRS {
			n := g.step[c][dir]
			if dist[n] == INF {
				dist[n] = dist[c] + 1
				queue = append(queue, n)
			}
		}
	}
	return dist
}

func (g Grid) heuristic(dest State) pathfinding.GoalHeuristicFunc[State] {
	var tables [MaxRobots][]int // nil for unused slots
	for i, c := range dest {
		if c != g.dummy {
			tables[i] = g.distancesTo(c)
		}
	}
	return func(node, _ State) int {
		h := 0
		for i, c := range node {
			if t := tables[i]; t != nil && t[c] > h {
				h = t[c]
			}
		}
		return h
	}
}

const MaxRobots = 12

var SENTINEL = L.New(-1, -1)

type (
	Region struct {
		path     *set.Set[L.Location]
		robots   POI
		shelters POI
	}

	POI [16]L.Location
)

func (poi POI) String() string {
	var sb strings.Builder
	sb.WriteRune('[')
	for _, p := range poi {
		if p == SENTINEL {
			break
		}
		sb.WriteRune(' ')
		sb.WriteString(p.String())
	}
	sb.WriteString(" ]")
	return sb.String()
}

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
