package day9

import (
	"cmp"
	"fmt"
	"slices"
	"sort"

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
	return "2025"
}

func (s solution) Day() string {
	return "9"
}

func (s solution) Part1(input []string, opts solver.Options) (string, error) {
	tiles, err := readInput(input)
	if err != nil {
		return solver.Error(err)
	}

	largest := -1
	extra := L.New(1, 1)

	for idx, a := range tiles[:len(tiles)-1] {
		for _, b := range tiles[idx+1:] {
			rect := b.Subtract(a).Abs().Add(extra)
			area := rect.X * rect.Y
			if area > largest {
				opts.Debugf("NEW largest rect: %v-%v, %v (%v tiles)\n", a, b, rect, area)
				largest = area
			}
		}
	}

	return solver.Solved(largest)
}

// seg is an axis-aligned edge: fixed coordinate c, spanning lo..hi on the other axis.
type seg struct{ c, lo, hi int }

// anyHit reports whether any seg has c in [cLo,cHi] and its span overlaps [qLo,qHi].
// list must be sorted by c.
func anyHit(list []seg, cLo, cHi, qLo, qHi int) bool {
	i := sort.Search(len(list), func(i int) bool { return list[i].c >= cLo })
	for ; i < len(list) && list[i].c <= cHi; i++ {
		if list[i].lo <= qHi && list[i].hi >= qLo {
			return true
		}
	}
	return false
}

func (s solution) Part2(input []string, opts solver.Options) (string, error) {
	tiles, err := readInput(input)
	if err != nil {
		return solver.Error(err)
	}

	roundtiles := append(tiles, tiles[0])

	// horizontal edges: c = y, span = x. vertical edges: c = x, span = y.
	var hs, vs []seg
	diagonal := false
	util.PairWiseDo(roundtiles, func(a, b L.Location) {
		switch {
		case a.Y == b.Y:
			hs = append(hs, seg{a.Y, min(a.X, b.X), max(a.X, b.X)})
		case a.X == b.X:
			vs = append(vs, seg{a.X, min(a.Y, b.Y), max(a.Y, b.Y)})
		default:
			diagonal = true
		}
	})
	if diagonal {
		return solver.Error(fmt.Errorf("found a non axis-aligned edge"))
	}
	byC := func(x, y seg) int { return cmp.Compare(x.c, y.c) }
	slices.SortFunc(hs, byC)
	slices.SortFunc(vs, byC)

	// hitsBox: does any polygon edge touch the box (inclusive)?
	hitsBox := func(x1, x2, y1, y2 int) bool {
		xa, xb := min(x1, x2), max(x1, x2)
		ya, yb := min(y1, y2), max(y1, y2)
		return anyHit(hs, ya, yb, xa, xb) || anyHit(vs, xa, xb, ya, yb)
	}

	type candidate struct {
		a, b L.Location
		size int
	}
	cands := make([]candidate, 0, len(tiles)*(len(tiles)-1)/2)
	for idx, a := range tiles[:len(tiles)-1] {
		for _, b := range tiles[idx+1:] {
			rect := G.BoundsFromLocations(a, b)
			cands = append(cands, candidate{a, b, rect.Width() * rect.Height()})
		}
	}
	slices.SortFunc(cands, func(x, y candidate) int {
		return cmp.Compare(y.size, x.size) // descending
	})

	largest := -1
	for _, c := range cands {
		minX, maxX := min(c.a.X, c.b.X), max(c.a.X, c.b.X)
		minY, maxY := min(c.a.Y, c.b.Y), max(c.a.Y, c.b.Y)
		if hitsBox(minX+1, maxX-1, minY+1, maxY-1) {
			continue
		}
		opts.Debugf("largest rect: %v-%v (%v tiles)\n", c.a, c.b, c.size)
		largest = c.size
		break
	}

	return solver.Solved(largest)
}

func readInput(input []string) (L.Locations, error) {
	tiles := L.Locations{}

	for _, line := range input {
		nums := util.ExtractInts(line)
		if len(nums) != 2 {
			continue
		}

		tiles = append(tiles, L.New(nums[0], nums[1]))
	}

	if len(tiles) == 0 {
		return L.Locations{}, fmt.Errorf("no tiles found")
	}
	return tiles, nil
}
