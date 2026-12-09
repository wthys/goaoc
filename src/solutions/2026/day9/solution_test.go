package day9

import (
	"fmt"
	"testing"

	L "github.com/wthys/goaoc/location"
)

type caseCost struct {
	con int
	pos L.Location
	exp int
}

func TestCost(x *testing.T) {
	tl := L.New(0, 0)
	rr := L.New(1, 0)
	bb := L.New(0, 1)
	cases := []caseCost{
		{UP + DOWN, tl, 2},
		{LEFT + RIGHT, tl, 3},
		{RIGHT + DOWN, tl, 5},
		{LEFT + DOWN, tl, 7},
		{RIGHT + UP, tl, 11},
		{LEFT + UP, tl, 13},

		{UP + DOWN, rr, 2002},
		{LEFT + RIGHT, rr, 3003},
		{RIGHT + DOWN, rr, 5005},
		{LEFT + DOWN, rr, 7007},
		{RIGHT + UP, rr, 11011},
		{LEFT + UP, rr, 13013},

		{UP + DOWN, bb, 4},
		{LEFT + RIGHT, bb, 6},
		{RIGHT + DOWN, bb, 10},
		{LEFT + DOWN, bb, 14},
		{RIGHT + UP, bb, 22},
		{LEFT + UP, bb, 26},
	}

	for _, cs := range cases {
		x.Run(fmt.Sprintf("cost_%v_%v", cs.con, cs.pos), func(t *testing.T) {
			act := cost(cs.pos, cs.con)
			if act != cs.exp {
				t.Fatalf("expected %v but got %v", cs.exp, act)
			}
		})
	}
}
