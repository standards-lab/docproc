//go:build linux

package stages_test

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/standards-lab/docproc/dispatch"
	"github.com/standards-lab/docproc/internal/cli"
	"github.com/standards-lab/docproc/internal/tooltest"
	"github.com/standards-lab/docproc/route"
	"github.com/standards-lab/docproc/stages"
	"github.com/standards-lab/docproc/stages/internal/stagestest"
)

const oneSection = "\xe4\x52\x5c\x7b\x8c\xd8\xa7\x4d\xae\xb1\x53\x78\xd0\x29\x96\xd3\x00\x00\x00\x00\x00\x00\x00\x00"

const testMemory = tooltest.Memory

func onenoteOnly() []route.Route {
	return slices.DeleteFunc(stages.Routes(), func(r route.Route) bool { return r == route.OneNote })
}

func standinSet(t *testing.T, s stagestest.EnvelopeSettings, opts stages.Options) (stages.Set, string) {
	t.Helper()
	link := tooltest.Link(t, t.TempDir(), "docproc-onenote", s)
	lookup := func(program string) (string, error) {
		if program == "docproc-onenote" {
			return link, nil
		}
		return "", fmt.Errorf("%s isn't here", program)
	}
	set, err := stages.Build(t.Context(), lookup, opts)
	if err != nil {
		t.Fatal(err)
	}
	for _, tl := range set.Tools {
		if tl.Program == "docproc-onenote" && tl.Error != "" {
			t.Fatalf("the stand-in docproc-onenote was refused: %s", tl.Error)
		}
	}
	return set, link
}

func dispatchSet(t *testing.T, set stages.Set) (stagestest.Dispatched, bool) {
	t.Helper()
	index := dispatch.NewMemoryIndex(0)
	d, err := dispatch.New(dispatch.Config{
		Content: dispatch.NewMemoryContent(), Puts: 2, Stages: set.Stages, Inspect: set.Inspect, Index: index, Dir: t.TempDir(),
	})
	if err != nil {
		t.Fatal(err)
	}
	events := stagestest.DispatchAll(t, d, stagestest.Input(t, "in.one", oneSection), nil)
	ev := events[len(events)-1]
	_, recorded, err := index.Lookup(t.Context(), dispatch.Key{SHA256: ev.Part.SHA256, Stage: ev.Stage})
	if err != nil {
		t.Fatal(err)
	}
	return ev, recorded
}

