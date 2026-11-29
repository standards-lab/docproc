//go:build linux

package adapter_test

import (
	"bytes"
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/standards-lab/docproc/dispatch"
	"github.com/standards-lab/docproc/document"
	"github.com/standards-lab/docproc/internal/tooltest"
	"github.com/standards-lab/docproc/route"
	"github.com/standards-lab/docproc/stages/internal/adapter"
	"github.com/standards-lab/docproc/stages/internal/stagestest"
	"github.com/standards-lab/docproc/tool"
)

func newDispatcher(t *testing.T, stages dispatch.Stages, index dispatch.Index) *dispatch.Dispatcher {
	t.Helper()
	d, err := dispatch.New(dispatch.Config{Content: dispatch.NewMemoryContent(), Puts: 2, Stages: stages, Index: index, Dir: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func standinPreparer(t *testing.T, s stagestest.GSSettings) *document.Preparer {
	t.Helper()
	spec := document.GhostscriptSpec()
	spec.Program = tooltest.Link(t, t.TempDir(), "gs", s)
	gs, err := tool.NewExec(t.Context(), spec)
	if err != nil {
		t.Fatal(err)
	}
	g, err := document.NewGhostscript(document.Config{Ghostscript: gs})
	if err != nil {
		t.Fatal(err)
	}
	textSpec := document.PDFToTextSpec()
	textSpec.Program = tooltest.Link(t, t.TempDir(), "pdftotext", stagestest.PDFToTextSettings{Empty: s.Empty})
	pdftotext, err := tool.NewExec(t.Context(), textSpec)
	if err != nil {
		t.Fatal(err)
	}
	text, err := document.NewTextReader(document.Config{PDFToText: pdftotext})
	if err != nil {
		t.Fatal(err)
	}
	return document.NewPreparer(document.Config{Renderer: g, Text: text})
}

func testDocumentStage(t *testing.T, prep *document.Preparer) *adapter.DocumentStage {
	t.Helper()
	return adapter.NewDocumentStage(adapter.DocumentConfig{
		Preparer: prep, QPDF: &fakeQPDF{}, PDFDetach: &fakeDetach{}, PDFInfo: &fakeInfo{}, Version: "gs 10.08.0",
		Request: document.ImagesRequest{Text: true, Concurrency: 1},
	})
}

func TestDocumentStage(t *testing.T) {
	pdf := stagestest.Input(t, "three.pdf", "%PDF-1.7\n%%EOF\n")
	d := newDispatcher(t, dispatch.Stages{route.Document: testDocumentStage(t, standinPreparer(t, stagestest.GSSettings{Pages: 3, Empty: 2}))}, dispatch.NewMemoryIndex(0))
	events := stagestest.DispatchAll(t, d, pdf, func(ev *dispatch.Event) {
		if o := ev.Output; o != nil && o.Kind == dispatch.ImageOutput {
			b, err := os.ReadFile(o.Path)
			if err != nil || !bytes.HasPrefix(b, []byte(route.PNGSignature)) {
				t.Errorf("%s: %v, %d bytes", o.Name, err, len(b))
			}
		}
	})
	wantSteps(t, events, []step{{"three.pdf", 0, dispatch.Prepared}})
	var got []string
	for _, o := range events[0].Outputs {
		got = append(got, fmt.Sprintf("%s %s %s/%s %s %q", o.Kind, o.Name, o.Meta[dispatch.MetaPage], o.Meta[dispatch.MetaCount], o.Meta[dispatch.MetaDPI], o.Value))
	}
	want := []string{
		`text page 1 1/3  "page 1"`, `image page 1 1/3 150 ""`,
		`image page 2 2/3 150 ""`,
		`text page 3 3/3  "page 3"`, `image page 3 3/3 150 ""`,
	}
	if !slices.Equal(got, want) {
		t.Errorf("outputs:\n got %q\nwant %q", got, want)
	}

	d = newDispatcher(t, dispatch.Stages{route.Document: testDocumentStage(t, standinPreparer(t, stagestest.GSSettings{Pages: 3, Fail: 2}))}, dispatch.NewMemoryIndex(0))
	var warnings []dispatch.Warning
	ev := stagestest.DispatchAll(t, d, pdf, func(ev *dispatch.Event) {
		if ev.Warning != nil {
			warnings = append(warnings, *ev.Warning)
		}
	})[0]
	if ev.Outcome != dispatch.Prepared || len(ev.Outputs) != 4 {
		t.Errorf("a failing page: %s, %q, %d outputs", ev.Outcome, ev.Reason, len(ev.Outputs))
	}
	if len(warnings) != 1 || warnings[0].Tool != "gs" || warnings[0].Where != "page 2" || !strings.Contains(warnings[0].What, "told to fail") {
		t.Errorf("a failing page's warnings: %+v", warnings)
	}
}

func TestStagesPanic(t *testing.T) {
	t.Parallel()
	for want, build := range map[string]func(){
		"stages: DocumentConfig.Preparer is nil": func() { adapter.NewDocumentStage(adapter.DocumentConfig{Version: "gs"}) },
		"stages: DocumentConfig.QPDF is nil": func() {
			adapter.NewDocumentStage(adapter.DocumentConfig{Preparer: &document.Preparer{}, Version: "gs"})
		},
		"stages: DocumentConfig.PDFDetach is nil": func() {
			adapter.NewDocumentStage(adapter.DocumentConfig{Preparer: &document.Preparer{}, QPDF: &fakeQPDF{}})
		},
		"stages: DocumentConfig.PDFInfo is nil": func() {
			adapter.NewDocumentStage(adapter.DocumentConfig{Preparer: &document.Preparer{}, QPDF: &fakeQPDF{}, PDFDetach: &fakeDetach{}})
		},
		"stages: OfficeConfig.Converter is nil":  func() { adapter.NewOfficeStage(adapter.OfficeConfig{Version: "x"}) },
		"stages: PictureConfig.Converter is nil": func() { adapter.NewPictureStage(adapter.PictureConfig{Version: "x"}) },
		"stages: EmailConfig.Reader is nil":      func() { adapter.NewEmailStage(adapter.EmailConfig{Version: "x"}) },
		"stages: OneNoteConfig.Reader is nil":    func() { adapter.NewOneNoteStage(adapter.OneNoteConfig{Version: "x"}) },
		"stages: ArchiveConfig.SevenZip is nil":  func() { adapter.NewArchiveStage(adapter.ArchiveConfig{Version: "x"}) },
		"stages: AudioConfig.Splitter is nil":    func() { adapter.NewAudioStage(adapter.AudioConfig{Version: "x"}) },
		"stages: VideoConfig.Streamer is nil":    func() { adapter.NewVideoStage(adapter.VideoConfig{Version: "x"}) },
		"stages: archive stage: no version":      func() { adapter.NewArchiveStage(adapter.ArchiveConfig{SevenZip: &fakeSevenZip{}}) },
	} {
		wantPanic(t, want, build)
	}
}
