package day8

import (
	"cmp"
	"fmt"
	"slices"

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
	return "8"
}

func (s solution) Part1(input []string, opts solver.Options) (string, error) {
	junctions, edges, err := prepare(input)
	if err != nil {
		return solver.Error(err)
	}

	limit := 1000
	if len(input) < 25 { // example input
		limit = 10
	}

	d := newDSU(len(junctions))
	for _, e := range edges[:min(limit, len(edges))] {
		d.union(e.a, e.b)
	}

	sizes := []int{}
	for i := range junctions {
		if d.find(i) == i {
			sizes = append(sizes, d.size[i])
		}
	}
	slices.SortFunc(sizes, func(a, b int) int { return cmp.Compare(b, a) })
	if len(sizes) < 3 {
		return solver.Error(fmt.Errorf("fewer than 3 circuits"))
	}

	opts.Debugf(" sizes: %v\n circuits: %v\n", sizes, len(sizes))
	return solver.Solved(sizes[0] * sizes[1] * sizes[2])
}

func (s solution) Part2(input []string, opts solver.Options) (string, error) {
	junctions, edges, err := prepare(input)
	if err != nil {
		return solver.Error(err)
	}

	d := newDSU(len(junctions))
	for _, e := range edges {
		if d.union(e.a, e.b) && d.comps == 1 {
			return solver.Solved(junctions[e.a].X * junctions[e.b].X)
		}
	}
	return solver.Error(fmt.Errorf("junctions never form a single circuit"))
}

// ---- shared ----

type edge struct {
	a, b int // junction indices
	dist int // squared distance (no sqrt/float needed for ordering)
}

func prepare(input []string) (L.Locations3, []edge, error) {
	junctions, err := readInput(input)
	if err != nil {
		return nil, nil, err
	}
	return junctions, sortedEdges(junctions), nil
}

func sortedEdges(js L.Locations3) []edge {
	n := len(js)
	edges := make([]edge, 0, n*(n-1)/2)
	for i := 0; i < n; i++ {
		for j := i + 1; j < n; j++ {
			dx, dy, dz := js[i].X-js[j].X, js[i].Y-js[j].Y, js[i].Z-js[j].Z
			edges = append(edges, edge{i, j, dx*dx + dy*dy + dz*dz})
		}
	}
	slices.SortFunc(edges, func(x, y edge) int { return cmp.Compare(x.dist, y.dist) })
	return edges
}

type dsu struct {
	parent, size []int
	comps        int
}

func newDSU(n int) *dsu {
	d := &dsu{make([]int, n), make([]int, n), n}
	for i := range d.parent {
		d.parent[i], d.size[i] = i, 1
	}
	return d
}

func (d *dsu) find(x int) int {
	for d.parent[x] != x {
		d.parent[x] = d.parent[d.parent[x]] // path halving
		x = d.parent[x]
	}
	return x
}

// union returns true if a and b were in different circuits.
func (d *dsu) union(a, b int) bool {
	ra, rb := d.find(a), d.find(b)
	if ra == rb {
		return false
	}
	if d.size[ra] < d.size[rb] {
		ra, rb = rb, ra
	}
	d.parent[rb] = ra
	d.size[ra] += d.size[rb]
	d.comps--
	return true
}

func readInput(input []string) (L.Locations3, error) {
	junctions := L.Locations3{}
	for no, line := range input {
		nums := util.ExtractInts(line)
		if len(nums) == 0 {
			continue
		}
		if len(nums) < 3 {
			return nil, fmt.Errorf("line %v: not enough numbers, expected 3", no+1)
		}
		junctions = append(junctions, L.New3(nums[0], nums[1], nums[2]))
	}
	if len(junctions) == 0 {
		return nil, fmt.Errorf("no junctions provided")
	}
	return junctions, nil
}
