//go:build linux

package stagestest

import (
	"testing"

	"github.com/standards-lab/docproc/internal/tooltest"
	"github.com/standards-lab/docproc/office"
	"github.com/standards-lab/docproc/stages/internal/adapter"
	"github.com/standards-lab/docproc/tool"
)

// StandinOfficeStage returns an office stage over a stand-in docproc-ooxml with s and a stand-in
// picture stage.
func StandinOfficeStage(t *testing.T, s EnvelopeSettings) *adapter.OfficeStage {
	t.Helper()
	spec := office.OfficeSpec()
	spec.Program = tooltest.Link(t, t.TempDir(), "docproc-ooxml", s)
	of, err := tool.NewExec(t.Context(), spec)
	if err != nil {
		t.Fatal(err)
	}
	pc := StandinPictureStage(t, PictureListing, 1).Converter()
	c, err := office.NewConverter(t.Context(), office.Config{Office: of, Pictures: pc})
	if err != nil {
		t.Fatal(err)
	}
	return adapter.NewOfficeStage(adapter.OfficeConfig{Converter: c, Version: adapter.Versions(of)})
}
