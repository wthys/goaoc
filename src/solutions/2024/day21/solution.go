package day21

import (
	"fmt"
	"strconv"
	"strings"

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
	return "21"
}

func (s solution) Part1(input []string, opts solver.Options) (string, error) {
	codes, err := readInput(input)
	if err != nil {
		return "", err
	}
	return strconv.Itoa(complexity(codes, 2)), nil
}

func (s solution) Part2(input []string, opts solver.Options) (string, error) {
	codes, err := readInput(input)
	if err != nil {
		return "", err
	}
	return strconv.Itoa(complexity(codes, 25)), nil
}

type code struct {
	text  string
	value int
}

type memoKey struct {
	seq   string
	depth int
}

type keypad struct {
	keys map[rune]L.Location
	gap  L.Location
	memo map[memoKey]int
}

// x = column, y = row (y grows downward)
func newNumpad() *keypad {
	return &keypad{
		keys: map[rune]L.Location{
			'7': L.New(0, 0), '8': L.New(1, 0), '9': L.New(2, 0),
			'4': L.New(0, 1), '5': L.New(1, 1), '6': L.New(2, 1),
			'1': L.New(0, 2), '2': L.New(1, 2), '3': L.New(2, 2),
			'0': L.New(1, 3), 'A': L.New(2, 3),
		},
		gap:  L.New(0, 3),
		memo: map[memoKey]int{},
	}
}

func newDirpad() *keypad {
	return &keypad{
		keys: map[rune]L.Location{
			'^': L.New(1, 0), 'A': L.New(2, 0),
			'<': L.New(0, 1), 'v': L.New(1, 1), '>': L.New(2, 1),
		},
		gap:  L.New(0, 0),
		memo: map[memoKey]int{},
	}
}

// paths returns the candidate shortest move sequences (ending in 'A') from one
// key to another: horizontal-first and vertical-first, skipping any whose
// corner is the gap.
func (k *keypad) paths(from, to rune) []string {
	a, b := k.keys[from], k.keys[to]
	dx, dy := b.X-a.X, b.Y-a.Y
	horiz := strings.Repeat(">", max(dx, 0)) + strings.Repeat("<", max(-dx, 0))
	vert := strings.Repeat("v", max(dy, 0)) + strings.Repeat("^", max(-dy, 0))

	var res []string
	if a.Add(L.New(dx, 0)) != k.gap {
		res = append(res, horiz+vert+"A")
	}
	if horiz != "" && vert != "" && a.Add(L.New(0, dy)) != k.gap {
		res = append(res, vert+horiz+"A")
	}
	return res
}

// length is the number of presses you make so that seq gets typed on pad,
// with depth directional keypads (operated by robots) between pad and you.
func length(seq string, pad, dirpad *keypad, depth int) int {
	key := memoKey{seq, depth}
	if v, ok := pad.memo[key]; ok {
		return v
	}
	total, cur := 0, 'A'
	for _, ch := range seq {
		best := -1
		for _, p := range pad.paths(cur, ch) {
			var c int
			if depth == 0 {
				c = len(p)
			} else {
				c = length(p, dirpad, dirpad, depth-1)
			}
			if best < 0 || c < best {
				best = c
			}
		}
		total += best
		cur = ch
	}
	pad.memo[key] = total
	return total
}

func readInput(input []string) ([]code, error) {
	var codes []code
	for _, line := range input {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		n, err := strconv.Atoi(strings.TrimSuffix(line, "A"))
		if err != nil {
			return nil, fmt.Errorf("bad code %q: %w", line, err)
		}
		codes = append(codes, code{text: line, value: n})
	}
	return codes, nil
}

func complexity(codes []code, depth int) int {
	numpad, dirpad := newNumpad(), newDirpad()
	sum := 0
	for _, c := range codes {
		sum += c.value * length(c.text, numpad, dirpad, depth)
	}
	return sum
}
