package day5

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/wthys/goaoc/collections/set"
	"github.com/wthys/goaoc/solver"
	"github.com/wthys/goaoc/util"
)

type solution struct{}

func init() {
	solver.Register(solution{})
}

func (s solution) Year() string {
	return "2026"
}

func (s solution) Day() string {
	return "5"
}

func (s solution) Part1(input []string, opts solver.Options) (string, error) {
	buttons := readInput(input)
	outcomes := set.NewFor(1)

	for _, b1 := range buttons {
		for _, b2 := range buttons {
			for _, b3 := range buttons {
				outcomes.Add(b3.Press(b2.Press(b1.Press(0))))
			}
		}
	}

	total := 0
	outcomes.ForEach(func(v int) {
		total += v
	})

	return solver.Solved(total)
}

type PATB map[int]*set.Set[int]

func (s solution) Part2(input []string, opts solver.Options) (string, error) {
	buttons := readInput(input)

	memo := PATB{}

	PressAllTheButtons(0, buttons, memo, opts)

	total := 0
	for out := range memo {
		total += out
	}

	return solver.Solved(total)
}

func PressAllTheButtons(in int, buttons []Button, memo PATB, opts solver.Options) {
	for idx, button := range buttons {
		s, _ := memo[in]
		if s == nil {
			s = set.NewFor(0)
			memo[in] = s
		}
		if s.Has(idx) {
			continue
		}

		opts.Debugf("checking %v -> %v", in, button)

		out, ok := Press(button, in)
		s.Add(idx)
		if ok && in != out {
			opts.Debugf(" -> %v\n", out)
			PressAllTheButtons(out, buttons, memo, opts)
		} else {
			opts.Debugf(": IRRELEVANT\n")
		}
	}
}

type (
	Button interface {
		Press(in int) int
		String() string
	}

	Appender struct {
		digit int
	}

	Octaller struct{}

	Multer struct {
		factor int
	}

	Divver struct {
		div int
	}

	Backspacer struct{}

	Replacer struct {
		from int
		to   int
	}
)

const LIMIT = 9999

func Press(button Button, in int) (int, bool) {
	out := button.Press(in)
	return out, out <= LIMIT
}
func (app Appender) Press(in int) int {
	return 10*in + app.digit
}

func (app Appender) String() string {
	return fmt.Sprintf("[%v]", app.digit)
}

func (_ Octaller) Press(in int) int {
	oct := fmt.Sprintf("%o", in)
	dec, _ := strconv.Atoi(oct)
	return dec
}

func (_ Octaller) String() string {
	return "[oct]"
}

func (mul Multer) Press(in int) int {
	return in * mul.factor
}

func (mul Multer) String() string {
	return fmt.Sprintf("[*%v]", mul.factor)
}

func (div Divver) Press(in int) int {
	return in / div.div
}

func (div Divver) String() string {
	return fmt.Sprintf("[/%v]", div.div)
}

func (_ Backspacer) Press(in int) int {
	return in / 10
}

func (_ Backspacer) String() string {
	return "[bksp]"
}

func (repl Replacer) Press(in int) int {
	str := fmt.Sprint(in)
	new := strings.ReplaceAll(str, fmt.Sprint(repl.from), fmt.Sprint(repl.to))
	dec, _ := strconv.Atoi(new)
	return dec
}

func (repl Replacer) String() string {
	return fmt.Sprintf("[%v->%v]", repl.from, repl.to)
}

var (
	re_button = regexp.MustCompile(`\[[^\]]+\]`)
	re_oper   = regexp.MustCompile(`^\[([*/])([0-9]+)]$`)
	re_unary  = regexp.MustCompile(`^\[(oct|bksp)]$`)
	re_repl   = regexp.MustCompile(`^\[([0-9]+)->([0-9]+)]$`)
)

func readInput(input []string) []Button {
	buttons := []Button{}

	defs := re_button.FindAllString(input[0], -1)
	for _, def := range defs {
		unary := re_unary.FindStringSubmatch(def)
		if unary != nil {
			un := unary[1]
			buttons = append(buttons, util.IIf[Button](un == "oct", Octaller{}, Backspacer{}))
			continue
		}

		oper := re_oper.FindStringSubmatch(def)
		if oper != nil {
			op := oper[1]
			ford, _ := strconv.Atoi(oper[2])
			buttons = append(buttons, util.IIf[Button](op == "*", Multer{ford}, Divver{ford}))
			continue
		}

		repl := re_repl.FindStringSubmatch(def)
		if repl != nil {
			from, _ := strconv.Atoi(repl[1])
			to, _ := strconv.Atoi(repl[2])
			buttons = append(buttons, Replacer{from, to})
			continue
		}

		nums := util.ExtractInts(def)
		if len(nums) > 0 {
			buttons = append(buttons, Appender{nums[0]})
		}
	}

	return buttons
}
