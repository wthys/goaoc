package day9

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
	return "2026"
}

func (s solution) Day() string {
	return "9"
}

func (s solution) Part1(input []string, opts solver.Options) (string, error) {
	traces, obstacles, bounds := readInput(input)

	opts.IfDebugDo(printBoard(traces, obstacles, bounds))

	known := S.New[L.Location]()
	candidates := S.New[L.Location]()
	for pos, con := range traces {
		known.Add(pos)
		candidates.AddAll(neejbers(pos, con))
	}

	obs := S.New[L.Location]()
	for _, o := range obstacles {
		obs.Add(o)
		for _, nbr := range o.OrthoNeejbers() {
			if !bounds.Has(nbr) {
				continue
			}
		}
	}

	candidates = candidates.Subtract(known).Subtract(obs)

	for added := true; added; {
		added = false

		bounds.ForEach(func(pos L.Location) {
			if obs.Has(pos) || known.Has(pos) {
				return
			}

			tdirs := 0
			adirs := 0
			tcnt := 0
			acnt := 0
			for _, dir := range DIRS {
				nbr := pos.Add(DIRMAP[dir])
				if !bounds.Has(nbr) || obs.Has(nbr) {
					continue
				}

				con, ok := traces[nbr]
				if ok {
					if con&(not(dir)) > 0 {
						tdirs += dir
						tcnt += 1
					}
				} else if !obs.Has(nbr) {
					adirs += dir
					acnt += 1
				}
			}

			if tcnt == 2 {
				traces[pos] = tdirs
				known.Add(pos)
				added = true
			} else if tcnt == 1 && acnt == 1 {
				traces[pos] = tdirs + adirs
				known.Add(pos)
				added = true
			} else if tcnt == 0 && acnt == 2 {
				traces[pos] = adirs
				known.Add(pos)
				added = true
			} else {
				opts.Debugf(" - %v indeterminate (%v %v) (%v %v)\n", pos, tcnt, RMAP[tdirs], acnt, RMAP[adirs])
			}
		})

		if added {
			opts.IfDebugDo(printBoard(traces, obstacles, bounds))
		}
	}

	total := 0
	for pos, con := range traces {
		total += cost(pos, con)
	}

	return solver.Solved(total)
}

func (s solution) Part2(input []string, opts solver.Options) (string, error) {
	return solver.NotImplemented()
}

func printBoard(traces Traces, obs L.Locations, bounds G.Bounds) func(solver.Options) {
	return func(_ solver.Options) {
		grid := G.WithDefault(".")
		for _, pos := range obs {
			grid.Set(pos, "#")
		}
		for pos, con := range traces {
			grid.Set(pos, RMAP[con])
		}

		fmt.Println("==== BEGIN BOARD ====")
		grid.PrintBoundsFuncWithLoc(bounds, func(pos L.Location, con string, _ error) string {
			return con
		})
		fmt.Println("==== END BOARD ====")
	}
}

const (
	UP    = 1
	DOWN  = 2
	LEFT  = 4
	RIGHT = 8
)

func not(dir int) int {
	switch dir {
	case DOWN:
		return UP
	case UP:
		return DOWN
	case LEFT:
		return RIGHT
	case RIGHT:
		return LEFT
	default:
		panic(fmt.Errorf("unknown direction %v", dir))
	}
}

var BASE_PRICES = map[int]int{
	UP + DOWN:    2,
	LEFT + RIGHT: 3,
	DOWN + RIGHT: 5,
	LEFT + DOWN:  7,
	UP + RIGHT:   11,
	UP + LEFT:    13,
}

var RMAP = map[int]string{
	UP:                       "╵",
	DOWN:                     "╷",
	LEFT:                     "╴",
	RIGHT:                    "╶",
	UP + DOWN:                "│",
	LEFT + RIGHT:             "─",
	DOWN + LEFT:              "╮",
	DOWN + RIGHT:             "╭",
	UP + LEFT:                "╯",
	UP + RIGHT:               "╰",
	UP + DOWN + RIGHT:        "├",
	UP + DOWN + LEFT:         "┤",
	LEFT + RIGHT + UP:        "┴",
	LEFT + RIGHT + DOWN:      "┬",
	LEFT + RIGHT + UP + DOWN: "┼",
}

func cost(pos L.Location, con int) int {
	base, ok := BASE_PRICES[con]
	if !ok {
		panic(fmt.Errorf("unknown direction %v", con))
	}
	return base * (1 + pos.Y + 1000*pos.X)
}

var DIRS = []int{UP, DOWN, LEFT, RIGHT}
var DIRMAP = map[int]L.Location{
	UP:    L.New(0, -1),
	DOWN:  L.New(0, 1),
	LEFT:  L.New(-1, 0),
	RIGHT: L.New(1, 0),
}

type Traces map[L.Location]int

func neejbers(pos L.Location, con int) L.Locations {
	if con == 0 {
		return L.Locations{}
	}

	locs := L.Locations{}
	for _, dir := range DIRS {
		if dir&con > 0 {
			locs = append(locs, pos.Add(DIRMAP[dir]))
		}
	}
	return locs
}

func readInput(input []string) (Traces, L.Locations, G.Bounds) {
	bounds := G.BoundsEmpty()
	traces := Traces{}
	obstacles := L.Locations{}

	for y, line := range input {
		if len(line) == 0 {
			continue
		}

		for x, c := range line {
			pos := L.New(x, y)
			bounds = bounds.Accomodate(pos)

			switch c {
			case '#':
				obstacles = append(obstacles, pos)
			case '|':
				traces[pos] = UP + DOWN
			case '-':
				traces[pos] = LEFT + RIGHT
			case 'F':
				traces[pos] = DOWN + RIGHT
			case '7':
				traces[pos] = LEFT + DOWN
			case 'L':
				traces[pos] = UP + RIGHT
			case 'J':
				traces[pos] = UP + LEFT
			}
		}
	}

	return traces, obstacles, bounds
}
