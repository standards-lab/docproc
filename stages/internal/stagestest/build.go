package stagestest

import (
	"os/exec"
	"testing"

	"github.com/standards-lab/docproc/dispatch"
	"github.com/standards-lab/docproc/stages"
)

// BuiltSet builds the stages over the programs on PATH, failing t on an error or a route missing
// its tools.
func BuiltSet(t *testing.T, opts stages.Options) stages.Set {
	t.Helper()
	set, err := stages.Build(t.Context(), exec.LookPath, opts)
	if err != nil {
		t.Fatal(err)
	}
	for _, row := range set.Rows {
		if row.State == dispatch.Missing {
			t.Fatalf("route %s: %s", row.Route, row.Reason)
		}
	}
	return set
}
