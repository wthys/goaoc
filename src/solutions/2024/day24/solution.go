package day24

import (
	"fmt"
	"sort"
	"strconv"
	"strings"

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
	return "24"
}

type Wire string

type Bit uint64

type Op string

const (
	OpAnd Op = "AND"
	OpOr  Op = "OR"
	OpXor Op = "XOR"
)

type Gate struct {
	Left  Wire
	Right Wire
	Op    Op
	Out   Wire
}

type Circuit struct {
	Initial map[Wire]Bit
	Gates   map[Wire]Gate
}

func readInput(input []string) (Circuit, error) {
	circuit := Circuit{
		Initial: map[Wire]Bit{},
		Gates:   map[Wire]Gate{},
	}

	inInitial := true
	for _, line := range input {
		line = strings.TrimSpace(line)

		if line == "" {
			inInitial = false
			continue
		}

		if inInitial {
			name, value, found := strings.Cut(line, ": ")
			if !found {
				return Circuit{}, fmt.Errorf("invalid initial value line %q", line)
			}
			bit, err := strconv.ParseUint(value, 10, 8)
			if err != nil || bit > 1 {
				return Circuit{}, fmt.Errorf("invalid bit in line %q", line)
			}
			circuit.Initial[Wire(name)] = Bit(bit)
			continue
		}

		fields := strings.Fields(line)
		if len(fields) != 5 || fields[3] != "->" {
			return Circuit{}, fmt.Errorf("invalid gate line %q", line)
		}

		op := Op(fields[1])
		switch op {
		case OpAnd, OpOr, OpXor:
		default:
			return Circuit{}, fmt.Errorf("unknown operation in line %q", line)
		}

		gate := Gate{
			Left:  Wire(fields[0]),
			Right: Wire(fields[2]),
			Op:    op,
			Out:   Wire(fields[4]),
		}
		circuit.Gates[gate.Out] = gate
	}

	return circuit, nil
}

func (c Circuit) value(wire Wire, cache map[Wire]Bit) (Bit, error) {
	if bit, known := c.Initial[wire]; known {
		return bit, nil
	}
	if bit, cached := cache[wire]; cached {
		return bit, nil
	}

	gate, found := c.Gates[wire]
	if !found {
		return 0, fmt.Errorf("wire %q has no value and no gate", wire)
	}

	left, err := c.value(gate.Left, cache)
	if err != nil {
		return 0, err
	}
	right, err := c.value(gate.Right, cache)
	if err != nil {
		return 0, err
	}

	var bit Bit
	switch gate.Op {
	case OpAnd:
		bit = left & right
	case OpOr:
		bit = left | right
	case OpXor:
		bit = left ^ right
	}

	cache[wire] = bit
	return bit, nil
}

func (c Circuit) output() (uint64, error) {
	cache := map[Wire]Bit{}
	var number uint64

	for wire := range c.Gates {
		if !strings.HasPrefix(string(wire), "z") {
			continue
		}

		pos, err := strconv.Atoi(string(wire)[1:])
		if err != nil || pos < 0 || pos >= 64 {
			return 0, fmt.Errorf("invalid output wire %q", wire)
		}

		bit, err := c.value(wire, cache)
		if err != nil {
			return 0, err
		}
		number |= uint64(bit) << pos
	}

	return number, nil
}

func (s solution) Part1(input []string, opts solver.Options) (string, error) {
	circuit, err := readInput(input)
	if err != nil {
		return "", err
	}

	number, err := circuit.output()
	if err != nil {
		return "", err
	}

	opts.Debugf("output number: %d\n", number)

	return solver.Solved(number)
}

const (
	maxSwaps    = 4
	testBatches = 4 // 4 batches of 64 tests each
)

// Batch holds one wire's value for every test, one test per bit.
type Batch [testBatches]Bit

// Node is the gate that drives one wire. An empty Op marks an input wire.
type Node struct {
	Left  int
	Right int
	Op    Op
}

// Network is a Circuit with wires replaced by indexes, for fast simulation.
type Network struct {
	Names []Wire
	Index map[Wire]int
	Nodes []Node
	XBits []int
	YBits []int
	ZBits []int
}

type Swap struct {
	A int
	B int
}

type Candidate struct {
	Swap
	Wrong int
}

type Goal struct {
	Name string
	Calc func(x, y uint64) uint64
}

var goals = []Goal{
	{"addition", func(x, y uint64) uint64 { return x + y }},
	{"bitwise AND", func(x, y uint64) uint64 { return x & y }},
}

func newNetwork(circuit Circuit) (Network, error) {
	known := map[Wire]bool{}
	for wire := range circuit.Initial {
		known[wire] = true
	}
	for _, gate := range circuit.Gates {
		known[gate.Left] = true
		known[gate.Right] = true
		known[gate.Out] = true
	}

	names := make([]Wire, 0, len(known))
	for wire := range known {
		names = append(names, wire)
	}
	sort.Slice(names, func(i, j int) bool { return names[i] < names[j] })

	index := make(map[Wire]int, len(names))
	for i, wire := range names {
		index[wire] = i
	}

	nodes := make([]Node, len(names))
	for _, gate := range circuit.Gates {
		nodes[index[gate.Out]] = Node{
			Left:  index[gate.Left],
			Right: index[gate.Right],
			Op:    gate.Op,
		}
	}

	net := Network{Names: names, Index: index, Nodes: nodes}
	net.XBits = net.bitWires("x")
	net.YBits = net.bitWires("y")
	net.ZBits = net.bitWires("z")

	if len(net.XBits) == 0 || len(net.YBits) == 0 || len(net.ZBits) == 0 {
		return Network{}, fmt.Errorf("missing x, y or z wires")
	}
	if len(net.XBits) > 63 || len(net.YBits) > 63 || len(net.ZBits) > 64 {
		return Network{}, fmt.Errorf("too many bits for 64-bit tests")
	}

	return net, nil
}

func (n Network) bitWires(prefix string) []int {
	var wires []int
	for pos := 0; ; pos++ {
		wire, found := n.Index[Wire(fmt.Sprintf("%s%02d", prefix, pos))]
		if !found {
			return wires
		}
		wires = append(wires, wire)
	}
}

// cone returns every gate wire that the root wire depends on, root included.
func (n Network) cone(root int) []int {
	seen := make([]bool, len(n.Nodes))
	var gates []int

	var walk func(wire int)
	walk = func(wire int) {
		if seen[wire] {
			return
		}
		seen[wire] = true

		node := n.Nodes[wire]
		if node.Op == "" {
			return
		}
		gates = append(gates, wire)
		walk(node.Left)
		walk(node.Right)
	}
	walk(root)

	return gates
}

func (s solution) Part2(input []string, opts solver.Options) (string, error) {
	circuit, err := readInput(input)
	if err != nil {
		return "", err
	}

	net, err := newNetwork(circuit)
	if err != nil {
		return "", err
	}

	for _, goal := range goals {
		tester := newTester(net, goal)
		used := make([]bool, len(net.Nodes))

		swaps, found := tester.search(used, nil)
		if !found {
			opts.Debugf("no swaps found for %s\n", goal.Name)
			continue
		}

		var names []string
		for _, swap := range swaps {
			opts.Debugf("%s: swap %s <-> %s\n", goal.Name, net.Names[swap.A], net.Names[swap.B])
			names = append(names, string(net.Names[swap.A]), string(net.Names[swap.B]))
		}
		sort.Strings(names)

		return solver.Solved(strings.Join(names, ","))
	}

	return "", fmt.Errorf("no swaps of up to %d pairs make the circuit correct", maxSwaps)
}
