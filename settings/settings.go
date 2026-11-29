package settings

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"reflect"
	"strings"
	"time"

	"github.com/standards-lab/docproc/audio"
)

// ErrRequest is the cause of refused settings: input Decode can't read, or settings Validate
// refuses.
var ErrRequest = errors.New("invalid request")

// A KeyError is a refusal of the values of the keys it names: one key, or both bomb_ratio and
// bomb_size, and the reason, so a host names its own source for each key, as cmd/docproc names
// its DOCPROC_ variable. It wraps ErrRequest. Every refusal of a key's value is a KeyError; the
// refusals of input that isn't one JSON object, an unknown key, and unset required keys aren't.
type KeyError struct {
	// Keys are the refused keys, as the JSON names them.
	Keys []string
	// Reason is why the values are refused, such as "-1 is below zero".
	Reason string
}

// Error is "settings: " and the keys, joined with " and ", the reason, and ErrRequest's text,
// each separated by ": ".
func (e *KeyError) Error() string {
	return fmt.Sprintf("settings: %s: %s: %v", strings.Join(e.Keys, " and "), e.Reason, ErrRequest)
}

// Unwrap returns ErrRequest.
func (e *KeyError) Unwrap() error { return ErrRequest }

// Settings are a run's settings, one key for each, nil when unset. Every key but SofficeMemory,
// PDFDPI, Concurrency, AudioLimit, and OutputWrites is required, and zero is no bound.
type Settings struct {
	// ToolMemory is every tool's memory bound in bytes, tool_memory.
	ToolMemory *int64 `json:"tool_memory"`
	// SofficeMemory is soffice's memory bound in bytes when it runs through the exec runner,
	// soffice_memory; unset, it is ToolMemory.
	SofficeMemory *int64 `json:"soffice_memory"`
	// UnitTimeout is a unit run's bound, unit_timeout.
	UnitTimeout *time.Duration `json:"unit_timeout"`
	// StreamIdle is a stream run's idle bound, stream_idle.
	StreamIdle *time.Duration `json:"stream_idle"`
	// MaxParts is the most parts one dispatch admits, max_parts.
	MaxParts *int `json:"max_parts"`
	// MaxBytes is the most bytes one dispatch's parts may come to, max_bytes.
	MaxBytes *int64 `json:"max_bytes"`
	// MaxDepth is the deepest part one dispatch admits, max_depth.
	MaxDepth *int `json:"max_depth"`
	// BombRatio is the bomb rule's ratio of expanded to compressed size, bomb_ratio.
	BombRatio *float64 `json:"bomb_ratio"`
	// BombSize is the bomb rule's expanded size in bytes, bomb_size.
	BombSize *uint64 `json:"bomb_size"`
	// ArchiveEntries is the most entries an archive may hold, archive_entries.
	ArchiveEntries *int `json:"archive_entries"`
	// ClaimRelease bounds a claim's release once a dispatch's context has ended, claim_release.
	ClaimRelease *time.Duration `json:"claim_release"`
	// Concurrency is how many of a PDF's pages and an audio part's windows are held at once,
	// concurrency.
	Concurrency *int `json:"concurrency"`
	// PDFDPI is the DPI a PDF's pages are rendered at, pdf_dpi.
	PDFDPI *int `json:"pdf_dpi"`
	// PDFText is whether a PDF page's text layer is read, pdf_text.
	PDFText *bool `json:"pdf_text"`
	// PDFMaxPixels is the most pixels a page's PNG may hold, pdf_max_pixels.
	PDFMaxPixels *int64 `json:"pdf_max_pixels"`
	// FrameMaxSide is the largest side a video frame is written at, in pixels, frame_max_side.
	FrameMaxSide *int `json:"frame_max_side"`
	// MagickArea is the most pixels one image may hold in ImageMagick's pixel cache,
	// magick_area.
	MagickArea *int64 `json:"magick_area"`
	// MagickMemory is the most bytes of heap the pixel cache may take, magick_memory.
	MagickMemory *int64 `json:"magick_memory"`
	// MagickMap is the most bytes of the pixel cache that may be memory-mapped, magick_map.
	MagickMap *int64 `json:"magick_map"`
	// MagickDisk is the most bytes of the pixel cache that may be on disk, magick_disk.
	MagickDisk *int64 `json:"magick_disk"`
	// AudioLimit is the longest audio window, its overlaps included, audio_limit.
	AudioLimit *time.Duration `json:"audio_limit"`
	// OutputWrites is the most outputs one part writes to the content store at once, output_writes.
	OutputWrites *int `json:"output_writes"`
}

