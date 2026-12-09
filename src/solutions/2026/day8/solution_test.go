package day8

import (
	"fmt"
	"testing"
)

type caseStep struct {
	in  string
	n   int
	out string
}

func TestStep(t *testing.T) {
	cases := []caseStep{
		{"abc", 1, "abca"},
		{"abcd", 2, "abcdcb"},
		{"abcdefghi", 3, "abcdefghiedc"},
	}

	for _, cs := range cases {
		t.Run(fmt.Sprintf("step_%v_%v", cs.in, cs.n), func(tt *testing.T) {
			act := step(cs.in, cs.n)
			if act != cs.out {
				tt.Fatalf("expected %q, got %q instead", cs.out, act)
			}
		})
	}
}
