//go:build linux

package stages_test

import (
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/standards-lab/docproc/audio"
	"github.com/standards-lab/docproc/dispatch"
	"github.com/standards-lab/docproc/document"
	"github.com/standards-lab/docproc/inspect"
	"github.com/standards-lab/docproc/internal/tooltest"
	"github.com/standards-lab/docproc/media"
	"github.com/standards-lab/docproc/picture"
	"github.com/standards-lab/docproc/route"
	"github.com/standards-lab/docproc/stages"
	"github.com/standards-lab/docproc/stages/internal/stagestest"
)

func TestParseRoutes(t *testing.T) {
	t.Parallel()
	known := stages.Routes()
	names := make([]string, 0, len(known))
	for _, r := range slices.Backward(known) {
		names = append(names, string(r))
	}
	got, err := stages.ParseRoutes(names)
	if err != nil {
		t.Fatal(err)
	}
	want := slices.Clone(known)
	slices.Reverse(want)
	if !slices.Equal(got, want) {
		t.Errorf("parsed %v, want %v", got, want)
	}
	_, err = stages.ParseRoutes([]string{string(known[0]), "telepathy"})
	if !errors.Is(err, stages.ErrRequest) || !strings.Contains(err.Error(), `"telepathy"`) {
		t.Errorf("an unknown route: %v, want ErrRequest naming it", err)
	}
}

func TestBuildRows(t *testing.T) {
	t.Parallel()
	var looked []string
	lookup := func(program string) (string, error) {
		looked = append(looked, program)
		return "", errors.New("not here")
	}
	opts := stages.Options{Exclude: []route.Route{route.Archive}, Inspect: inspect.Options{Entries: 10}}
	set, err := stages.Build(t.Context(), lookup, opts)
	if err != nil {
		t.Fatal(err)
	}
	if slices.Contains(looked, "7zz") || set.Inspect.Entries != 10 {
		t.Errorf("looked up %q; inspection %+v", looked, set.Inspect)
	}
	for _, row := range set.Rows {
		var want dispatch.State
		switch row.Route {
		case route.Text:
			want = dispatch.Wired
		case route.Archive:
			want = dispatch.Excluded
		default:
			want = dispatch.Missing
		}
		if row.State != want || (want == dispatch.Missing) != strings.Contains(row.Reason, "not found") {
			t.Errorf("%s: %s, %q; want %s", row.Route, row.State, row.Reason, want)
		}
		if _, wired := set.Stages[row.Route]; wired != (want == dispatch.Wired) {
			t.Errorf("%s: wired %t, row %s", row.Route, wired, row.State)
		}
	}
	for _, tl := range set.Tools {
		if tl.Err == nil || tl.Error != tl.Err.Error() || tl.Version != "" || tl.Minimum == "" {
			t.Errorf("tool %+v: want its error, its text, and its minimum", tl)
		}
	}
}

func TestBuildDocumentNeedsPDFToText(t *testing.T) {
	t.Parallel()
	others := slices.DeleteFunc(stages.Routes(), func(r route.Route) bool { return r == route.Document })
	for name, c := range map[string]struct {
		version string
		text    bool
		want    dispatch.State
		reason  string
	}{
		"present":                 {version: "26.10.0", text: true, want: dispatch.Wired},
		"absent":                  {text: true, want: dispatch.Missing, reason: "pdftotext: not found"},
		"absent, reading no text": {want: dispatch.Missing, reason: "pdftotext: not found"},
		"too old":                 {version: "21.12.0", text: true, want: dispatch.Missing, reason: "older than"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			links := map[string]string{
				"gs":        tooltest.Link(t, t.TempDir(), "gs", stagestest.GSSettings{}),
				"qpdf":      tooltest.Link(t, t.TempDir(), "qpdf", nil),
				"pdfdetach": tooltest.Link(t, t.TempDir(), "pdfdetach", nil),
				"pdfinfo":   tooltest.Link(t, t.TempDir(), "pdfinfo", stagestest.PDFInfoSettings{}),
			}
			if c.version != "" {
				links["pdftotext"] = tooltest.Link(t, t.TempDir(), "pdftotext", stagestest.PDFToTextSettings{Version: c.version})
			}
			lookup := func(program string) (string, error) {
				if link, ok := links[program]; ok {
					return link, nil
				}
				return "", errors.New("not here")
			}
			opts := stages.Options{Exclude: others, Document: document.ImagesRequest{Text: c.text}}
			set, err := stages.Build(t.Context(), lookup, opts)
			if err != nil {
				t.Fatal(err)
			}
			row := set.Rows[slices.Index(stages.Routes(), route.Document)]
			_, wired := set.Stages[route.Document]
			if row.State != c.want || wired != (c.want == dispatch.Wired) || !strings.Contains(row.Reason, c.reason) {
				t.Errorf("document %s, %q, wired %t; want %s with %q", row.State, row.Reason, wired, c.want, c.reason)
			}
			var programs []string
			for _, tl := range set.Tools {
				programs = append(programs, tl.Program)
				if tl.Program != "pdftotext" && tl.Err != nil {
					t.Errorf("%s: %v, want it built", tl.Program, tl.Err)
				}
			}
			if !slices.Equal(programs, []string{"gs", "qpdf", "pdfdetach", "pdftotext", "pdfinfo"}) {
				t.Errorf("tools %q, want the document stage's five", programs)
			}
		})
	}
}

