package day6

import (
	"errors"
	"fmt"

	DM "github.com/wthys/goaoc/collections/defaultmap"
	"github.com/wthys/goaoc/collections/set"
	"github.com/wthys/goaoc/grid"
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
	return "6"
}

func (s solution) Part1(input []string, opts solver.Options) (string, error) {
	lmap := readInput(input)

	corners := set.NewFor(0)
	topleft := -1
	lmap.ForEach(func(id int, neejbers *set.Set[int]) {
		if neejbers.Len() == 2 {
			corners.Add(id)
			if topleft < 0 {
				topleft = id
			}
		}
	})

	levels, longestlevel := levelise(topleft, opts, lmap)

	opts.Debugf("== DIAGONAL ==\n")
	others := set.NewFromSlice(levels[longestlevel]).Intersect(corners)

	bottomleft := -1
	topright := -1
	others.ForEach(func(node int) {
		if bottomleft < 0 {
			bottomleft = node
			return
		}

		if topright < 0 {
			topright = node
			return
		}
	})

	btd := pathfinding.ConstructDijkstra(bottomleft, func(node int) []int {
		return lmap.Get(node).Values()
	})
	trd := pathfinding.ConstructDijkstra(topright, func(node int) []int {
		return lmap.Get(node).Values()
	})

	center := -1
	for _, node := range levels[longestlevel] {
		if others.Has(node) {
			continue
		}

		btlen := btd.ShortestPathLengthTo(node)
		trlen := trd.ShortestPathLengthTo(node)

		if btlen == trlen {
			center = node
			break
		}
	}

	return solver.Solved(center)
}

func levelise(topleft int, opts solver.Options, lmap DM.DefaultMap[int, *set.Set[int]]) (map[int][]int, int) {
	levels := map[int][]int{
		0: {topleft},
	}
	visited := set.New(topleft)
	level := 0
	longestlevel := 0
	opts.Debugf("== LEVELS ==\n")
	opts.Debugf(" %v : %v\n", level, set.NewFromSlice(levels[0]))
	maxlevel := lmap.Len()
	for level < maxlevel {
		queue := set.NewFromSlice(levels[level])
		if queue.IsEmpty() {
			break
		}

		nextlvl := set.NewFor(0)

		queue.ForEach(func(nbr int) {
			visited.Add(nbr)
			lmap.Get(nbr).Subtract(visited).Subtract(queue).ForEach(func(id int) {
				nextlvl.Add(id)
			})
		})

		level += 1
		levels[level] = nextlvl.Values()
		if queue.Len() < nextlvl.Len() {
			longestlevel = level
		}
		opts.Debugf(" %v : %v\n", level, nextlvl)
	}
	return levels, longestlevel
}

func (s solution) Part2(input []string, opts solver.Options) (string, error) {
	lmap := readInput(input)

	corners := set.NewFor(0)
	topleft := -1
	lmap.ForEach(func(id int, neejbers *set.Set[int]) {
		if neejbers.Len() == 2 {
			corners.Add(id)
			if topleft < 0 {
				topleft = id
			}
		}
	})

	levels, _ := levelise(topleft, opts, lmap)

	coords := map[int]L.Location{
		topleft: L.New(0, 0),
	}

	L1 := levels[1]
	coords[L1[0]] = L.New(1, 0)
	coords[L1[1]] = L.New(0, 1)
	for level := 2; level < len(levels); level++ {
		nodes := set.NewFromSlice(levels[level])
		if nodes.IsEmpty() {
			continue
		}

		singles := set.NewFor(0)
		parents := set.NewFromSlice(levels[level-1])
		nodes.ForEach(func(node int) {
			prevs := lmap.Get(node).Intersect(parents).Values()
			if len(prevs) == 1 {
				singles.Add(node)
			}

			locs := [2]L.Location{}
			for idx, prev := range prevs {
				locs[idx] = coords[prev]
			}
			coords[node] = mergeLoc(locs[0], locs[1])
		})

		// handle the singles
		singles.ForEach(func(single int) {
			parent := lmap.Get(single).Intersect(parents).Values()[0]
			sibling := lmap.Get(parent).Intersect(nodes).Remove(single).Values()[0]
			parentpos := coords[parent]
			siblingpos := coords[sibling]
			diff := siblingpos.Subtract(parentpos)
			coords[single] = parentpos.Add(L.New(diff.Y, diff.X))
		})
	}

	// transform the grid
	rskel := skeleton(REFS)
	refcoords := map[int]L.Location{
		1: REFS[0],
		2: REFS[1],
		3: REFS[2],
	}

	opts.IfDebugDo(visualise("REFS", refcoords))

	pskel := skeleton(getPoints(coords))
	opts.IfDebugDo(visualise("VANILLA", coords))
	opts.Debugf("VANILLA\n found  = %v\n expect = %v\n", pskel, rskel)

	it, err := NewIntTransform2D(getPoints(coords), REFS)
	if err != nil {
		return solver.Error(err)
	}

	transformed := transform(coords, it)

	opts.IfDebugDo(visualise("TRANSFORMED", transformed))
	pskel = skeleton(getPoints(transformed))
	opts.Debugf("TRANSFORMED\n found  = %v\n expect = %v\n", pskel, rskel)

	important := transformed[util.IIf(len(transformed) < 10, 7, 2026)]

	return solver.Solved(fmt.Sprintf("%v,%v", important.X, important.Y))
}

