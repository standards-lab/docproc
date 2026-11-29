package adapter_test

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"slices"
	"testing"

	"github.com/standards-lab/docproc/dispatch"
	"github.com/standards-lab/docproc/inspect"
	"github.com/standards-lab/docproc/stages/internal/stagestest"
)

type step struct {
	name    string
	depth   int
	outcome dispatch.Outcome
}

func (s step) String() string { return fmt.Sprintf("%s@%d:%s", s.name, s.depth, s.outcome) }

func steps(events []stagestest.Dispatched) []step {
	out := make([]step, 0, len(events))
	for _, ev := range events {
		out = append(out, step{ev.Part.Name, ev.Part.Depth, ev.Outcome})
	}
	return out
}

func wantSteps(t *testing.T, events []stagestest.Dispatched, want []step) {
	t.Helper()
	if got := steps(events); !slices.Equal(got, want) {
		t.Fatalf("events:\n got %v\nwant %v", got, want)
	}
}

func hasFlag(flags []inspect.Flag, c inspect.Check) bool {
	return slices.ContainsFunc(flags, func(f inspect.Flag) bool { return f.Check == c })
}

func byName(t *testing.T, events []stagestest.Dispatched, name string) stagestest.Dispatched {
	t.Helper()
	for _, ev := range events {
		if ev.Part.Name == name {
			return ev
		}
	}
	t.Fatalf("no event for %s", name)
	return stagestest.Dispatched{}
}

func outputNamed(t *testing.T, ev stagestest.Dispatched, kind dispatch.OutputKind, name string) dispatch.Output {
	t.Helper()
	for _, o := range ev.Outputs {
		if o.Kind == kind && o.Name == name {
			return o
		}
	}
	t.Fatalf("%s: no %s output named %q among %d", ev.Part.Name, kind, name, len(ev.Outputs))
	return dispatch.Output{}
}

func wheres(events []stagestest.Dispatched) []string {
	var out []string
	for _, ev := range events {
		if ev.Part.Depth > 0 {
			out = append(out, ev.Part.Where)
		}
	}
	return out
}

func sum(content string) string {
	s := sha256.Sum256([]byte(content))
	return hex.EncodeToString(s[:])
}
