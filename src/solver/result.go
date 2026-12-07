package solver

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"runtime/pprof"
	"time"

	"github.com/wthys/goaoc/util"
)

// Result contains the result of a Solver.
type Result struct {
	Name    string
	Part1   string
	Part2   string
	Elapsed []time.Duration
	warn    time.Duration
	unit    string
}

// String stringifies the Result as 'Name Part1 Part2 Elapsed[0] Elapsed[1]'
func (r Result) String() string {
	if r.Part1 == "" {
		r.Part1 = Unsolved
	}

	if r.Part2 == "" {
		r.Part2 = Unsolved
	}

	if r.Name == "" {
		r.Name = Unknown
	}

	if len(r.Elapsed) == 2 {
		if r.warn > time.Duration(0) {
			long := util.IIf(r.Elapsed[0] > r.warn || r.Elapsed[1] > r.warn, "!", " ")
			return fmt.Sprintf("%v%s\t%v\t%v\t%v\t%v", r.Name, long, r.Part1, r.Part2, durationStr(r.Elapsed[0], r.unit), durationStr(r.Elapsed[1], r.unit))
		} else {
			return fmt.Sprintf("%v\t%v\t%v\t%v\t%v", r.Name, r.Part1, r.Part2, durationStr(r.Elapsed[0], r.unit), durationStr(r.Elapsed[1], r.unit))
		}
	}

	return fmt.Sprintf("%v\t%v\t%v", r.Name, r.Part1, r.Part2)
}

func durationStr(dur time.Duration, unit string) string {
	switch unit {
	case "m":
		return fmt.Sprintf("%.3fm", dur.Minutes())
	case "s":
		return fmt.Sprintf("%.3fs", dur.Seconds())
	case "ms":
		return fmt.Sprintf("%.3fms", float64(dur.Nanoseconds())/1e6)
	case "us":
		return fmt.Sprintf("%.3fµs", float64(dur.Nanoseconds())/1e3)
	}
	return fmt.Sprintf("%v", dur)
}

// AddAnswers fills the Result with the answers from the Solver with the given input.
func (r *Result) AddAnswers(s Solver, input []string, ctx context.Context) error {
	elapsed, ok := ctx.Value("elapsed").(bool)
	if !ok {
		elapsed = false
	}

	warn, wok := ctx.Value("warning").(int)
	if !wok {
		warn = -1
	}

	profile, doprofile := ctx.Value("profile").(string)

	unit, uok := ctx.Value("unit").(string)
	if !uok {
		unit = "auto"
	}

	durations := []time.Duration{}

	debug, dok := ctx.Value("debug").(bool)
	opts := Options{dok && debug}

	var start time.Time

	if doprofile {
		f, err := os.Create(profile)
		if err != nil {
			log.Fatal(err)
		}
		pprof.StartCPUProfile(f)
		defer pprof.StopCPUProfile()
	}

	opts.Debugf("===== BEGIN DAY %v PART 1 =====\n", s.Day())
	if elapsed {
		start = time.Now()
	}
	part1, err := s.Part1(input, opts)
	if elapsed {
		durations = append(durations, time.Since(start))
	}
	opts.Debugf("===== END DAY %v PART 1 =====\n", s.Day())
	if err != nil && !errors.Is(err, ErrNotImplemented) {
		return fmt.Errorf("failed to solve Part1: %w", err)
	}

	opts.Debugf("===== BEGIN DAY %v PART 2 =====\n", s.Day())
	if elapsed {
		start = time.Now()
	}
	part2, err := s.Part2(input, opts)
	if elapsed {
		durations = append(durations, time.Since(start))
	}
	opts.Debugf("===== END DAY %v PART 2 =====\n", s.Day())
	if err != nil && !errors.Is(err, ErrNotImplemented) {
		return fmt.Errorf("failed to solve Part2: %w", err)
	}

	if !elapsed {
		durations = nil
		warn = -1
	}

	r.Part1 = part1
	r.Part2 = part2
	r.Elapsed = durations
	r.warn = time.Duration(warn) * time.Millisecond
	r.unit = unit

	return nil
}
