package settings_test

import (
	"encoding/json"
	"errors"
	"math"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/standards-lab/docproc/settings"
)

type unset struct{}

func full() map[string]any {
	return map[string]any{
		"tool_memory":     2 << 30,
		"unit_timeout":    "10m",
		"stream_idle":     "2m",
		"max_parts":       100_000,
		"max_bytes":       32 << 30,
		"max_depth":       16,
		"bomb_ratio":      1000,
		"bomb_size":       1 << 30,
		"archive_entries": 100_000,
		"claim_release":   "10s",
		"concurrency":     1,
		"pdf_dpi":         150,
		"pdf_text":        true,
		"pdf_max_pixels":  64_000_000,
		"frame_max_side":  2048,
		"magick_area":     256_000_000,
		"magick_memory":   1 << 30,
		"magick_map":      2 << 30,
		"magick_disk":     8 << 30,
		"audio_limit":     "30s",
		"output_writes":   1,
	}
}

func encode(t *testing.T, edits map[string]any) []byte {
	t.Helper()
	m := full()
	for k, v := range edits {
		if _, ok := v.(unset); ok {
			delete(m, k)
			continue
		}
		m[k] = v
	}
	data, err := json.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func TestDecodeFull(t *testing.T) {
	s, err := settings.Decode(encode(t, nil))
	if err != nil {
		t.Fatal(err)
	}
	want := settings.Settings{
		ToolMemory:     new(int64(2 << 30)),
		UnitTimeout:    new(10 * time.Minute),
		StreamIdle:     new(2 * time.Minute),
		MaxParts:       new(100_000),
		MaxBytes:       new(int64(32 << 30)),
		MaxDepth:       new(16),
		BombRatio:      new(1000.0),
		BombSize:       new(uint64(1 << 30)),
		ArchiveEntries: new(100_000),
		ClaimRelease:   new(10 * time.Second),
		Concurrency:    new(1),
		PDFDPI:         new(150),
		PDFText:        new(true),
		PDFMaxPixels:   new(int64(64_000_000)),
		FrameMaxSide:   new(2048),
		MagickArea:     new(int64(256_000_000)),
		MagickMemory:   new(int64(1 << 30)),
		MagickMap:      new(int64(2 << 30)),
		MagickDisk:     new(int64(8 << 30)),
		AudioLimit:     new(30 * time.Second),
		OutputWrites:   new(1),
	}
	if !reflect.DeepEqual(s, want) {
		t.Errorf("Decode = %+v, want %+v", s, want)
	}
}

func TestDecodeAccepts(t *testing.T) {
	zeros := map[string]any{"bomb_ratio": 0, "bomb_size": 0, "pdf_text": false}
	for _, key := range []string{
		"tool_memory", "max_parts", "max_bytes", "max_depth", "archive_entries", "pdf_max_pixels",
		"frame_max_side", "magick_area", "magick_memory", "magick_map", "magick_disk",
	} {
		zeros[key] = 0
	}
	for _, key := range []string{"unit_timeout", "stream_idle", "claim_release"} {
		zeros[key] = "0s"
	}
	for name, edits := range map[string]map[string]any{
		"every required key zero":  zeros,
		"pdf_dpi unset":            {"pdf_dpi": unset{}},
		"audio_limit unset":        {"audio_limit": unset{}},
		"concurrency unset":        {"concurrency": unset{}},
		"output_writes unset":      {"output_writes": unset{}},
		"soffice_memory unset":     {"soffice_memory": unset{}},
		"soffice_memory zero":      {"soffice_memory": 0},
		"every optional key null":  {"pdf_dpi": nil, "audio_limit": nil, "concurrency": nil, "output_writes": nil, "soffice_memory": nil},
		"audio_limit just over 4s": {"audio_limit": "4001ms"},
	} {
		s, err := settings.Decode(encode(t, edits))
		if err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		for key, v := range edits {
			if _, ok := v.(unset); (ok || v == nil) && set(s, key) {
				t.Errorf("%s: %s set, want nil", name, key)
			}
		}
	}
}

func set(s settings.Settings, key string) bool {
	v := reflect.ValueOf(s)
	for i := range v.NumField() {
		if strings.Split(v.Type().Field(i).Tag.Get("json"), ",")[0] == key {
			return !v.Field(i).IsNil()
		}
	}
	panic("no key " + key)
}

func TestDecodeRefuses(t *testing.T) {
	for name, tc := range map[string]struct {
		data []byte
		want []string
	}{
		"not JSON":       {[]byte("tool_memory = 1"), []string{"isn't JSON"}},
		"empty":          {nil, []string{"isn't JSON"}},
		"truncated":      {[]byte(`{"tool_memory": 1`), []string{"isn't JSON"}},
		"an array":       {[]byte(`[]`), []string{"not an object"}},
		"two values":     {append(encode(t, nil), []byte(" {}")...), []string{"more than one JSON value"}},
		"an unknown key": {encode(t, map[string]any{"max_part": 1}), []string{`"max_part"`}},
	} {
		check(t, name, tc.data, tc.want)
	}
}

func TestDecodeRefusesValues(t *testing.T) {
	for name, tc := range map[string]struct {
		edits map[string]any
		want  []string
	}{
		"a duration as a number":    {map[string]any{"unit_timeout": 600}, []string{"unit_timeout", "duration string"}},
		"an unparsable duration":    {map[string]any{"stream_idle": "two minutes"}, []string{"stream_idle", `"two minutes"`}},
		"claim_release as a number": {map[string]any{"claim_release": 10}, []string{"claim_release"}},
		"audio_limit as a number":   {map[string]any{"audio_limit": 30}, []string{"audio_limit"}},
		"a count as a string":       {map[string]any{"max_parts": "100"}, []string{"max_parts", "whole number"}},
		"a count as a fraction":     {map[string]any{"max_depth": 1.5}, []string{"max_depth", "whole number"}},
		"pdf_text as a string":      {map[string]any{"pdf_text": "true"}, []string{"pdf_text", "boolean"}},
		"bomb_ratio as a string":    {map[string]any{"bomb_ratio": "1000"}, []string{"bomb_ratio", "a number"}},
		"bomb_size below zero":      {map[string]any{"bomb_size": -1}, []string{"bomb_size", "zero or more"}},
		"a negative duration":       {map[string]any{"unit_timeout": "-1s"}, []string{"unit_timeout", "below zero"}},
		"a negative size":           {map[string]any{"tool_memory": -1}, []string{"tool_memory", "below zero"}},
		"soffice_memory below zero": {map[string]any{"soffice_memory": -1}, []string{"soffice_memory", "below zero"}},
		"a negative count":          {map[string]any{"archive_entries": -1}, []string{"archive_entries", "below zero"}},
		"a negative ratio":          {map[string]any{"bomb_ratio": -0.5}, []string{"bomb_ratio"}},
		"bomb_ratio alone zero":     {map[string]any{"bomb_ratio": 0}, []string{"bomb_ratio and bomb_size"}},
		"bomb_size alone zero":      {map[string]any{"bomb_size": 0}, []string{"bomb_ratio and bomb_size"}},
		"pdf_dpi zero":              {map[string]any{"pdf_dpi": 0}, []string{"pdf_dpi", "below 1"}},
		"concurrency zero":          {map[string]any{"concurrency": 0}, []string{"concurrency", "below 1"}},
		"output_writes zero":        {map[string]any{"output_writes": 0}, []string{"output_writes", "below 1"}},
		"audio_limit zero":          {map[string]any{"audio_limit": "0s"}, []string{"audio_limit", "4s"}},
		"audio_limit 4s":            {map[string]any{"audio_limit": "4s"}, []string{"audio_limit", "4s"}},
		"audio_limit below zero":    {map[string]any{"audio_limit": "-30s"}, []string{"audio_limit"}},
		"two refusals at once": {
			map[string]any{"max_bytes": -1, "magick_disk": -2},
			[]string{"max_bytes: -1 is below zero", "magick_disk: -2 is below zero"},
		},
	} {
		check(t, name, encode(t, tc.edits), tc.want)
	}
}

func TestDecodeNamesEveryMissingKey(t *testing.T) {
	required := []string{
		"tool_memory", "unit_timeout", "stream_idle", "max_parts", "max_bytes", "max_depth",
		"bomb_ratio", "bomb_size", "archive_entries", "claim_release", "pdf_text",
		"pdf_max_pixels", "frame_max_side", "magick_area", "magick_memory", "magick_map",
		"magick_disk",
	}
	check(t, "an empty object", []byte(`{}`), []string{"required keys unset: " + strings.Join(required, ", ")})
	for _, key := range required {
		check(t, key+" unset", encode(t, map[string]any{key: unset{}}), []string{"required keys unset: " + key + ":"})
		check(t, key+" null", encode(t, map[string]any{key: nil}), []string{"required keys unset: " + key + ":"})
	}
}

func TestValidate(t *testing.T) {
	s, err := settings.Decode(encode(t, nil))
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Validate(); err != nil {
		t.Errorf("Validate of decoded settings: %v", err)
	}
	for name, tc := range map[string]struct {
		edit func(*settings.Settings)
		want string
	}{
		"bomb_ratio NaN":       {func(s *settings.Settings) { s.BombRatio = new(math.NaN()) }, "bomb_ratio"},
		"bomb_ratio infinite":  {func(s *settings.Settings) { s.BombRatio = new(math.Inf(1)) }, "bomb_ratio"},
		"stream_idle negative": {func(s *settings.Settings) { s.StreamIdle = new(-time.Second) }, "stream_idle: -1s is below zero"},
		"max_depth unset":      {func(s *settings.Settings) { s.MaxDepth = nil }, "required keys unset: max_depth"},
	} {
		c := s
		tc.edit(&c)
		err := c.Validate()
		if !errors.Is(err, settings.ErrRequest) || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: %v, want ErrRequest naming %q", name, err, tc.want)
		}
	}
}

