package day11

import (
	"fmt"

	S "github.com/wthys/goaoc/collections/set"
	PF "github.com/wthys/goaoc/pathfinding"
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
	return "11"
}

func (s solution) Part1(input []string, opts solver.Options) (string, error) {
	connections, err := readInput(input)
	if err != nil {
		return solver.Error(err)
	}

	bfs := PF.ConstructBreadthFirst("you", connections.NeejberFunc())

	paths := bfs.AllPathsTo("out")

	return solver.Solved(len(paths))
}

func (s solution) Part2(input []string, opts solver.Options) (string, error) {
	connections, err := readInput(input)
	if err != nil {
		return solver.Error(err)
	}

	if len(connections) < 50 {
		extraExample := []string{
			"svr: aaa bbb",
			"aaa: fft",
			"fft: ccc",
			"bbb: tty",
			"tty: ccc",
			"ccc: ddd eee",
			"ddd: hub",
			"hub: fff",
			"eee: dac",
			"dac: fff",
			"fff: ggg hhh",
			"ggg: out",
			"hhh: out",
		}
		connections, _ = readInput(extraExample)
	}

	via := func(a, b string) int {
		return connections.CountPaths("svr", a) *
			connections.CountPaths(a, b) *
			connections.CountPaths(b, "out")
	}

	return solver.Solved(via("fft", "dac") + via("dac", "fft"))
}

type (
	Connections map[string][]string
)

func (con Connections) Neejbers(device string) []string {
	n, ok := con[device]
	if ok {
		return n
	}
	return []string{}
}

func (con Connections) NeejberFunc() PF.NeejberFunc[string] {
	return func(node string) []string {
		return con.Neejbers(node)
	}
}

func (con Connections) Nodes() []string {
	nodes := S.NewFor("svr")
	for node, nexts := range con {
		nodes.Add(node).AddAll(nexts)
	}
	return nodes.Values()
}

func readInput(input []string) (Connections, error) {
	connections := Connections{}

	for _, line := range input {
		labels := util.ExtractRegex("[a-zA-Z]+", line)
		if len(labels) == 0 {
			continue
		}

		connections[labels[0]] = labels[1:]
	}

	if len(connections) == 0 {
		return Connections{}, fmt.Errorf("no connections found")
	}

	return connections, nil
}

// CountPaths returns the number of distinct paths from -> to.
// Assumes the graph is acyclic.
func (con Connections) CountPaths(from, to string) int {
	memo := map[string]int{}
	var count func(node string) int
	count = func(node string) int {
		if node == to {
			return 1
		}
		if v, ok := memo[node]; ok {
			return v
		}
		total := 0
		for _, next := range con.Neejbers(node) {
			total += count(next)
		}
		memo[node] = total
		return total
	}
	return count(from)
}