func TestBuildShim(t *testing.T) {
	t.Parallel()
	onenoteOnly := slices.DeleteFunc(stages.Routes(), func(r route.Route) bool { return r == route.OneNote })
	for name, c := range map[string]struct {
		env  func(home string) []string
		want dispatch.State
	}{
		"under the fixed environment":  {func(string) []string { return nil }, dispatch.Missing},
		"given the host's HOME in Env": {func(home string) []string { return []string{"HOME=" + home} }, dispatch.Wired},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			home := t.TempDir()
			link := tooltest.Link(t, t.TempDir(), "docproc-onenote", stagestest.EnvelopeSettings{Home: home})
			lookup := func(program string) (string, error) {
				if program == "docproc-onenote" {
					return link, nil
				}
				return "", errors.New("not here")
			}
			set, err := stages.Build(t.Context(), lookup, stages.Options{Exclude: onenoteOnly, Env: c.env(home)})
			if err != nil {
				t.Fatal(err)
			}
			row := set.Rows[slices.Index(stages.Routes(), route.OneNote)]
			_, wired := set.Stages[route.OneNote]
			if row.State != c.want || wired != (c.want == dispatch.Wired) {
				t.Fatalf("onenote: %s, %q, wired %t; want %s", row.State, row.Reason, wired, c.want)
			}
			if got := tooltest.Runs(t, link); len(got) != 1 || !slices.Equal(got[0].Args, []string{"--version"}) {
				t.Errorf("runs %v, want the version command alone", got)
			}
			if c.want == dispatch.Wired {
				return
			}
			if !strings.Contains(row.Reason, "not trusted") {
				t.Errorf("onenote reason %q, want the shim's refusal", row.Reason)
			}
			for _, tl := range set.Tools {
				if tl.Program == "docproc-onenote" && (tl.Err == nil || !strings.Contains(tl.Error, "not trusted") || tl.Version != "") {
					t.Errorf("tool %+v: want the shim's refusal and no version", tl)
				}
			}
		})
	}
}

