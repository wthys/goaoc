package day20

import (
	"fmt"

	S "github.com/wthys/goaoc/collections/set"
	L "github.com/wthys/goaoc/location"
	PF "github.com/wthys/goaoc/pathfinding"
	"github.com/wthys/goaoc/solver"
	"github.com/wthys/goaoc/util"
)

type solution struct{}

func init() {
	solver.Register(solution{})
}

func (s solution) Year() string {
	return "2024"
}

func (s solution) Day() string {
	return "20"
}

func (s solution) Part1(input []string, opts solver.Options) (string, error) {
	start, end, locations, err := parseInput(input)
	if err != nil {
		return solver.Error(err)
	}

	step0 := Step{start}
	stepN := Step{end}
	neejberFn := func(step Step) []Step {
		return Neejbers(step, locations)
	}

	pf := PF.ConstructDijkstra(step0, neejberFn)

	baselinePath := append([]Step{step0}, pf.ShortestPathTo(stepN)...)
	baseline := pathLength(baselinePath)
	opts.Debugf("__ baseline = %v ps\n", baseline)

	pathLengths := map[int]int{}

	for idx, step := range baselinePath[:baseline] {
		opts.Debugf("__ checking step %v : %v (%v%%)\n", idx, step, 100*idx/(baseline+1))
		for cidx := baseline; cidx > idx; cidx-- {
			cheat := baselinePath[cidx]
			dist := cheat.Pos.Subtract(step.Pos).Manhattan()
			if dist <= 2 {
				length := idx + baseline - cidx - 1 + dist
				pathLengths[length] += 1
			}
		}
	}

	count := 0
	for length, n := range pathLengths {
		if baseline-length >= 100 {
			opts.Debugf("____ %v cheats save %v ps (%v ps)\n", n, baseline-length, length)
			count += n
		}
	}

	return solver.Solved(count)
}

func (s solution) Part2(input []string, opts solver.Options) (string, error) {
	start, end, locations, err := parseInput(input)
	if err != nil {
		return solver.Error(err)
	}

	step0 := Step{start}
	stepN := Step{end}
	neejberFn := func(step Step) []Step {
		return Neejbers(step, locations)
	}

	pf := PF.ConstructDijkstra(step0, neejberFn)

	baselinePath := append([]Step{step0}, pf.ShortestPathTo(stepN)...)
	baseline := pathLength(baselinePath)
	opts.Debugf("__ baseline = %v ps\n", baseline)

	pathLengths := map[int]int{}

	for idx, step := range baselinePath[:baseline] {
		opts.Debugf("__ checking step %v : %v (%v%%)\n", idx, step, 100*idx/(baseline+1))
		for cidx := baseline; cidx > idx; cidx-- {
			cheat := baselinePath[cidx]
			dist := cheat.Pos.Subtract(step.Pos).Manhattan()
			if dist <= 20 {
				length := idx + baseline - cidx - 1 + dist
				pathLengths[length] += 1
			}
		}
	}

	count := 0
	for length, n := range pathLengths {
		if baseline-length >= 100 {
			opts.Debugf("____ %v cheats save %v ps (%v ps)\n", n, baseline-length, length)
			count += n
		}
	}

	return solver.Solved(count)
}

type Step struct {
	Pos L.Location
}

func pathLength(steps []Step) int {
	total := 0
	util.PairWiseDo(steps, func(a, b Step) {
		total += b.Pos.Subtract(a.Pos).Manhattan()
	})
	return total
}

func (s Step) String() string {
	return fmt.Sprintf("%v", s.Pos)
}

func (s Step) Move(dir L.Location) Step {
	return Step{s.Pos.Add(dir)}
}

func Neejbers(step Step, validPositions *S.Set[L.Location]) []Step {
	neejbers := []Step{}

	for _, dir := range L.New(0, 0).OrthoNeejbers() {
		neejber := step.Move(dir)
		if validPositions.Has(neejber.Pos) {
			neejbers = append(neejbers, neejber)
		}
	}

	return neejbers
}

func parseInput(input []string) (L.Location, L.Location, *S.Set[L.Location], error) {
	start := L.New(-1, -1)
	end := L.New(-1, -1)
	path := S.NewFor(L.New(0, 0))

	for y, line := range input {
		for x, f := range line {
			pos := L.New(x, y)
			switch string(f) {
			case ".":
				path.Add(pos)
			case "S":
				start = pos
			case "E":
				end = pos
			}
		}
	}

	if start.X < 0 {
		return start, start, nil, fmt.Errorf("no start found")
	}

	if end.X < 0 {
		return end, end, nil, fmt.Errorf("no end found")
	}

	if path.Len() == 0 {
		return start, end, nil, fmt.Errorf("no path found")
	}

	return start, end, path.Union(S.New(start, end)), nil
}
