package day12

import (
	"regexp"
	"slices"

	"github.com/wthys/goaoc/collections/set"
	L "github.com/wthys/goaoc/location"
	"github.com/wthys/goaoc/solver"
	"github.com/wthys/goaoc/util"
)

type solution struct{}

func init() {
	solver.Register(solution{})
}

func (s solution) Year() string {
	return "2025"
}

func (s solution) Day() string {
	return "12"
}

func (s solution) Part1(input []string, opts solver.Options) (string, error) {
	shapes, regions := readInput(input)

	valid := 0
	for _, region := range regions {
		area := region.W * region.H
		reqArea := 0
		reqCount := 0
		for idx, n := range region.presents {
			if n == 0 {
				continue
			}
			reqCount += n
			for _, shape := range shapes {
				if shape.idx == idx {
					reqArea += shape.Area() * n
					break
				}
			}
		}

		// total requested area is bigger than the region
		if area < reqArea {
			continue
		}

		// is there ample room?
		if (region.W/3)*(region.H/3) >= reqCount {
			valid += 1
			continue
		}

		if region.Search(shapes) {
			valid += 1
		}
	}

	return solver.Solved(valid)
}

func (s solution) Part2(input []string, opts solver.Options) (string, error) {
	return solver.NotImplemented()
}

type (
	Shape struct {
		idx   int
		cells L.Locations
	}

	Region struct {
		W        int
		H        int
		presents []int
	}
)

var (
	re_shape  = regexp.MustCompile("^[0-9]+:")
	re_region = regexp.MustCompile("^[0-9]+x[0-9]+:")
)

func readInput(input []string) ([]Shape, []Region) {
	shapes := []Shape{}
	regions := []Region{}
	shapeY := -1
	shape := Shape{}
	for _, line := range input {
		if shapeY >= 0 {
			if len(line) == 0 {
				mirror := shape.Mirror()
				shapesSeen := set.NewFor(0)
				for range 4 {
					skey := shape.Key()
					if !shapesSeen.Has(skey) {
						shapes = append(shapes, shape)
						shapesSeen.Add(skey)
					}
					mkey := mirror.Key()
					if !shapesSeen.Has(mkey) {
						shapes = append(shapes, mirror)
						shapesSeen.Add(mkey)
					}
					shape = shape.Rotate90()
					mirror = mirror.Rotate90()
				}
				shape = Shape{}
				shapeY = -1
			} else {
				for x, c := range line {
					if c == '#' {
						shape.cells = append(shape.cells, L.New(x, shapeY))
					}
				}
				shapeY += 1
			}
		}

		if re_shape.MatchString(line) {
			shapeY = 0
			shape.idx = util.ExtractInts(line)[0]
			shape.cells = L.Locations{}
		}

		if re_region.MatchString(line) {
			nums := util.ExtractInts(line)
			regions = append(regions, Region{nums[0], nums[1], nums[2:]})
		}
	}

	return shapes, regions
}

func (s Shape) Mirror() Shape {
	other := Shape{s.idx, nil}

	maxX := 0
	for _, loc := range s.cells {
		maxX = util.Max(maxX, loc.X)
	}

	cells := L.Locations{}
	for _, loc := range s.cells {
		cells = append(cells, L.New(maxX-loc.X, loc.Y))
	}
	other.cells = cells

	return other
}

func (s Shape) Rotate90() Shape {
	other := Shape{s.idx, nil}

	maxX := 0
	for _, loc := range s.cells {
		maxX = util.Max(maxX, loc.X)
	}

	cells := L.Locations{}
	for _, loc := range s.cells {
		cells = append(cells, loc.Rotate90(1).Add(L.New(0, maxX)))
	}

	other.cells = cells
	return other
}

func (s Shape) Key() int {
	key := 0
	for _, c := range s.cells {
		key |= 1 << (c.Y*3 + c.X)
	}
	return key
}

func (s Shape) Area() int {
	return len(s.cells)
}

func dedup(shapes []Shape) map[int][]Shape {
	grouped := map[int][]Shape{}
	for _, shape := range shapes {
		xx, ok := grouped[shape.idx]
		if !ok {
			xx = []Shape{}
		}

		xx = append(xx, shape)
		grouped[shape.idx] = xx
	}

	return grouped
}

func (r Region) Search(shapes []Shape) bool {
	grid := [][]bool{}
	for range r.H {
		row := []bool{}
		for range r.W {
			row = append(row, false)
		}
		grid = append(grid, row)
	}
	left := slices.Clone(r.presents)
	orients := dedup(shapes)
	slack := r.W * r.H
	for idx, n := range r.presents {
		shape := orients[idx][0]
		slack -= shape.Area() * n
	}

	return search(grid, left, orients, slack)
}

// anchor returns the cell with the smallest Y, then the smallest X.
func anchor(cells L.Locations) L.Location {
	best := cells[0]
	for _, c := range cells[1:] {
		if c.Y < best.Y || (c.Y == best.Y && c.X < best.X) {
			best = c
		}
	}
	return best
}

// canPlace checks bounds and overlap for every cell at offset (ox, oy).
func canPlace(grid [][]bool, cells L.Locations, ox, oy int) bool {
	for _, c := range cells {
		x, y := c.X+ox, c.Y+oy
		if y < 0 || y >= len(grid) || x < 0 || x >= len(grid[0]) || grid[y][x] {
			return false
		}
	}
	return true
}

// mark sets every cell at offset (ox, oy) to v.
func mark(grid [][]bool, cells L.Locations, ox, oy int, v bool) {
	for _, c := range cells {
		grid[c.Y+oy][c.X+ox] = v
	}
}

func search(grid [][]bool, left []int, orients map[int][]Shape, slack int) bool {
	// Success: no presents remain.
	remaining := 0
	for _, n := range left {
		remaining += n
	}
	if remaining == 0 {
		return true
	}

	// Find the first empty cell in reading order.
	ex, ey := -1, -1
scan:
	for y := range grid {
		for x := range grid[y] {
			if !grid[y][x] {
				ex, ey = x, y
				break scan
			}
		}
	}
	if ex < 0 {
		return false
	}

	// Try every present orientation with its anchor on the empty cell.
	for idx, n := range left {
		if n == 0 {
			continue
		}
		for _, o := range orients[idx] {
			a := anchor(o.cells)
			ox, oy := ex-a.X, ey-a.Y
			if !canPlace(grid, o.cells, ox, oy) {
				continue
			}
			mark(grid, o.cells, ox, oy, true)
			left[idx]--
			if search(grid, left, orients, slack) {
				return true
			}
			left[idx]++
			mark(grid, o.cells, ox, oy, false)
		}
	}

	// Try leaving this cell empty, if slack allows.
	if slack > 0 {
		grid[ey][ex] = true
		if search(grid, left, orients, slack-1) {
			return true
		}
		grid[ey][ex] = false
	}
	return false
}