func TestBuildLibreOfficeExec(t *testing.T) {
	t.Parallel()
	soffice := []route.Route{route.Office, route.VisionConverted}
	others := slices.DeleteFunc(stages.Routes(), func(r route.Route) bool { return slices.Contains(soffice, r) })
	host := []string{"magick", "soffice", "rsvg-convert", "docproc-ooxml"}
	for name, c := range map[string]struct {
		opts   stages.Options
		looked []string
		want   dispatch.State
	}{
		"on the host": {opts: stages.Options{LibreOfficeExec: true}, looked: host, want: dispatch.Wired},
		"on the host under its own bound": {
			opts:   stages.Options{LibreOfficeExec: true, Memory: tooltest.Memory, LibreOfficeMemory: 2 * tooltest.Memory},
			looked: host, want: dispatch.Wired,
		},
		"in a container": {looked: []string{"magick", "docker", "rsvg-convert", "docproc-ooxml"}, want: dispatch.Missing},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			links := map[string]string{
				"magick": tooltest.Link(t, t.TempDir(), "magick",
					stagestest.PictureSettings{Formats: stagestest.PictureListing, Limit: c.opts.Memory}),
				"soffice":       tooltest.Link(t, t.TempDir(), "soffice", stagestest.SofficeSettings{Limit: c.opts.LibreOfficeMemory}),
				"rsvg-convert":  tooltest.Link(t, t.TempDir(), "rsvg-convert", stagestest.RsvgSettings{}),
				"docproc-ooxml": tooltest.Link(t, t.TempDir(), "docproc-ooxml", stagestest.EnvelopeSettings{}),
			}
			var looked []string
			lookup := func(program string) (string, error) {
				looked = append(looked, program)
				if link, ok := links[program]; ok {
					return link, nil
				}
				return "", errors.New("not here")
			}
			opts := c.opts
			opts.Exclude = others
			set, err := stages.Build(t.Context(), lookup, opts)
			if err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(looked, c.looked) {
				t.Errorf("looked up %q, want %q", looked, c.looked)
			}
			for _, r := range soffice {
				row := set.Rows[slices.Index(stages.Routes(), r)]
				_, wired := set.Stages[r]
				if row.State != c.want || wired != (c.want == dispatch.Wired) {
					t.Errorf("%s: %s, %q, wired %t; want %s", r, row.State, row.Reason, wired, c.want)
				}
				if c.want == dispatch.Missing && !strings.Contains(row.Reason, "soffice: docker not found") {
					t.Errorf("%s: reason %q, want docker not found", r, row.Reason)
				}
			}
			for _, tl := range set.Tools {
				if tl.Program != "soffice" {
					continue
				}
				if c.opts.LibreOfficeExec && (tl.From != links["soffice"] || tl.Err != nil || tl.Version == "") {
					t.Errorf("soffice %+v: want it built from %s", tl, links["soffice"])
				}
				if !c.opts.LibreOfficeExec && (tl.From != "" || tl.Err == nil) {
					t.Errorf("soffice %+v: want docker not found", tl)
				}
			}
		})
	}
}

func TestBuildNeedsRsvgConvert(t *testing.T) {
	t.Parallel()
	svg := []route.Route{route.Office, route.VisionConverted}
	others := slices.DeleteFunc(stages.Routes(), func(r route.Route) bool { return slices.Contains(svg, r) })
	for name, c := range map[string]struct {
		version string
		want    dispatch.State
		reason  string
	}{
		"present": {version: "2.60.0", want: dispatch.Wired},
		"absent":  {want: dispatch.Missing, reason: "rsvg-convert: not found"},
		"too old": {version: "2.56.4", want: dispatch.Missing, reason: "older than"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			links := map[string]string{
				"magick":        tooltest.Link(t, t.TempDir(), "magick", stagestest.PictureSettings{Formats: stagestest.PictureListing}),
				"soffice":       tooltest.Link(t, t.TempDir(), "soffice", stagestest.SofficeSettings{}),
				"docproc-ooxml": tooltest.Link(t, t.TempDir(), "docproc-ooxml", stagestest.EnvelopeSettings{}),
			}
			if c.version != "" {
				links["rsvg-convert"] = tooltest.Link(t, t.TempDir(), "rsvg-convert", stagestest.RsvgSettings{Version: c.version})
			}
			lookup := func(program string) (string, error) {
				if link, ok := links[program]; ok {
					return link, nil
				}
				return "", errors.New("not here")
			}
			set, err := stages.Build(t.Context(), lookup, stages.Options{Exclude: others, LibreOfficeExec: true})
			if err != nil {
				t.Fatal(err)
			}
			for _, r := range svg {
				row := set.Rows[slices.Index(stages.Routes(), r)]
				_, wired := set.Stages[r]
				if row.State != c.want || wired != (c.want == dispatch.Wired) || !strings.Contains(row.Reason, c.reason) {
					t.Errorf("%s: %s, %q, wired %t; want %s with %q", r, row.State, row.Reason, wired, c.want, c.reason)
				}
				if c.want == dispatch.Wired && !strings.HasSuffix(row.Tools, "rsvg-convert version "+c.version) {
					t.Errorf("%s: tools %q, want rsvg-convert's version line last", r, row.Tools)
				}
			}
			i := slices.IndexFunc(set.Tools, func(tl dispatch.Tool) bool { return tl.Program == "rsvg-convert" })
			if i < 0 {
				t.Fatalf("tools %+v, want rsvg-convert's row", set.Tools)
			}
			if tl := set.Tools[i]; tl.Minimum != picture.RsvgConvertMinimum || (tl.Err == nil) != (c.want == dispatch.Wired) {
				t.Errorf("rsvg-convert %+v: want minimum %s and an error only when missing", tl, picture.RsvgConvertMinimum)
			}
		})
	}
}

