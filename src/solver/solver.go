package solver

import (
	"context"
	"errors"
	"fmt"
	"io"
)

const (
	Unknown    = "unknown"
	Unsolved   = "unsolved"
	Undefined  = "undefined"
	InProgress = "in progress"
)

var (
	ErrNotImplemented = errors.New("Not implemented")
)

type (
	Day int

	Options struct {
		debug bool
	}
)

// NotImplemented signifies the part is not implemented. To be used as a return value in Solver's Part1 and Part2.
func NotImplemented() (string, error) {
	return Unsolved, ErrNotImplemented
}

// Solved signifies the part has a result. To be used as a return value in Solver's Part1 and Part2.
func Solved[T any](value T) (string, error) {
	return fmt.Sprintf("%v", value), nil
}

// Error signifies the part has an error. To be used as a return value in Solver's Part1 and Part2
func Error(err error) (string, error) {
	return Unsolved, err
}

// DefaultOptions returns an Options object with debug disabled.
func DefaultOptions() Options {
	return Options{false}
}

// Debugf prints only if debug is enabled.
func (opts Options) Debugf(format string, values ...any) {
	if opts.debug {
		fmt.Printf(format, values...)
	}
}

// IfDebugDo only executes printer if debug is enabled.
func (opts Options) IfDebugDo(printer func(opts Options)) {
	if opts.debug {
		printer(opts)
	}
}

// IsDebug shows the debug state.
func (opts Options) IsDebug() bool {
	return opts.debug
}

// Solver is how solutions should be provided. It also signifies which year and day they are solving for.
type Solver interface {
	Part1(input []string, opts Options) (string, error)
	Part2(input []string, opts Options) (string, error)
	Day() string
	Year() string
}

var (
	solvers = make(map[string]map[string]Solver)
)

// Register registers a Solver
func Register(solver Solver) {
	if solver == nil {
		panic("puzzle: Register solver is nil")
	}

	day := solver.Day()
	year := solver.Year()

	ys, ok := solvers[year]
	if !ok {
		ys = make(map[string]Solver)
		solvers[year] = ys
	}

	if _, dup := ys[day]; dup {
		panic(fmt.Errorf("puzzle: Register called twice for solver [%s][%s]", year, day))
	}

	ys[day] = solver
}

// GetSolver tries to find the solver for the given year and day. When error is not nil, the Solver value must be ignored.
func GetSolver(year string, day string) (Solver, error) {
	if year == "" {
		return nil, errors.New("empty puzzle year")
	}

	if day == "" {
		return nil, errors.New("empty puzzle day")
	}

	ys, ok := solvers[year]
	if !ok {
		return nil, fmt.Errorf("%s:%s: %w", year, day, errors.New("unknown puzzle year"))
	}

	solver, exist := ys[day]
	if !exist {
		return nil, fmt.Errorf("%s:%s: %w", year, day, errors.New("unknown puzzle day"))
	}

	return solver, nil
}

// Solve runs the provide Solver after feeding it with the input.
func Solve(solver Solver, input io.Reader, ctx context.Context) (Result, error) {
	res := Result{
		Name:    fmt.Sprintf("%v/%v", solver.Year(), solver.Day()),
		Part1:   Unsolved,
		Part2:   Unsolved,
		Elapsed: nil,
	}

	lines, err := ReadLines(input)

	if err != nil {
		return Result{}, fmt.Errorf("failed to read: %w", err)
	}

	if err := res.AddAnswers(solver, lines, ctx); err != nil {
		return Result{}, fmt.Errorf("failed to add answers: %w", err)
	}

	return res, nil
}
