//go:build linux

package adapter_test

import (
	"maps"
	"os"
	"strconv"
	"strings"
	"testing"

	"github.com/standards-lab/docproc/dispatch"
	"github.com/standards-lab/docproc/route"
	"github.com/standards-lab/docproc/stages/internal/stagestest"
)

const (
	pictureTIFF = "II*\x00\x08\x00\x00\x00" + "a stand-in TIFF"
	pictureHEIC = "\x00\x00\x00\x18ftypheic\x00\x00\x00\x00mif1heic"
	pictureWebP = "RIFF\x10\x00\x00\x00WEBPVP8 "
	pictureAVIF = "\x00\x00\x00\x18ftypavif\x00\x00\x00\x00mif1avif"
)

func TestPictureStageTIFFPages(t *testing.T) {
	t.Parallel()
	d := newDispatcher(t, dispatch.Stages{route.VisionConverted: stagestest.StandinPictureStage(t, stagestest.PictureListing, 3)}, dispatch.NewMemoryIndex(0))
	var held []string
	events := stagestest.DispatchAll(t, d, stagestest.Input(t, "scan.tif", pictureTIFF), func(ev *dispatch.Event) {
		if ev.Output != nil {
			b, err := os.ReadFile(ev.Output.Path)
			if err != nil {
				t.Fatal(err)
			}
			held = append(held, string(b))
		}
	})
	wantSteps(t, events, []step{{"scan.tif", 0, dispatch.Prepared}})
	outputs := events[0].Outputs
	if len(outputs) != 3 {
		t.Fatalf("%d outputs, want 3", len(outputs))
	}
	for i, o := range outputs {
		n := strconv.Itoa(i + 1)
		want := map[string]string{"from": "tiff", "page": n, "count": "3"}
		if o.Kind != dispatch.ImageOutput || o.Name != "page "+n || o.MediaType != "image/png" || !maps.Equal(o.Meta, want) {
			t.Errorf("output %d: %s %q %s %v; want an image named %q, meta %v", i, o.Kind, o.Name, o.MediaType, o.Meta, "page "+n, want)
		}
		if held[i] != route.PNGSignature+"page "+n {
			t.Errorf("output %d holds %q, want page %s", i, held[i], n)
		}
	}
}

func TestPictureStageRasters(t *testing.T) {
	t.Parallel()
	d := newDispatcher(t, dispatch.Stages{route.VisionConverted: stagestest.StandinPictureStage(t, stagestest.PictureListing, 0)}, dispatch.NewMemoryIndex(0))
	for name, c := range map[string]struct {
		content string
		kind    route.Kind
	}{
		"x.heic": {pictureHEIC, route.HEIC},
		"x.webp": {pictureWebP, route.WebP},
		"x.avif": {pictureAVIF, route.AVIF},
	} {
		var held string
		events := stagestest.DispatchAll(t, d, stagestest.Input(t, name, c.content), func(ev *dispatch.Event) {
			if ev.Output != nil {
				b, err := os.ReadFile(ev.Output.Path)
				if err != nil {
					t.Fatal(err)
				}
				held = string(b)
			}
		})
		wantSteps(t, events, []step{{name, 0, dispatch.Prepared}})
		o := events[0].Outputs
		if len(o) != 1 || o[0].Kind != dispatch.ImageOutput || o[0].Name != "picture" || !maps.Equal(o[0].Meta, map[string]string{"from": string(c.kind)}) {
			t.Errorf("%s: outputs %+v", name, o)
		}
		if coder := string(c.kind) + ":"; !strings.HasPrefix(held, route.PNGSignature+coder) || !strings.HasSuffix(held, "[0]") {
			t.Errorf("%s: PNG holds %q; want its first image read through %s", name, held, coder)
		}
	}
}

func TestPictureNoReader(t *testing.T) {
	t.Parallel()
	d := newDispatcher(t, dispatch.Stages{route.VisionConverted: stagestest.StandinPictureStage(t, "", 0)}, dispatch.NewMemoryIndex(0))
	for name, c := range map[string]struct{ content, what string }{
		"x.heic": {pictureHEIC, "a HEIC"},
		"x.webp": {pictureWebP, "a WebP"},
		"x.avif": {pictureAVIF, "an AVIF"},
	} {
		ev := stagestest.DispatchAll(t, d, stagestest.Input(t, name, c.content), nil)[0]
		want := "no processor yet: picture: " + name + " is " + c.what + " picture: no magick reader"
		if ev.Outcome != dispatch.NoProcessor || !strings.Contains(ev.Reason, want) {
			t.Errorf("%s: %s, %q; want no processor, %q", name, ev.Outcome, ev.Reason, want)
		}
	}
}