var REFS = [3]L.Location{L.New(47, 30), L.New(29, 59), L.New(56, 35)}

func visualise(label string, coords map[int]L.Location) func(solver.Options) {
	return func(_ solver.Options) {
		g := grid.New[int]()
		for id, loc := range coords {
			g.Set(loc, id)
		}

		fmt.Printf("=== %v ===\n", label)
		g.Print()
	}
}

func skeleton(pts [3]L.Location) [2]L.Location {
	return [2]L.Location{
		pts[1].Subtract(pts[0]),
		pts[2].Subtract(pts[1]),
	}
}

func getPoints(coords map[int]L.Location) [3]L.Location {
	return [3]L.Location{coords[1], coords[2], coords[3]}
}

func mergeLoc(a, b L.Location) L.Location {
	return L.New(util.Max(a.X, b.X), util.Max(a.Y, b.Y))
}

func transform(coords map[int]L.Location, it IntTransform2D) map[int]L.Location {
	new := map[int]L.Location{}
	for id, loc := range coords {
		new[id] = it.Apply(loc)
	}
	return new
}

func readInput(input []string) DM.DefaultMap[int, *set.Set[int]] {
	lmap := DM.ForKey(0, func() *set.Set[int] {
		return set.NewFor(0)
	})

	for _, line := range input {
		nums := []int{}
		for _, n := range util.ExtractRegex("[0-9]+", line) {
			nums = append(nums, util.ExtractInts(n)[0])
		}

		if len(nums) == 0 {
			continue
		}

		src := nums[0]
		lmap.Get(src).AddAll(nums[1:])
		for _, dest := range nums[1:] {
			lmap.Get(dest).Add(src)
		}
	}

	return lmap
}

type IntTransform2D struct {
	C, S, D int64      // Scaled cosine, sine, and denominator (u_x^2 + u_y^2)
	Flipped bool       // True if Y-axis was flipped to match handedness
	P1, Q1  L.Location // Anchor points for translation
}

// NewIntTransform2D computes a 2D similarity/rigid transform from 3 L.Location pairs using only integer math.
func NewIntTransform2D(p [3]L.Location, q [3]L.Location) (IntTransform2D, error) {
	// Cast to int64 internally so multiplications don't overflow if L.Location uses int/int32
	p0x, p0y := int64(p[0].X), int64(p[0].Y)
	p1x, p1y := int64(p[1].X), int64(p[1].Y)
	p2x, p2y := int64(p[2].X), int64(p[2].Y)

	q0x, q0y := int64(q[0].X), int64(q[0].Y)
	q1x, q1y := int64(q[1].X), int64(q[1].Y)
	q2x, q2y := int64(q[2].X), int64(q[2].Y)

	// 1. Check winding order (2D cross product) to detect coordinate flip
	signA := (p1x-p0x)*(p2y-p0y) - (p1y-p0y)*(p2x-p0x)
	signB := (q1x-q0x)*(q2y-q0y) - (q1y-q0y)*(q2x-q0x)

	if signA == 0 || signB == 0 {
		return IntTransform2D{}, errors.New("locations cannot be collinear")
	}

	// Opposite signs mean one frame is mirrored (flipped)
	flipped := (signA > 0) != (signB > 0)
	if flipped {
		p0y = -p0y
		p1y = -p1y
		p[0].Y = -p[0].Y
	}

	// 2. Reference vectors u (Frame A) and v (Frame B)
	ux, uy := p1x-p0x, p1y-p0y
	vx, vy := q1x-q0x, q1y-q0y

	d := ux*ux + uy*uy
	if d == 0 {
		return IntTransform2D{}, errors.New("p[0] and p[1] must be distinct")
	}

	// 3. Dot and 2D cross products give scaled cos(theta) and sin(theta)
	c := ux*vx + uy*vy
	s := ux*vy - uy*vx

	return IntTransform2D{
		C:       c,
		S:       s,
		D:       d,
		Flipped: flipped,
		P1:      p[0],
		Q1:      q[0],
	}, nil
}

// Apply transforms an L.Location from Frame A into Frame B.
func (t IntTransform2D) Apply(loc L.Location) L.Location {
	ptY := int64(loc.Y)
	if t.Flipped {
		ptY = -ptY
	}

	// Translate relative to anchor P1
	dx := int64(loc.X) - int64(t.P1.X)
	dy := ptY - int64(t.P1.Y)

	// Rotate, scale, and divide with half-up rounding
	rotX := divRound(t.C*dx-t.S*dy, t.D)
	rotY := divRound(t.S*dx+t.C*dy, t.D)

	// Translate to Frame B (remove int(...) cast if L.Location.X/Y are already int64)
	return L.Location{
		X: int(int64(t.Q1.X) + rotX),
		Y: int(int64(t.Q1.Y) + rotY),
	}
}

// divRound performs integer division rounded to the nearest integer.
func divRound(num, den int64) int64 {
	if num >= 0 {
		return (num + den/2) / den
	}
	return (num - den/2) / den
}