type wire struct {
	Settings
	UnitTimeout  json.RawMessage `json:"unit_timeout"`
	StreamIdle   json.RawMessage `json:"stream_idle"`
	ClaimRelease json.RawMessage `json:"claim_release"`
	AudioLimit   json.RawMessage `json:"audio_limit"`
}

// Decode reads settings from a JSON object and validates them, as Validate does. Input that isn't
// one JSON object, an unknown key, a value of the wrong type, and a duration that isn't a Go
// duration string are each an error wrapping ErrRequest.
func Decode(data []byte) (Settings, error) {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	var w wire
	if err := dec.Decode(&w); err != nil {
		return Settings{}, decodeError(err)
	}
	if _, err := dec.Token(); err != io.EOF {
		return Settings{}, refuse("the input holds more than one JSON value")
	}
	s := w.Settings
	err := errors.Join(
		parseDuration(&s.UnitTimeout, "unit_timeout", w.UnitTimeout),
		parseDuration(&s.StreamIdle, "stream_idle", w.StreamIdle),
		parseDuration(&s.ClaimRelease, "claim_release", w.ClaimRelease),
		parseDuration(&s.AudioLimit, "audio_limit", w.AudioLimit),
	)
	if err != nil {
		return Settings{}, err
	}
	if err := s.Validate(); err != nil {
		return Settings{}, err
	}
	return s, nil
}

func decodeError(err error) error {
	var syntax *json.SyntaxError
	var typ *json.UnmarshalTypeError
	switch {
	case errors.As(err, &syntax), errors.Is(err, io.EOF), errors.Is(err, io.ErrUnexpectedEOF):
		return refuse("the input isn't JSON: %v", err)
	case errors.As(err, &typ) && typ.Field == "":
		return refuse("the input is a JSON %s, not an object", typ.Value)
	case errors.As(err, &typ):
		return refuseKey(typ.Field, "a JSON %s isn't %s", typ.Value, describe(typ.Type))
	}
	if name, ok := strings.CutPrefix(err.Error(), "json: unknown field "); ok {
		return refuse("unknown key %s", name)
	}
	return refuse("%v", err)
}

func describe(t reflect.Type) string {
	switch t.Kind() {
	case reflect.Uint64:
		return "a whole number of zero or more"
	case reflect.Int, reflect.Int64:
		return "a whole number"
	case reflect.Float64:
		return "a number"
	case reflect.Bool:
		return "a boolean"
	}
	return "a " + t.String()
}

func parseDuration(dest **time.Duration, key string, raw json.RawMessage) error {
	if raw == nil || string(raw) == "null" {
		return nil
	}
	var s string
	if err := json.Unmarshal(raw, &s); err != nil {
		return refuseKey(key, "%s isn't a duration string, such as \"90s\" or \"10m\"", raw)
	}
	d, err := time.ParseDuration(s)
	if err != nil {
		return refuseKey(key, "%q isn't a duration, such as \"90s\" or \"10m\"", s)
	}
	*dest = &d
	return nil
}

