//go:build linux

package settings_test

import (
	"errors"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/standards-lab/docproc/dispatch"
	"github.com/standards-lab/docproc/internal/tooltest"
	"github.com/standards-lab/docproc/route"
	"github.com/standards-lab/docproc/settings"
	"github.com/standards-lab/docproc/stages"
)

func build(t *testing.T, run settings.Run) stages.Set {
	t.Helper()
	links := map[string]string{}
	for _, program := range []string{"gs", "qpdf", "pdfdetach", "pdftotext", "pdfinfo"} {
		links[program] = tooltest.Link(t, t.TempDir(), program, nil)
	}
	lookup := func(program string) (string, error) {
		if link, ok := links[program]; ok {
			return link, nil
		}
		return "", errors.New("not here")
	}
	run.Stages.Exclude = slices.DeleteFunc(stages.Routes(), func(r route.Route) bool {
		return r == route.Document || r == route.Text
	})
	set, err := stages.Build(t.Context(), lookup, run.Stages)
	if err != nil {
		t.Fatal(err)
	}
	for _, tl := range set.Tools {
		if tl.Err != nil {
			t.Fatalf("%s: %v", tl.Program, tl.Err)
		}
	}
	return set
}

func documentIdentity(t *testing.T, set stages.Set) dispatch.Identity {
	t.Helper()
	row := set.Rows[slices.Index(stages.Routes(), route.Document)]
	if row.State != dispatch.Wired {
		t.Fatalf("document %s, %q; want it wired", row.State, row.Reason)
	}
	return row.Stage
}

func TestAssembledStages(t *testing.T) {
	base := map[string]any{"tool_memory": tooltest.Memory, "pdf_dpi": unset{}}
	run := assemble(t, base)
	set := build(t, run)
	if !reflect.DeepEqual(set.Inspect, run.Stages.Inspect) || set.Inspect.BombRatio != 1000 || set.Inspect.Entries != 100_000 {
		t.Errorf("the set's inspection options %+v, want the assembled %+v", set.Inspect, run.Stages.Inspect)
	}
	unsetDPI := documentIdentity(t, set)

	base["pdf_dpi"] = 300
	if id := documentIdentity(t, build(t, assemble(t, base))); id.Config == unsetDPI.Config {
		t.Errorf("pdf_dpi 300: the document stage's identity %s, the same as at the default DPI", id)
	}
	base["pdf_dpi"] = unset{}
	base["pdf_text"] = false
	if id := documentIdentity(t, build(t, assemble(t, base))); id.Config == unsetDPI.Config {
		t.Errorf("pdf_text false: the document stage's identity %s, the same as reading the text", id)
	}
}

func TestAssembledDispatch(t *testing.T) {
	const text = "a run's settings, assembled\n"
	for name, tc := range map[string]struct {
		maxBytes int
		want     dispatch.Outcome
	}{
		"under max_bytes": {len(text), dispatch.Prepared},
		"past max_bytes":  {len(text) - 1, dispatch.Limited},
	} {
		run := assemble(t, map[string]any{"tool_memory": tooltest.Memory, "max_bytes": tc.maxBytes, "output_writes": 2})
		set := build(t, run)
		d, err := dispatch.New(dispatch.Config{
			Stages:  set.Stages,
			Index:   dispatch.NewMemoryIndex(0),
			Content: dispatch.NewMemoryContent(),
			Dir:     t.TempDir(),
			Inspect: set.Inspect,
			Limits:  run.Limits,
			Release: run.Release,
			Puts:    run.OutputWrites,
		})
		if err != nil {
			t.Fatal(err)
		}
		var last dispatch.Event
		for ev, err := range d.Dispatch(t.Context(), dispatch.Input{Reader: strings.NewReader(text), Name: "settings.txt"}) {
			if err != nil {
				t.Fatal(err)
			}
			last = ev
		}
		if last.Outcome != tc.want {
			t.Errorf("%s: the input %s, %q; want %s", name, last.Outcome, last.Reason, tc.want)
		}
	}
}
