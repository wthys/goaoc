package day14

import (
	"fmt"

	G "github.com/wthys/goaoc/grid"
	L "github.com/wthys/goaoc/location"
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
	return "14"
}

func (s solution) Part1(input []string, opts solver.Options) (string, error) {
	robots, err := parseInput(input)
	if err != nil {
		return solver.Error(err)
	}

	halfX := MAP_WIDTH / 2
	halfY := MAP_HEIGHT / 2

	quadrants := []G.Bounds{
		G.BoundsFromLocations(L.New(0, 0), L.New(halfX-1, halfY-1)),
		G.BoundsFromLocations(L.New(0, halfY+1), L.New(halfX-1, MAP_HEIGHT)),
		G.BoundsFromLocations(L.New(halfX+1, 0), L.New(MAP_WIDTH, halfY-1)),
		G.BoundsFromLocations(L.New(halfX+1, halfY+1), L.New(MAP_WIDTH, MAP_HEIGHT)),
	}

	counts := map[int]int{}

	moved := robots.MoveN(100)
	for _, robot := range moved {
		for idx, quadrant := range quadrants {
			if quadrant.Has(robot.Pos) {
				counts[idx] += 1
				break
			}
		}
	}

	securityFactor := 1
	for _, cnt := range counts {
		securityFactor *= cnt
	}

	return solver.Solved(securityFactor)
}

func (s solution) Part2(input []string, opts solver.Options) (string, error) {
	robots, err := parseInput(input)
	if err != nil {
		return solver.Error(err)
	}

	var grid [MAP_HEIGHT][MAP_WIDTH]bool

	// Robot positions repeat after MAP_WIDTH*MAP_HEIGHT steps,
	// so there is no point searching beyond that.
	for waitTime := 0; waitTime < MAP_WIDTH*MAP_HEIGHT; waitTime++ {
		opts.Debugf("__ checking %v __\n", waitTime)

		grid = [MAP_HEIGHT][MAP_WIDTH]bool{} // reset
		for _, r := range robots {
			x := mod(r.Pos.X+r.Dir.X*waitTime, MAP_WIDTH)
			y := mod(r.Pos.Y+r.Dir.Y*waitTime, MAP_HEIGHT)
			grid[y][x] = true
		}

		if hasSquare(&grid) {
			opts.IfDebugDo(func(_ solver.Options) {
				visualizeRobots(robots.MoveN(waitTime))
			})
			return solver.Solved(waitTime)
		}
	}

	return solver.Error(fmt.Errorf("no pattern found within %d steps", MAP_WIDTH*MAP_HEIGHT))
}

type (
	Robots []Robot
	Robot  struct {
		Pos L.Location
		Dir L.Location
	}
)

const (
	MAP_WIDTH  = 101
	MAP_HEIGHT = 103
)

func (r Robot) MoveN(n int) Robot {
	newPos := r.Pos.Add(r.Dir.Scale(n))
	newPos.X = mod(newPos.X, MAP_WIDTH)
	newPos.Y = mod(newPos.Y, MAP_HEIGHT)
	return Robot{newPos, r.Dir}
}

func (r Robot) Move() Robot {
	return r.MoveN(1)
}

func (robots Robots) MoveN(n int) Robots {
	rs := make(Robots, 0, len(robots))
	for _, r := range robots {
		rs = append(rs, r.MoveN(n))
	}
	return rs
}

func (robots Robots) Move() Robots {
	return robots.MoveN(1)
}

func (robots Robots) Positions() L.Locations {
	locs := L.Locations{}
	for _, robot := range robots {
		locs = append(locs, robot.Pos)
	}
	return locs
}

func visualizeRobots(robots Robots) {
	robotLocs := map[L.Location]int{}
	for _, r := range robots {
		robotLocs[r.Pos] += 1
	}
	g := G.WithDefault(0)
	for loc, n := range robotLocs {
		g.Set(loc, n)
	}

	b := G.BoundsFromLocations(L.New(0, 0), L.New(MAP_WIDTH, MAP_HEIGHT))
	g.PrintBoundsFuncWithLoc(b, func(_ L.Location, v int, _ error) string {
		if v == 0 {
			return "⬛"
		}
		return "🟩"
	})
}

func parseInput(input []string) (Robots, error) {
	robots := Robots{}

	for lno, line := range input {
		values := util.ExtractInts(line)
		if len(values) == 0 {
			continue
		}
		if len(values) < 4 {
			return nil, fmt.Errorf("#%v : invalid robot %q", lno, line)
		}

		pos := L.New(values[0], values[1])
		dir := L.New(values[2], values[3])
		robots = append(robots, Robot{pos, dir})
	}

	if len(robots) == 0 {
		return nil, fmt.Errorf("no robots found")
	}

	return robots, nil
}

const P = 9 // PATTERN_SIZE

func mod(a, m int) int { return ((a % m) + m) % m }

func hasSquare(g *[MAP_HEIGHT][MAP_WIDTH]bool) bool {
	for y := 0; y+P <= MAP_HEIGHT; y++ {
		for x := 0; x+P <= MAP_WIDTH; x++ {
			// cheap corner check first
			if !(g[y][x] && g[y][x+P-1] && g[y+P-1][x] && g[y+P-1][x+P-1]) {
				continue
			}
			ok := true
			for dy := 0; dy < P && ok; dy++ {
				for dx := 0; dx < P; dx++ {
					if !g[y+dy][x+dx] {
						ok = false
						break
					}
				}
			}
			if ok {
				return true
			}
		}
	}
	return false
}