// Validate refuses settings a run can't take, each refusal naming its key and wrapping ErrRequest:
// every required key unset, named in one error; a value below zero; BombRatio not finite, or one
// of BombRatio and BombSize zero and not the other; PDFDPI, Concurrency, or OutputWrites set below
// 1; and AudioLimit set to a limit the audio cutter refuses, or to zero.
func (s Settings) Validate() error {
	var errs []error
	if missing := s.missing(); len(missing) > 0 {
		errs = append(errs, refuse("required keys unset: %s", strings.Join(missing, ", ")))
	}
	errs = append(errs,
		atLeast("tool_memory", s.ToolMemory, 0),
		atLeast("soffice_memory", s.SofficeMemory, 0),
		atLeast("unit_timeout", s.UnitTimeout, 0),
		atLeast("stream_idle", s.StreamIdle, 0),
		atLeast("max_parts", s.MaxParts, 0),
		atLeast("max_bytes", s.MaxBytes, 0),
		atLeast("max_depth", s.MaxDepth, 0),
		atLeast("archive_entries", s.ArchiveEntries, 0),
		atLeast("claim_release", s.ClaimRelease, 0),
		atLeast("concurrency", s.Concurrency, 1),
		atLeast("pdf_dpi", s.PDFDPI, 1),
		atLeast("pdf_max_pixels", s.PDFMaxPixels, 0),
		atLeast("frame_max_side", s.FrameMaxSide, 0),
		atLeast("magick_area", s.MagickArea, 0),
		atLeast("magick_memory", s.MagickMemory, 0),
		atLeast("magick_map", s.MagickMap, 0),
		atLeast("magick_disk", s.MagickDisk, 0),
		atLeast("output_writes", s.OutputWrites, 1),
		s.bomb(),
		s.audioLimit(),
	)
	return errors.Join(errs...)
}

func (s Settings) missing() []string {
	var missing []string
	for _, k := range []struct {
		key string
		set bool
	}{
		{"tool_memory", s.ToolMemory != nil},
		{"unit_timeout", s.UnitTimeout != nil},
		{"stream_idle", s.StreamIdle != nil},
		{"max_parts", s.MaxParts != nil},
		{"max_bytes", s.MaxBytes != nil},
		{"max_depth", s.MaxDepth != nil},
		{"bomb_ratio", s.BombRatio != nil},
		{"bomb_size", s.BombSize != nil},
		{"archive_entries", s.ArchiveEntries != nil},
		{"claim_release", s.ClaimRelease != nil},
		{"pdf_text", s.PDFText != nil},
		{"pdf_max_pixels", s.PDFMaxPixels != nil},
		{"frame_max_side", s.FrameMaxSide != nil},
		{"magick_area", s.MagickArea != nil},
		{"magick_memory", s.MagickMemory != nil},
		{"magick_map", s.MagickMap != nil},
		{"magick_disk", s.MagickDisk != nil},
	} {
		if !k.set {
			missing = append(missing, k.key)
		}
	}
	return missing
}

func atLeast[T ~int | ~int64](key string, v *T, floor T) error {
	switch {
	case v == nil || *v >= floor:
		return nil
	case floor == 0:
		return refuseKey(key, "%v is below zero", *v)
	}
	return refuseKey(key, "%v is below %v", *v, floor)
}

func (s Settings) bomb() error {
	switch {
	case s.BombRatio == nil:
		return nil
	case !(*s.BombRatio >= 0) || math.IsInf(*s.BombRatio, 1):
		return refuseKey("bomb_ratio", "%g isn't a finite number of zero or more", *s.BombRatio)
	case s.BombSize != nil && (*s.BombRatio == 0) != (*s.BombSize == 0):
		return &KeyError{
			Keys:   []string{"bomb_ratio", "bomb_size"},
			Reason: "set both above zero, or both to zero for no bomb rule",
		}
	}
	return nil
}

func (s Settings) audioLimit() error {
	if s.AudioLimit == nil {
		return nil
	}
	if _, err := audio.NewCutter(audio.Request{Limit: *s.AudioLimit}); *s.AudioLimit == 0 || err != nil {
		return refuseKey("audio_limit", "%v isn't over %v, twice the %v overlap between windows",
			*s.AudioLimit, 2*audio.DefaultOverlap, audio.DefaultOverlap)
	}
	return nil
}

func refuse(format string, args ...any) error {
	return fmt.Errorf("settings: "+format+": %w", append(args, ErrRequest)...)
}

func refuseKey(key, format string, args ...any) error {
	return &KeyError{Keys: []string{key}, Reason: fmt.Sprintf(format, args...)}
}