func TestClassification(t *testing.T) {
	t.Parallel()
	const notebook = `{"line":"notebook","schema":"2","input":"section","name":"S"}` + "\n"
	refused := func(reason string) stagestest.EnvelopeSettings {
		return stagestest.EnvelopeSettings{Stderr: "docproc-onenote: error: " + reason + "\n", Exit: 3}
	}
	for _, c := range []struct {
		name     string
		settings stagestest.EnvelopeSettings
		outcome  dispatch.Outcome
		recorded bool
		reason   string
	}{
		{"exit 3, refused", refused("not a OneNote section, notebook, or package"), dispatch.Failed, true, "refused"},
		{"exit 4, the tool's fault", stagestest.EnvelopeSettings{Stdout: notebook, Stderr: "docproc-onenote: error: internal\n", Exit: 4}, dispatch.Failed, true, "failed: internal"},
		{"SIGSEGV", stagestest.EnvelopeSettings{Stdout: notebook, Signal: "SEGV"}, dispatch.Failed, true, "killed by SIGSEGV under a 8 GiB memory bound"},
		{"SIGABRT", stagestest.EnvelopeSettings{Stdout: notebook, Signal: "ABRT"}, dispatch.Failed, true, "killed by SIGABRT under a 8 GiB memory bound"},
		{"SIGBUS", stagestest.EnvelopeSettings{Signal: "BUS"}, dispatch.Failed, true, "killed by SIGBUS under a 8 GiB memory bound"},
		{"SIGFPE", stagestest.EnvelopeSettings{Signal: "FPE"}, dispatch.Failed, true, "killed by SIGFPE under a 8 GiB memory bound"},
		{"SIGILL", stagestest.EnvelopeSettings{Signal: "ILL"}, dispatch.Failed, true, "killed by SIGILL under a 8 GiB memory bound"},
		{"its own time bound", stagestest.EnvelopeSettings{HoldMS: 60000}, dispatch.Failed, true, "timed out"},
		{"output that doesn't parse", stagestest.EnvelopeSettings{Stdout: notebook + `{"line":"page","id":` + "\n"}, dispatch.Failed, true, ""},
		{"exit 1, not written", stagestest.EnvelopeSettings{Stderr: "docproc-onenote: error: writing stdout: Broken pipe\n", Exit: 1}, dispatch.Failed, false, "not written"},
		{"exit 2, usage", stagestest.EnvelopeSettings{Stderr: "docproc-onenote: error: unknown option\n", Exit: 2}, dispatch.Failed, false, "usage"},
		{"SIGKILL docproc didn't send", stagestest.EnvelopeSettings{Stdout: notebook, Signal: "KILL"}, dispatch.Failed, false, "killed by SIGKILL"},
		{"SIGTERM docproc didn't send", stagestest.EnvelopeSettings{Signal: "TERM"}, dispatch.Failed, false, "killed by SIGTERM"},
		{"encrypted", refused("encrypted section (a password-protected section); remove its password in OneNote first"), dispatch.Encrypted, true, "encrypted"},
		{"read elsewhere", refused(cli.TableOfContents), dispatch.ReadElsewhere, true, cli.TableOfContents},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			set, _ := standinSet(t, c.settings, stages.Options{Exclude: onenoteOnly(), Memory: testMemory, Idle: 5 * time.Second})
			ev, recorded := dispatchSet(t, set)
			if ev.Outcome != c.outcome || recorded != c.recorded || !strings.Contains(ev.Reason, c.reason) {
				t.Errorf("%s, recorded %t, %q; want %s, recorded %t, %q in the reason", ev.Outcome, recorded, ev.Reason, c.outcome, c.recorded, c.reason)
			}
			if c.outcome == dispatch.Failed && errors.Is(ev.Err, dispatch.ErrRefused) != c.recorded {
				t.Errorf("err %v: ErrRefused %t, want %t", ev.Err, errors.Is(ev.Err, dispatch.ErrRefused), c.recorded)
			}
		})
	}
}

func TestClassificationNoBound(t *testing.T) {
	t.Parallel()
	set, link := standinSet(t, stagestest.EnvelopeSettings{Signal: "ABRT"}, stages.Options{Exclude: onenoteOnly()})
	ev, recorded := dispatchSet(t, set)
	if ev.Outcome != dispatch.Failed || !recorded || !strings.Contains(ev.Reason, "killed by SIGABRT") || strings.Contains(ev.Reason, "memory bound") {
		t.Errorf("%s, recorded %t, %q", ev.Outcome, recorded, ev.Reason)
	}
	if runs := tooltest.Runs(t, link); len(runs) != 2 || runs[1].Program != "docproc-onenote" {
		t.Errorf("runs %+v", runs)
	}
}

func TestBuildBounds(t *testing.T) {
	t.Parallel()
	hold := stagestest.EnvelopeSettings{HoldMS: 1500, Stdout: `{"line":"notebook","schema":"2","input":"section","name":"S"}` + "\n"}
	set, _ := standinSet(t, hold, stages.Options{Exclude: onenoteOnly(), Timeout: 200 * time.Millisecond})
	if ev, _ := dispatchSet(t, set); ev.Outcome != dispatch.Prepared {
		t.Errorf("a stream tool under a unit run's Timeout: %s, %q; want prepared", ev.Outcome, ev.Reason)
	}
	set, _ = standinSet(t, hold, stages.Options{Exclude: onenoteOnly(), Idle: 200 * time.Millisecond})
	if ev, recorded := dispatchSet(t, set); ev.Outcome != dispatch.Failed || !recorded || !strings.Contains(ev.Reason, "timed out") {
		t.Errorf("a stream tool under Idle: %s, recorded %t, %q; want failed, recorded, timed out", ev.Outcome, recorded, ev.Reason)
	}
	set, _ = standinSet(t, stagestest.EnvelopeSettings{Limit: true, Stdout: hold.Stdout}, stages.Options{Exclude: onenoteOnly(), Memory: testMemory})
	ev, _ := dispatchSet(t, set)
	if want := (dispatch.Warning{Tool: "docproc-onenote", Where: "limit", What: strconv.Itoa(testMemory)}); !slices.Contains(ev.Warnings, want) {
		t.Errorf("the bounded stand-in's warnings %+v, want its RLIMIT_AS the bound", ev.Warnings)
	}
}
