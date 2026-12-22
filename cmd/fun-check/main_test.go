package main

import (
	"io"
	"strings"
	"testing"
)

// The exit code must agree with the printed lines, whatever the game does today.
func TestExitCodeFollowsResults(t *testing.T) {
	for _, args := range [][]string{
		nil,
		{"-enemy-hp", "40"},
		{"-enemy-hp", "40", "-input-delay", "3"},
	} {
		var out strings.Builder
		code := run(args, &out, io.Discard)
		passes := strings.Count(out.String(), "\npass ")
		misses := strings.Count(out.String(), "\nmiss ")
		if passes+misses != 2 || (code == 0) != (misses == 0) || code > 1 {
			t.Errorf("%v: exit %d with %d passes and %d misses:\n%s", args, code, passes, misses, &out)
		}
	}
}

func TestExitCodeOneForEachMiss(t *testing.T) {
	for _, c := range []struct{ args, miss string }{
		{"-enemy-hp 1", "miss  fight length"},
		{"-enemy-hp 40 -input-delay 3", "miss  press to response"},
	} {
		var out strings.Builder
		if code := run(strings.Fields(c.args), &out, io.Discard); code != 1 || !strings.Contains(out.String(), c.miss) {
			t.Errorf("%s: exit %d, want 1 and %q in:\n%s", c.args, code, c.miss, &out)
		}
	}
}

func TestExitCodeTwoForBadFlags(t *testing.T) {
	for _, args := range []string{"-input-delay -1", "-enemy-hp -1", "extra", "-nope"} {
		if code := run(strings.Fields(args), io.Discard, io.Discard); code != 2 {
			t.Errorf("%s: exit %d, want 2", args, code)
		}
	}
}
