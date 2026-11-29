//go:build linux && integration

package stages_test

import (
	"os/exec"
	"slices"
	"testing"

	"github.com/standards-lab/docproc/dispatch"
	"github.com/standards-lab/docproc/internal/tooltest"
	"github.com/standards-lab/docproc/route"
	"github.com/standards-lab/docproc/stages"
	"github.com/standards-lab/docproc/stages/internal/stagestest"
)

func TestLibreOfficeExec(t *testing.T) {
	soffice, err := exec.LookPath("soffice")
	if err != nil {
		t.Fatal(err)
	}
	lookup := func(program string) (string, error) {
		if program == "docker" {
			t.Errorf("looked up docker")
		}
		return exec.LookPath(program)
	}
	others := slices.DeleteFunc(stages.Routes(), func(r route.Route) bool { return r == route.Office })
	set, err := stages.Build(t.Context(), lookup, stages.Options{
		Exclude: others, LibreOfficeExec: true, Memory: 2 << 30, LibreOfficeMemory: 8 << 30,
	})
	if err != nil {
		t.Fatal(err)
	}
	row := set.Rows[slices.Index(stages.Routes(), route.Office)]
	if row.State != dispatch.Wired {
		t.Fatalf("office: %s, %q; want wired", row.State, row.Reason)
	}
	for _, tl := range set.Tools {
		if tl.Program == "soffice" && tl.From != soffice {
			t.Errorf("soffice from %q, want %q", tl.From, soffice)
		}
	}
	d, err := dispatch.New(dispatch.Config{
		Stages: set.Stages, Inspect: set.Inspect, Index: dispatch.NewMemoryIndex(0), Content: dispatch.NewMemoryContent(),
		Puts: 1, Dir: t.TempDir(),
	})
	if err != nil {
		t.Fatal(err)
	}
	path := tooltest.Testdata(t, "office", "rtf", "memo.rtf")
	for _, ev := range stagestest.DispatchAll(t, d, path, nil) {
		if ev.Part.Depth != 0 {
			continue
		}
		if ev.Outcome != dispatch.Prepared || len(ev.Outputs) == 0 {
			t.Errorf("memo.rtf: %s, %q, %d outputs; want it prepared", ev.Outcome, ev.Reason, len(ev.Outputs))
		}
	}
}
