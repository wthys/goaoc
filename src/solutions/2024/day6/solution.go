package day6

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
	return "6"
}

func (s solution) Part1(input []string, opts solver.Options) (string, error) {
	guard, grid, err := parseInput(input)
	if err != nil {
		return solver.Error(err)
	}

	guards, _ := simulateGuard(guard, grid, L.Locations{})

	return solver.Solved(guards.PositionSet().Len())
}

type lab struct {
	w, h int
	dist []int32  // free cells ahead of (cell, dir) before a wall or the edge
	hit  []bool   // true if a wall ends the run, false if the edge does
	seen []uint32 // per (cell, dir): generation in which this post-turn state was visited
	gen  uint32
}

var dx = [4]int{0, 1, 0, -1} // up, right, down, left (clockwise, same turn order as rotate)
var dy = [4]int{-1, 0, 1, 0}

func newLab(wall []bool, w, h int) *lab {
	m := &lab{w: w, h: h,
		dist: make([]int32, w*h*4),
		hit:  make([]bool, w*h*4),
		seen: make([]uint32, w*h*4),
	}
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			if wall[y*w+x] {
				continue
			}
			for d := 0; d < 4; d++ {
				cx, cy, n := x, y, int32(0)
				for {
					nx, ny := cx+dx[d], cy+dy[d]
					if nx < 0 || ny < 0 || nx >= w || ny >= h {
						break
					}
					if wall[ny*w+nx] {
						m.hit[(y*w+x)*4+d] = true
						break
					}
					cx, cy, n = nx, ny, n+1
				}
				m.dist[(y*w+x)*4+d] = n
			}
		}
	}
	return m
}

// loops reports whether a guard starting at (pos, dir) loops when an extra wall is at (ox, oy).
func (m *lab) loops(pos, dir, ox, oy int) bool {
	m.gen++
	px, py := pos%m.w, pos/m.w
	for {
		i := pos*4 + dir
		d, hit := int(m.dist[i]), m.hit[i]

		// distance to the extra wall if it lies ahead on this line
		k := 0
		switch dir {
		case 0:
			if ox == px && oy < py {
				k = py - oy
			}
		case 1:
			if oy == py && ox > px {
				k = ox - px
			}
		case 2:
			if ox == px && oy > py {
				k = oy - py
			}
		case 3:
			if oy == py && ox < px {
				k = px - ox
			}
		}
		if k > 0 && k <= d {
			d, hit = k-1, true
		}

		if !hit {
			return false // walks off the map
		}
		px += dx[dir] * d
		py += dy[dir] * d
		pos = py*m.w + px
		dir = (dir + 1) % 4

		s := pos*4 + dir
		if m.seen[s] == m.gen {
			return true
		}
		m.seen[s] = m.gen
	}
}

func (s solution) Part2(input []string, opts solver.Options) (string, error) {
	h := len(input)
	if h == 0 {
		return solver.Error(fmt.Errorf("no map provided"))
	}
	w := len(input[0]) // assumes a rectangular map
	wall := make([]bool, w*h)
	pos, dir := -1, 0
	for y, line := range input {
		for x := 0; x < w && x < len(line); x++ {
			switch line[x] {
			case '.':
			case '^':
				pos, dir = y*w+x, 0
			case '>':
				pos, dir = y*w+x, 1
			case 'v':
				pos, dir = y*w+x, 2
			case '<':
				pos, dir = y*w+x, 3
			default:
				wall[y*w+x] = true
			}
		}
	}
	if pos < 0 {
		return solver.Error(fmt.Errorf("no guard present"))
	}

	m := newLab(wall, w, h)
	tried := make([]bool, w*h)
	tried[pos] = true // the start cell can't hold an obstacle
	count := 0

	// walk the original path cell by cell; on first entry into a cell,
	// test an obstacle there, starting from the state just before entering it
	for {
		nx, ny := pos%w+dx[dir], pos/w+dy[dir]
		if nx < 0 || ny < 0 || nx >= w || ny >= h {
			break
		}
		next := ny*w + nx
		if wall[next] {
			dir = (dir + 1) % 4
			continue
		}
		if !tried[next] {
			tried[next] = true
			if m.loops(pos, dir, nx, ny) {
				count++
			}
		}
		pos = next
	}

	return solver.Solved(count)
}

func simulateGuard(guard Guard, grid *G.Grid[string], obstacles L.Locations) (Guards, bool) {
	// Place obstacles on the shared grid, remembering the original values
	originals := make([]string, len(obstacles))
	for i, obs := range obstacles {
		if v, err := grid.Get(obs); err == nil {
			originals[i] = v
			grid.Set(obs, "O")
		}
	}
	// Restore even if we return early
	defer func() {
		for i, obs := range obstacles {
			if originals[i] != "" {
				grid.Set(obs, originals[i])
			}
		}
	}()

	visited := S.New(guard)
	newG, ok := guard.Move(grid)
	for ok {
		if visited.Has(newG) {
			return visited.Values(), true
		}
		visited.Add(newG)
		newG, ok = newG.Move(grid)
	}

	return visited.Values(), false
}

type Guard struct {
	pos L.Location
	dir L.Location
}

type Guards []Guard

var (
	dirUp    = L.New(0, -1)
	dirRight = L.New(1, 0)
	dirDown  = L.New(0, 1)
	dirLeft  = L.New(-1, 0)
)

func rotate(g Guard) Guard {
	switch g.dir {
	case dirUp:
		return Guard{g.pos, dirRight}
	case dirRight:
		return Guard{g.pos, dirDown}
	case dirDown:
		return Guard{g.pos, dirLeft}
	default:
		return Guard{g.pos, dirUp}
	}
}

func (g Guard) Move(grid *G.Grid[string]) (Guard, bool) {
	newPos := g.pos.Add(g.dir)
	v, err := grid.Get(newPos)
	if err != nil {
		return Guard{}, false
	}
	if v != "." {
		return rotate(g), true
	}
	return Guard{newPos, g.dir}, true
}

func (guards Guards) PositionSet() *S.Set[L.Location] {
	return S.New(guards.Positions()...)
}

func (guards Guards) Positions() L.Locations {
	locs := L.Locations{}
	for _, g := range guards {
		locs = append(locs, g.pos)
	}
	return locs
}

func parseInput(input []string) (Guard, *G.Grid[string], error) {
	guard := Guard{}
	guardSet := false
	grid := G.New[string]()

	dirs := map[rune]L.Location{
		'^': L.New(0, -1),
		'>': L.New(1, 0),
		'v': L.New(0, 1),
		'<': L.New(-1, 0),
	}

	for y, line := range input {
		for x, v := range line {
			pos := L.New(x, y)
			grid.Set(pos, string(v))

			dir, ok := dirs[v]
			if ok {
				guard = Guard{pos, dir}
				grid.Set(pos, ".")
				guardSet = true
			}
		}
	}

	if grid.Len() == 0 {
		return Guard{}, nil, fmt.Errorf("no map provided")
	}

	if !guardSet {
		return Guard{}, nil, fmt.Errorf("no guard present")
	}

	return guard, grid, nil
}

type Region struct {
	display   string
	locations *S.Set[L.Location]
}
type RegionMap []Region

func visualiseRegions(grid *G.Grid[string], regionMap RegionMap) {
	grid.PrintFuncWithLoc(func(loc L.Location, v string, _ error) string {
		for _, region := range regionMap {
			if region.locations.Has(loc) {
				return region.display
			}
		}
		return v
	})
}
