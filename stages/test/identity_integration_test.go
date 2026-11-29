//go:build linux && integration

package stages_test

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/standards-lab/docproc/audio"
	"github.com/standards-lab/docproc/dispatch"
	"github.com/standards-lab/docproc/document"
	"github.com/standards-lab/docproc/inspect"
	"github.com/standards-lab/docproc/media"
	"github.com/standards-lab/docproc/picture"
	"github.com/standards-lab/docproc/route"
	"github.com/standards-lab/docproc/stages"
	"github.com/standards-lab/docproc/stages/internal/adapter"
	"github.com/standards-lab/docproc/stages/internal/stagestest"
)

func TestBuiltIdentities(t *testing.T) {
	set := stagestest.BuiltSet(t, stages.Options{})
	lines := map[string]string{}
	for _, tl := range set.Tools {
		lines[tl.Program] = tl.Version
	}
	for r, needs := range adapter.Needs() {
		row := set.Rows[slices.IndexFunc(set.Rows, func(row dispatch.Row) bool { return row.Route == r })]
		var want []string
		for _, program := range needs {
			want = append(want, lines[program])
		}
		if len(want) > 0 && (row.Stage.Version != strings.Join(want, ", ") || row.Tools != row.Stage.Version) {
			t.Errorf("%s: version %q, tools %q; want %q", r, row.Stage.Version, row.Tools, strings.Join(want, ", "))
		}
		if row.Stage.Name == "" || len(row.Stage.Config) != 64 || set.Stages[r].Identity() != row.Stage {
			t.Errorf("%s: identity %v", r, row.Stage)
		}
	}
	bounded := stagestest.BuiltSet(t, stages.Options{Timeout: time.Hour, Idle: time.Hour, Concurrency: 3})
	changed := stagestest.BuiltSet(t, stages.Options{
		Document: document.ImagesRequest{DPI: 300}, Picture: picture.Request{Density: 300},
		Audio: audio.Request{Limit: 20 * time.Second}, Video: media.Request{MaxSide: 768},
		Inspect: inspect.Options{BombRatio: 100, BombSize: 1 << 20},
	})
	for i, row := range set.Rows {
		if bounded.Rows[i].Stage != row.Stage {
			t.Errorf("%s: a run bound changed the identity", row.Route)
		}
		switch row.Route {
		case route.Document, route.VisionConverted, route.Audio, route.Video, route.Archive:
			if changed.Rows[i].Stage.Config == row.Stage.Config {
				t.Errorf("%s: a request left the identity's config alone", row.Route)
			}
		}
	}
}
