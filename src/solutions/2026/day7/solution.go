package day7

import (
	"errors"
	"fmt"
	"math"
	"regexp"

	L "github.com/wthys/goaoc/location"
	"github.com/wthys/goaoc/solver"
	"github.com/wthys/goaoc/util"
	"gonum.org/v1/gonum/mat"
)

type solution struct{}

func init() {
	solver.Register(solution{})
}

func (s solution) Year() string {
	return "2026"
}

func (s solution) Day() string {
	return "7"
}

func (s solution) Part1(input []string, opts solver.Options) (string, error) {
	instrs := readInput(input)
	desc := fromInstructions(instrs, opts)

	shovel, err := desc.Resolve("SHOVEL")
	if err != nil {
		return solver.Error(err)
	}
	return solver.Solved(shovel)
}

func (s solution) Part2(input []string, opts solver.Options) (string, error) {
	instrs := readInput(input)

	pos, err := solveLinear(instrs, "X")
	if err != nil {
		return solver.Error(err)
	}
	return solver.Solved(pos)
}

type (
	description struct {
		instr map[string]instruction
		cache map[string]L.Location
		opts  solver.Options
	}

	instructions []instruction

	instruction interface {
		Name() string
		Resolve(description) (L.Location, error)
	}

	IsAt struct {
		name string
		pos  L.Location
	}

	IsFrom struct {
		name   string
		ref    string
		offset L.Location
	}

	IsBetween struct {
		name string
		a    string
		b    string
	}
)

func NewDesc(instr map[string]instruction) description {
	return description{
		instr,
		map[string]L.Location{},
		solver.DefaultOptions(),
	}
}

func (desc description) WithOpts(opts solver.Options) description {
	desc.opts = opts
	return desc
}

func (desc description) Resolve(ref string) (L.Location, error) {
	if pos, ok := desc.cache[ref]; ok {
		desc.opts.Debugf("[%v] cached = %v\n", ref, pos)
		return pos, nil
	}

	instr, ok := desc.instr[ref]
	if !ok {
		desc.opts.Debugf("[%v] no instr\n", ref)
		return L.New(-1, -1), fmt.Errorf("%q is unknown", ref)
	}

	tgt, err := instr.Resolve(desc)
	if err != nil {
		desc.opts.Debugf("[%v] could not resolve: %v\n", ref, err)
		return L.New(0, 0), err
	}

	desc.cache[ref] = tgt
	desc.opts.Debugf("[%v] is at %v\n", ref, tgt)
	return tgt, nil
}

func fromInstructions(instrs instructions, opts solver.Options) description {
	desc := map[string]instruction{}

	for _, instr := range instrs {
		desc[instr.Name()] = instr
	}

	return NewDesc(desc).WithOpts(opts)
}

func (in IsAt) Resolve(_ description) (L.Location, error) {
	return in.pos, nil
}

func (in IsAt) String() string {
	return fmt.Sprintf("%q is at %v", in.name, in.pos)
}

func (in IsAt) Name() string {
	return in.name
}

func (in IsFrom) Resolve(desc description) (L.Location, error) {
	refpos, err := desc.Resolve(in.ref)
	if err != nil {
		return L.New(0, 0), err
	}

	return refpos.Add(in.offset), nil
}

func (in IsFrom) String() string {
	return fmt.Sprintf("%q is %v from %q", in.name, in.offset, in.ref)
}

func (in IsFrom) Name() string {
	return in.name
}

func (in IsBetween) Resolve(desc description) (L.Location, error) {
	apos, aerr := desc.Resolve(in.a)
	if aerr != nil {
		return L.New(0, 0), aerr
	}

	bpos, berr := desc.Resolve(in.b)
	if berr != nil {
		return L.New(0, 0), berr
	}

	return apos.Midpoint(bpos), nil
}

func (in IsBetween) String() string {
	return fmt.Sprintf("%q is between %q and %q", in.name, in.a, in.b)
}

func (in IsBetween) Name() string {
	return in.name
}

var (
	re_at   = regexp.MustCompile(`^(.+) is at (.+)$`)
	re_from = regexp.MustCompile(`^(.+) is (.+) from (.+)$`)
	re_betw = regexp.MustCompile(`^(.+) is between (.+) and (.+)$`)
)

func readInput(input []string) instructions {
	instrs := instructions{}

	for _, line := range input {
		if len(line) == 0 {
			continue
		}

		mat := re_at.FindStringSubmatch(line)
		if len(mat) > 0 {
			name := mat[1]
			coords := util.ExtractInts(mat[2])
			instr := IsAt{name, L.New(coords[0], coords[1])}
			instrs = append(instrs, instr)
			continue
		}

		mfrom := re_from.FindStringSubmatch(line)
		if len(mfrom) > 0 {
			name := mfrom[1]
			coords := util.ExtractInts(mfrom[2])
			ref := mfrom[3]
			instr := IsFrom{name, ref, L.New(coords[0], coords[1])}

			instrs = append(instrs, instr)
			continue
		}

		mbetw := re_betw.FindStringSubmatch(line)
		if len(mbetw) > 0 {
			name := mbetw[1]
			a := mbetw[2]
			b := mbetw[3]
			instr := IsBetween{name, a, b}

			instrs = append(instrs, instr)
			continue
		}

		panic(fmt.Errorf("could not parse %q", line))
	}

	return instrs
}

type row struct {
	c    map[string]int64
	x, y int64
}

func solveLinear(instrs []instruction, target string) (L.Location, error) {
	// 1. one equation per instruction
	var rows []row
	for _, in := range instrs {
		switch i := in.(type) {
		case IsAt:
			rows = append(rows, row{map[string]int64{i.name: 1}, int64(i.pos.X), int64(i.pos.Y)})
		case IsFrom:
			r := row{c: map[string]int64{}, x: int64(i.offset.X), y: int64(i.offset.Y)}
			r.c[i.name] += 1
			r.c[i.ref] -= 1
			rows = append(rows, r)
		case IsBetween:
			r := row{c: map[string]int64{}}
			r.c[i.name] += 2
			r.c[i.a] -= 1
			r.c[i.b] -= 1
			rows = append(rows, r)
		}
	}

	// 2. column index per label
	idx := map[string]int{}
	for _, r := range rows {
		for l := range r.c {
			if _, ok := idx[l]; !ok {
				idx[l] = len(idx)
			}
		}
	}
	n := len(idx)

	t, ok := idx[target]
	if !ok {
		return L.Location{}, fmt.Errorf("%s is never mentioned", target)
	}

	// 3. build A*X = B (column 0 of B is x, column 1 is y)
	a := mat.NewDense(len(rows), n, nil)
	b := mat.NewDense(len(rows), 2, nil)
	for ri, r := range rows {
		for l, v := range r.c {
			a.Set(ri, idx[l], float64(v))
		}
		b.Set(ri, 0, float64(r.x))
		b.Set(ri, 1, float64(r.y))
	}

	// 4. solve
	var sol mat.Dense
	if err := sol.Solve(a, b); err != nil {
		if _, ok := errors.AsType[mat.Condition](err); !ok {
			return L.Location{}, err
		}
		// Condition error: singular or near-singular, continue anyway
	}

	return L.New(
		int(math.Round(sol.At(t, 0))),
		int(math.Round(sol.At(t, 1))),
	), nil
}
