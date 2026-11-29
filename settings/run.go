package settings

import (
	"time"

	"github.com/standards-lab/docproc/audio"
	"github.com/standards-lab/docproc/dispatch"
	"github.com/standards-lab/docproc/document"
	"github.com/standards-lab/docproc/inspect"
	"github.com/standards-lab/docproc/media"
	"github.com/standards-lab/docproc/picture"
	"github.com/standards-lab/docproc/stages"
)

// Run is a run's settings in the shapes the library takes them, so a host hands them on as they
// are: Stages to stages.Build, and Limits, Release, and OutputWrites, as Puts, to dispatch.New's
// Config, with the stages.Set's Inspect as its Inspect.
type Run struct {
	// Stages carry the run bounds, the inspection options, the concurrency, and the PDF, video,
	// ImageMagick, and audio bounds. Every option no key covers is the zero value, the host's to
	// set: Exclude, Env, LibreOfficeExec, Inspect.Policy, Picture, and every other field of the
	// Document, Video, Magick, and Audio requests.
	Stages stages.Options
	// Limits are each dispatch's caps: dispatch.Config.Limits.
	Limits dispatch.Limits
	// Release bounds a claim's release once a dispatch's context has ended:
	// dispatch.Config.Release.
	Release time.Duration
	// OutputWrites is the most outputs one part writes to the content store at once:
	// dispatch.Config.Puts.
	OutputWrites int
}

// Assemble validates s, as Validate does, and returns its Run, each optional key left unset at
// its default: SofficeMemory at ToolMemory, PDFDPI at document.DefaultDPI, AudioLimit at
// audio.DefaultWindowLimit, and Concurrency and OutputWrites at 1. Settings Validate refuses are refused with its error, which
// wraps ErrRequest.
func (s Settings) Assemble() (Run, error) {
	if err := s.Validate(); err != nil {
		return Run{}, err
	}
	return Run{
		Stages: stages.Options{
			Memory:            *s.ToolMemory,
			LibreOfficeMemory: or(s.SofficeMemory, *s.ToolMemory),
			Timeout:           *s.UnitTimeout,
			Idle:              *s.StreamIdle,
			Inspect: inspect.Options{
				BombRatio: *s.BombRatio,
				BombSize:  *s.BombSize,
				Entries:   *s.ArchiveEntries,
			},
			Concurrency: or(s.Concurrency, 1),
			Document: document.ImagesRequest{
				DPI:       or(s.PDFDPI, document.DefaultDPI),
				Text:      *s.PDFText,
				MaxPixels: *s.PDFMaxPixels,
			},
			Video: media.Request{MaxSide: *s.FrameMaxSide},
			Magick: picture.Limits{
				Area:   *s.MagickArea,
				Memory: *s.MagickMemory,
				Map:    *s.MagickMap,
				Disk:   *s.MagickDisk,
			},
			Audio: audio.Request{Limit: or(s.AudioLimit, audio.DefaultWindowLimit)},
		},
		Limits: dispatch.Limits{
			Parts: *s.MaxParts,
			Bytes: *s.MaxBytes,
			Depth: *s.MaxDepth,
		},
		Release:      *s.ClaimRelease,
		OutputWrites: or(s.OutputWrites, 1),
	}, nil
}

func or[T any](v *T, unset T) T {
	if v == nil {
		return unset
	}
	return *v
}
