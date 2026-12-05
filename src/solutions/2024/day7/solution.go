package day7

import (
	"fmt"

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
	return "7"
}

func (s solution) Part1(input []string, opts solver.Options) (string, error) {
	calibrations, err := parseInput(input)
	if err != nil {
		return solver.Error(err)
	}
	return solver.Solved(sumSolvable(calibrations, false))
}

func (s solution) Part2(input []string, opts solver.Options) (string, error) {
	calibrations, err := parseInput(input)
	if err != nil {
		return solver.Error(err)
	}
	return solver.Solved(sumSolvable(calibrations, true))
}

func sumSolvable(calibrations Calibrations, concat bool) int {
	total := 0
	for _, c := range calibrations {
		if solvable(c.value, c.nums, 1, c.nums[0], concat) {
			total += c.value
		}
	}
	return total
}

func solvable(target int, nums []int, idx int, total int, concat bool) bool {
	if total > target {
		return false // prune: totals never decrease
	}
	if idx == len(nums) {
		return total == target
	}

	n := nums[idx]
	return solvable(target, nums, idx+1, total+n, concat) ||
		solvable(target, nums, idx+1, total*n, concat) ||
		(concat && solvable(target, nums, idx+1, concatenate(total, n), concat))
}

// concatenate(12, 345) == 12345, without string conversion
func concatenate(left, right int) int {
	pow := 10
	for pow <= right {
		pow *= 10
	}
	return left*pow + right
}

type Calibrations []Calibration

type Calibration struct {
	value int
	nums  []int
}

func parseInput(input []string) (Calibrations, error) {
	calibrations := Calibrations{}

	for no, line := range input {
		nums := util.ExtractInts(line)
		if len(nums) == 0 {
			continue
		}
		if len(nums) < 3 {
			return nil, fmt.Errorf("#%v : not enough values in %q", no, line)
		}

		calibrations = append(calibrations, Calibration{nums[0], nums[1:]})
	}

	if len(calibrations) == 0 {
		return nil, fmt.Errorf("no calibrations found")
	}

	return calibrations, nil
}
