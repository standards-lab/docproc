package stagestest

import (
	"iter"
	"os"
	"path/filepath"
	"testing"

	"github.com/standards-lab/docproc/dispatch"
)

// Input writes content to a file named name in a temporary directory of t's and returns its path.
func Input(t *testing.T, name, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

// Dispatched is a part's final event, with the outputs and warnings that came before it.
type Dispatched struct {
	dispatch.Event
	Outputs  []dispatch.Output
	Warnings []dispatch.Warning
}

type gatherer struct {
	pending  map[string][]dispatch.Output
	warnings map[string][]dispatch.Warning
}

func (g *gatherer) add(t *testing.T, ev dispatch.Event) (Dispatched, bool) {
	t.Helper()
	if g.pending == nil {
		g.pending = map[string][]dispatch.Output{}
		g.warnings = map[string][]dispatch.Warning{}
	}
	if ev.Warning != nil {
		g.warnings[ev.Part.Path] = append(g.warnings[ev.Part.Path], *ev.Warning)
		return Dispatched{}, false
	}
	if ev.Output != nil {
		g.pending[ev.Part.Path] = append(g.pending[ev.Part.Path], *ev.Output)
		return Dispatched{}, false
	}
	outputs, warnings := g.pending[ev.Part.Path], g.warnings[ev.Part.Path]
	delete(g.pending, ev.Part.Path)
	delete(g.warnings, ev.Part.Path)
	if len(outputs) != ev.Outputs {
		t.Errorf("%s: its event counts %d outputs, after %d output events", ev.Part.Name, ev.Outputs, len(outputs))
	}
	return Dispatched{Event: ev, Outputs: outputs, Warnings: warnings}, true
}

// Collect gathers seq's events into each part's Dispatched, failing t on an error and calling each,
// when it isn't nil, on every event as it comes.
func Collect(t *testing.T, seq iter.Seq2[dispatch.Event, error], each func(*dispatch.Event)) []Dispatched {
	t.Helper()
	var g gatherer
	var events []Dispatched
	for ev, err := range seq {
		if err != nil {
			t.Fatal(err)
		}
		if each != nil {
			each(&ev)
		}
		if d, ok := g.add(t, ev); ok {
			events = append(events, d)
		}
	}
	return events
}

// DispatchAll dispatches path through d and returns its parts' Dispatched, as [Collect] does.
func DispatchAll(t *testing.T, d *dispatch.Dispatcher, path string, each func(*dispatch.Event)) []Dispatched {
	t.Helper()
	return Collect(t, d.Dispatch(t.Context(), dispatch.Input{Path: path}), each)
}
