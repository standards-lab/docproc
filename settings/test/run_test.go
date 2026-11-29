package settings_test

import (
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/standards-lab/docproc/audio"
	"github.com/standards-lab/docproc/dispatch"
	"github.com/standards-lab/docproc/document"
	"github.com/standards-lab/docproc/inspect"
	"github.com/standards-lab/docproc/media"
	"github.com/standards-lab/docproc/picture"
	"github.com/standards-lab/docproc/settings"
	"github.com/standards-lab/docproc/stages"
)

func assemble(t *testing.T, edits map[string]any) settings.Run {
	t.Helper()
	s, err := settings.Decode(encode(t, edits))
	if err != nil {
		t.Fatal(err)
	}
	run, err := s.Assemble()
	if err != nil {
		t.Fatal(err)
	}
	return run
}

func TestAssemble(t *testing.T) {
	want := func(concurrency, dpi int, limit time.Duration, outputWrites int) settings.Run {
		return settings.Run{
			Stages: stages.Options{
				Memory:            2 << 30,
				LibreOfficeMemory: 2 << 30,
				Timeout:           10 * time.Minute,
				Idle:              2 * time.Minute,
				Inspect:           inspect.Options{BombRatio: 1000, BombSize: 1 << 30, Entries: 100_000},
				Concurrency:       concurrency,
				Document:          document.ImagesRequest{DPI: dpi, Text: true, MaxPixels: 64_000_000},
				Video:             media.Request{MaxSide: 2048},
				Magick:            picture.Limits{Area: 256_000_000, Memory: 1 << 30, Map: 2 << 30, Disk: 8 << 30},
				Audio:             audio.Request{Limit: limit},
			},
			Limits:       dispatch.Limits{Parts: 100_000, Bytes: 32 << 30, Depth: 16},
			Release:      10 * time.Second,
			OutputWrites: outputWrites,
		}
	}
	for name, tc := range map[string]struct {
		edits map[string]any
		want  settings.Run
	}{
		"every key set": {
			map[string]any{"concurrency": 4, "pdf_dpi": 300, "audio_limit": "45s", "output_writes": 3, "soffice_memory": 8 << 30},
			func() settings.Run {
				r := want(4, 300, 45*time.Second, 3)
				r.Stages.LibreOfficeMemory = 8 << 30
				return r
			}(),
		},
		"every optional key unset": {
			map[string]any{"concurrency": unset{}, "pdf_dpi": unset{}, "audio_limit": unset{}, "output_writes": unset{}, "soffice_memory": unset{}},
			want(1, document.DefaultDPI, audio.DefaultWindowLimit, 1),
		},
		"optional keys null": {
			map[string]any{"concurrency": nil, "pdf_dpi": nil, "audio_limit": nil, "output_writes": nil, "soffice_memory": nil},
			want(1, 150, 30*time.Second, 1),
		},
		"soffice_memory unset takes tool_memory": {
			map[string]any{"tool_memory": 512 << 20, "soffice_memory": unset{}},
			func() settings.Run {
				r := want(1, 150, 30*time.Second, 1)
				r.Stages.Memory, r.Stages.LibreOfficeMemory = 512<<20, 512<<20
				return r
			}(),
		},
		"soffice_memory zero with tool_memory set": {
			map[string]any{"soffice_memory": 0},
			func() settings.Run {
				r := want(1, 150, 30*time.Second, 1)
				r.Stages.LibreOfficeMemory = 0
				return r
			}(),
		},
		"zero bounds": {
			map[string]any{"concurrency": 4, "pdf_dpi": 300, "audio_limit": "45s", "output_writes": 3,
				"tool_memory": 0, "unit_timeout": "0s", "max_bytes": 0, "bomb_ratio": 0, "bomb_size": 0, "pdf_text": false},
			func() settings.Run {
				r := want(4, 300, 45*time.Second, 3)
				r.Stages.Memory, r.Stages.LibreOfficeMemory, r.Stages.Timeout, r.Limits.Bytes = 0, 0, 0, 0
				r.Stages.Inspect.BombRatio, r.Stages.Inspect.BombSize = 0, 0
				r.Stages.Document.Text = false
				return r
			}(),
		},
	} {
		if got := assemble(t, tc.edits); !reflect.DeepEqual(got, tc.want) {
			t.Errorf("%s: assembled\n%+v\nwant\n%+v", name, got, tc.want)
		}
	}
}

func TestAssembleRefuses(t *testing.T) {
	s, err := settings.Decode(encode(t, nil))
	if err != nil {
		t.Fatal(err)
	}
	for name, edit := range map[string]func(*settings.Settings){
		"the zero value":          func(s *settings.Settings) { *s = settings.Settings{} },
		"a required key nil":      func(s *settings.Settings) { s.MagickDisk = nil },
		"output_writes zero":      func(s *settings.Settings) { s.OutputWrites = new(0) },
		"soffice_memory negative": func(s *settings.Settings) { s.SofficeMemory = new(int64(-1)) },
	} {
		c := s
		edit(&c)
		run, err := c.Assemble()
		if !errors.Is(err, settings.ErrRequest) || !reflect.DeepEqual(run, settings.Run{}) {
			t.Errorf("%s: %+v, %v; want the zero Run and ErrRequest", name, run, err)
		}
	}
}