func TestLibreOfficeMemoryReason(t *testing.T) {
	t.Parallel()
	links := map[string]string{
		"magick":       tooltest.Link(t, t.TempDir(), "magick", stagestest.PictureSettings{Formats: stagestest.PictureListing}),
		"soffice":      tooltest.Link(t, t.TempDir(), "soffice", stagestest.SofficeSettings{Signal: "ABRT"}),
		"rsvg-convert": tooltest.Link(t, t.TempDir(), "rsvg-convert", stagestest.RsvgSettings{}),
	}
	lookup := func(program string) (string, error) {
		if link, ok := links[program]; ok {
			return link, nil
		}
		return "", errors.New("not here")
	}
	others := slices.DeleteFunc(stages.Routes(), func(r route.Route) bool { return r == route.VisionConverted })
	set, err := stages.Build(t.Context(), lookup, stages.Options{
		Exclude: others, LibreOfficeExec: true, Memory: tooltest.Memory, LibreOfficeMemory: 2 * tooltest.Memory,
	})
	if err != nil {
		t.Fatal(err)
	}
	d, err := dispatch.New(dispatch.Config{
		Stages: set.Stages, Inspect: set.Inspect, Index: dispatch.NewMemoryIndex(0), Content: dispatch.NewMemoryContent(),
		Puts: 1, Dir: t.TempDir(),
	})
	if err != nil {
		t.Fatal(err)
	}
	emf := make([]byte, 44)
	emf[0] = 1
	copy(emf[40:], " EMF")
	events := stagestest.DispatchAll(t, d, stagestest.Input(t, "diagram.emf", string(emf)), nil)
	want := "soffice: killed by SIGABRT under a 16 GiB memory bound"
	if len(events) != 1 || events[0].Outcome != dispatch.Failed || !strings.Contains(events[0].Reason, want) {
		t.Errorf("events %+v, want one failed with %q", events, want)
	}
}

func TestBuildRefuses(t *testing.T) {
	t.Parallel()
	lookup := func(program string) (string, error) {
		t.Errorf("looked up %s", program)
		return "", errors.New("not here")
	}
	for name, opts := range map[string]stages.Options{
		"a negative bomb ratio":      {Inspect: inspect.Options{BombRatio: -1, BombSize: 1}},
		"a negative timeout":         {Timeout: -time.Second},
		"a negative idle bound":      {Idle: -time.Second},
		"a negative memory bound":    {Memory: -1},
		"a negative soffice bound":   {LibreOfficeMemory: -1},
		"a negative concurrency":     {Concurrency: -1},
		"a negative DPI":             {Document: document.ImagesRequest{DPI: -1}},
		"a negative MaxPixels":       {Document: document.ImagesRequest{MaxPixels: -1}},
		"a negative PagesPerProcess": {Document: document.ImagesRequest{PagesPerProcess: -1}},
		"a metafile scale past 8":    {Picture: picture.Request{MetafileScale: picture.MaxMetafileScale + 1}},
		"a negative density":         {Picture: picture.Request{Density: -1}},
		"a negative magick limit":    {Magick: picture.Limits{Disk: -1}},
		"an audio overlap too long":  {Audio: audio.Request{Overlap: audio.DefaultWindowLimit / 2}},
		"a video negative limit":     {Video: media.Request{Limit: -time.Second}},
	} {
		if _, err := stages.Build(t.Context(), lookup, opts); !errors.Is(err, stages.ErrRequest) {
			t.Errorf("%s: %v, want ErrRequest", name, err)
		}
	}
}
