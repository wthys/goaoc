package day24

import (
	"math/rand"
	"sort"
)

type VisitState uint8

const (
	unvisited VisitState = iota
	visiting
	done
)

// Tester simulates a Network on random inputs and compares with the Goal.
type Tester struct {
	Net      Network
	Expected []Batch
	values   []Batch
	state    []VisitState
}

func newTester(net Network, goal Goal) *Tester {
	rng := rand.New(rand.NewSource(24))

	tester := &Tester{
		Net:      net,
		Expected: make([]Batch, len(net.ZBits)),
		values:   make([]Batch, len(net.Nodes)),
		state:    make([]VisitState, len(net.Nodes)),
	}

	for _, wires := range [][]int{net.XBits, net.YBits} {
		for _, wire := range wires {
			for batch := range tester.values[wire] {
				tester.values[wire][batch] = Bit(rng.Uint64())
			}
		}
	}

	for batch := 0; batch < testBatches; batch++ {
		for lane := 0; lane < 64; lane++ {
			x := tester.number(net.XBits, batch, lane)
			y := tester.number(net.YBits, batch, lane)
			result := goal.Calc(x, y)
			for pos := range net.ZBits {
				tester.Expected[pos][batch] |= Bit((result>>pos)&1) << lane
			}
		}
	}

	return tester
}

func (t *Tester) number(wires []int, batch, lane int) uint64 {
	var number uint64
	for pos, wire := range wires {
		number |= uint64((t.values[wire][batch]>>lane)&1) << pos
	}
	return number
}

// eval computes a wire's value. It returns false when the wiring has a loop.
func (t *Tester) eval(wire int) bool {
	switch t.state[wire] {
	case done:
		return true
	case visiting:
		return false
	}

	node := t.Net.Nodes[wire]
	if node.Op == "" {
		t.state[wire] = done
		return true
	}

	t.state[wire] = visiting
	if !t.eval(node.Left) || !t.eval(node.Right) {
		return false
	}

	left, right := t.values[node.Left], t.values[node.Right]
	var out Batch
	for i := range out {
		switch node.Op {
		case OpAnd:
			out[i] = left[i] & right[i]
		case OpOr:
			out[i] = left[i] | right[i]
		case OpXor:
			out[i] = left[i] ^ right[i]
		}
	}
	t.values[wire] = out
	t.state[wire] = done

	return true
}

// wrongBits lists the z positions that differ from the goal. ok is false on a loop.
func (t *Tester) wrongBits() (wrong []int, ok bool) {
	for i := range t.state {
		t.state[i] = unvisited
	}

	for pos, wire := range t.Net.ZBits {
		if !t.eval(wire) {
			return nil, false
		}
		if t.values[wire] != t.Expected[pos] {
			wrong = append(wrong, pos)
		}
	}

	return wrong, true
}

func (t *Tester) swap(s Swap) {
	nodes := t.Net.Nodes
	nodes[s.A], nodes[s.B] = nodes[s.B], nodes[s.A]
}

// candidates lists swaps that fix at least one wrong bit, best first.
// One gate of each swap must lie in the cone of the lowest wrong bit.
func (t *Tester) candidates(used []bool, wrong []int) []Candidate {
	cone := t.Net.cone(t.Net.ZBits[wrong[0]])
	inCone := make([]bool, len(t.Net.Nodes))
	for _, wire := range cone {
		inCone[wire] = true
	}

	var candidates []Candidate
	for _, a := range cone {
		if used[a] {
			continue
		}
		for b, node := range t.Net.Nodes {
			if b == a || used[b] || node.Op == "" || (inCone[b] && b < a) {
				continue
			}

			swap := Swap{a, b}
			t.swap(swap)
			now, ok := t.wrongBits()
			t.swap(swap)

			if ok && len(now) < len(wrong) {
				candidates = append(candidates, Candidate{swap, len(now)})
			}
		}
	}

	sort.Slice(candidates, func(i, j int) bool {
		return candidates[i].Wrong < candidates[j].Wrong
	})

	return candidates
}

func (t *Tester) search(used []bool, swaps []Swap) ([]Swap, bool) {
	wrong, ok := t.wrongBits()
	if !ok {
		return nil, false
	}
	if len(wrong) == 0 {
		return swaps, true
	}
	if len(swaps) == maxSwaps {
		return nil, false
	}

	for _, candidate := range t.candidates(used, wrong) {
		t.swap(candidate.Swap)
		used[candidate.A], used[candidate.B] = true, true

		if found, ok := t.search(used, append(swaps, candidate.Swap)); ok {
			return found, true
		}

		used[candidate.A], used[candidate.B] = false, false
		t.swap(candidate.Swap)
	}

	return nil, false
}