func check(t *testing.T, name string, data []byte, want []string) {
	t.Helper()
	_, err := settings.Decode(data)
	if !errors.Is(err, settings.ErrRequest) {
		t.Errorf("%s: %v, want ErrRequest", name, err)
		return
	}
	for _, w := range want {
		if !strings.Contains(err.Error(), w) {
			t.Errorf("%s: %v, want it to name %q", name, err, w)
		}
	}
}

func TestKeyError(t *testing.T) {
	for name, tc := range map[string]struct {
		edits  map[string]any
		keys   []string
		reason string
	}{
		"a value below zero":        {map[string]any{"max_bytes": -1}, []string{"max_bytes"}, "-1 is below zero"},
		"soffice_memory below zero": {map[string]any{"soffice_memory": -1}, []string{"soffice_memory"}, "-1 is below zero"},
		"a value below 1":           {map[string]any{"output_writes": 0}, []string{"output_writes"}, "0 is below 1"},
		"the bomb rule half off":    {map[string]any{"bomb_size": 0}, []string{"bomb_ratio", "bomb_size"}, "set both above zero, or both to zero for no bomb rule"},
		"a wrong JSON type":         {map[string]any{"pdf_text": "true"}, []string{"pdf_text"}, "a JSON string isn't a boolean"},
		"an unparsable duration":    {map[string]any{"unit_timeout": "soon"}, []string{"unit_timeout"}, `"soon" isn't a duration, such as "90s" or "10m"`},
	} {
		_, err := settings.Decode(encode(t, tc.edits))
		var ke *settings.KeyError
		if !errors.As(err, &ke) || !errors.Is(err, settings.ErrRequest) {
			t.Errorf("%s: %v, want a KeyError wrapping ErrRequest", name, err)
			continue
		}
		if !slices.Equal(ke.Keys, tc.keys) || ke.Reason != tc.reason {
			t.Errorf("%s: KeyError %q, %q; want %q, %q", name, ke.Keys, ke.Reason, tc.keys, tc.reason)
		}
		if want := "settings: " + strings.Join(tc.keys, " and ") + ": " + tc.reason + ": invalid request"; err.Error() != want {
			t.Errorf("%s: %q, want %q", name, err, want)
		}
	}
	for name, data := range map[string][]byte{
		"an unknown key":       encode(t, map[string]any{"max_part": 1}),
		"a required key unset": encode(t, map[string]any{"max_depth": unset{}}),
	} {
		_, err := settings.Decode(data)
		var ke *settings.KeyError
		if !errors.Is(err, settings.ErrRequest) || errors.As(err, &ke) {
			t.Errorf("%s: %v, want ErrRequest and no KeyError", name, err)
		}
	}
}
