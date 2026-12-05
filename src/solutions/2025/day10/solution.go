package day10

import (
	"fmt"
	"math"
	"math/bits"
	"regexp"
	"slices"
	"strings"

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
	return "10"
}

func (s solution) Part1(input []string, opts solver.Options) (string, error) {
	machines, err := readInput(input)
	if err != nil {
		return solver.Error(err)
	}

	totalpresses := 0
	for _, machine := range machines {
		presses, err := machine.MinPresses()
		if err != nil {
			return solver.Error(err)
		}
		opts.Debugf("%v\npresses : %v\n", machine, presses)
		totalpresses += presses
	}

	return solver.Solved(totalpresses)
}

func (s solution) Part2(input []string, opts solver.Options) (string, error) {
	machines, err := readInput(input)
	if err != nil {
		return solver.Error(err)
	}

	totalpresses := 0
	for _, machine := range machines {
		presses, err := machine.MinJoltPresses()
		if err != nil {
			return solver.Error(err)
		}
		opts.Debugf("%v\npresses : %v\n", machine, presses)
		totalpresses += presses
	}

	return solver.Solved(totalpresses)
}

type (
	Machine struct {
		Indicators Indicators
		Buttons    []Button
		Joltages   []int
	}
	Machines []Machine

	Indicators string

	Button []int
)

func IndicatorsOff(n int) Indicators {
	return Indicators(strings.Repeat(".", n))
}

func IndicatorsB(onoffs ...bool) Indicators {
	bldr := strings.Builder{}
	for _, onoff := range onoffs {
		if onoff {
			fmt.Fprint(&bldr, "#")
		} else {
			fmt.Fprint(&bldr, ".")
		}
	}
	return Indicators(bldr.String())
}

var (
	re_machine = regexp.MustCompile(`\[([^\]]+)\]\ (\([^)]+\)(\ \([^)]+\))*)\ \{([^\}]+)\}`)
	re_button  = regexp.MustCompile(`\([^)]+\)`)
)

func readInput(input []string) (Machines, error) {
	machines := Machines{}

	for lno, line := range input {
		nums := re_machine.FindStringSubmatch(line)
		if nums == nil {
			continue
		}

		indicators := extractIndicators(nums[1])
		buttons := extractButtons(nums[2])
		joltages := extractJoltages(nums[4])

		if len(indicators) == 0 {
			return Machines{}, fmt.Errorf("#%v : no indicators found", lno)
		}

		if len(buttons) == 0 {
			return Machines{}, fmt.Errorf("#%v : no buttons found", lno)
		}

		if len(joltages) == 0 {
			return Machines{}, fmt.Errorf("#%v : no joltages found", lno)
		}

		machines = append(machines, Machine{indicators, buttons, joltages})
	}

	if len(machines) == 0 {
		return Machines{}, fmt.Errorf("no machines found")
	}

	return machines, nil
}

func extractIndicators(in string) Indicators {
	indicators := []bool{}
	for _, r := range in {
		indicators = append(indicators, string(r) == "#")
	}
	return IndicatorsB(indicators...)
}

func extractButtons(in string) []Button {
	buttons := []Button{}

	buts := re_button.FindAllString(in, -1)
	for _, but := range buts {
		buttons = append(buttons, Button(util.ExtractInts(but)))
	}

	return buttons
}

func extractJoltages(in string) []int {
	return util.ExtractInts(in)
}

func (ind Indicators) Mask() uint {
	var mask uint
	for i, r := range ind {
		if r == '#' {
			mask |= 1 << i
		}
	}
	return mask
}

func (m Machine) MinPresses() (int, error) {
	candidates := m.patterns()[m.Indicators.Mask()]
	if len(candidates) == 0 {
		return 0, fmt.Errorf("no combination of buttons reaches %v", m.Indicators)
	}
	best := candidates[0].presses
	for _, c := range candidates[1:] {
		best = min(best, c.presses)
	}
	return best, nil
}

const unreachable = math.MaxInt32

type pattern struct {
	effect  []int
	presses int
}

func parityMask(counters []int) uint {
	var mask uint
	for i, c := range counters {
		if c%2 == 1 {
			mask |= 1 << i
		}
	}
	return mask
}

// patterns groups every subset of buttons (each pressed once)
// by the parity of the counter increases it causes.
func (m Machine) patterns() map[uint][]pattern {
	result := map[uint][]pattern{}
	for subset := 0; subset < 1<<len(m.Buttons); subset++ {
		effect := make([]int, len(m.Joltages))
		for i, b := range m.Buttons {
			if subset>>i&1 == 1 {
				for _, idx := range b {
					effect[idx]++
				}
			}
		}
		p := parityMask(effect)
		result[p] = append(result[p], pattern{effect, bits.OnesCount(uint(subset))})
	}
	return result
}

// halved returns (goal - effect) / 2, or false if any counter would go negative.
func halved(goal, effect []int) ([]int, bool) {
	next := make([]int, len(goal))
	for i := range goal {
		d := goal[i] - effect[i]
		if d < 0 {
			return nil, false
		}
		next[i] = d / 2
	}
	return next, true
}

func (m Machine) MinJoltPresses() (int, error) {
	patterns := m.patterns()
	memo := map[string]int{}

	var solve func(goal []int) int
	solve = func(goal []int) int {
		if slices.Max(goal) == 0 {
			return 0
		}
		key := fmt.Sprint(goal)
		if v, ok := memo[key]; ok {
			return v
		}
		best := unreachable
		for _, p := range patterns[parityMask(goal)] {
			next, ok := halved(goal, p.effect)
			if !ok {
				continue
			}
			if sub := solve(next); sub != unreachable {
				best = min(best, p.presses+2*sub)
			}
		}
		memo[key] = best
		return best
	}

	best := solve(m.Joltages)
	if best == unreachable {
		return 0, fmt.Errorf("joltages %v cannot be reached", m.Joltages)
	}
	return best, nil
}
