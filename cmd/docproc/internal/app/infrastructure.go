package app

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/standards-lab/go-core/config"
	"github.com/standards-lab/go-core/graph"
	"github.com/standards-lab/go-core/lifecycle"

	"github.com/standards-lab/docproc/settings"
)

const envPrefix = "DOCPROC"

func defineInfrastructure(g *graph.Graph, n *Nodes) {
	n.LifecycleConfig = g.Define("lifecycle config", newLifecycleConfig)
	n.Bounds = g.Define("bounds", newBounds)
}

func newLifecycleConfig(*graph.Scope) (lifecycle.Config, error) {
	var cfg lifecycle.Config
	err := cfg.Finalize(envPrefix)
	return cfg, err
}

const gib = 1 << 30

// See docs/command.md, "Configuration".
func newBounds(*graph.Scope) (settings.Run, error) {
	s := settings.Settings{
		ToolMemory:     new(int64(2 * gib)),
		UnitTimeout:    new(10 * time.Minute),
		StreamIdle:     new(2 * time.Minute),
		MaxParts:       new(100_000),
		MaxBytes:       new(int64(32 * gib)),
		MaxDepth:       new(16),
		BombRatio:      new(float64(1000)),
		BombSize:       new(uint64(1 * gib)),
		ArchiveEntries: new(100_000),
		ClaimRelease:   new(10 * time.Second),
		Concurrency:    new(1),
		PDFDPI:         new(150),
		PDFText:        new(true),
		PDFMaxPixels:   new(int64(64_000_000)),
		FrameMaxSide:   new(2048),
		MagickArea:     new(int64(256_000_000)),
		MagickMemory:   new(int64(1 * gib)),
		MagickMap:      new(int64(2 * gib)),
		MagickDisk:     new(int64(8 * gib)),
		AudioLimit:     new(30 * time.Second),
		Puts:           new(1),
	}

	errs := []error{
		readEnv(&s.ToolMemory, "tool_memory", parseCount[int64]),
		readEnv(&s.UnitTimeout, "unit_timeout", parseDuration),
		readEnv(&s.StreamIdle, "stream_idle", parseDuration),
		readEnv(&s.MaxParts, "max_parts", parseCount[int]),
		readEnv(&s.MaxBytes, "max_bytes", parseCount[int64]),
		readEnv(&s.MaxDepth, "max_depth", parseCount[int]),
		readEnv(&s.BombRatio, "bomb_ratio", parseRatio),
		readEnv(&s.BombSize, "bomb_size", parseSize),
		readEnv(&s.ArchiveEntries, "archive_entries", parseCount[int]),
		readEnv(&s.ClaimRelease, "claim_release", parseDuration),
		readZeroIsDefault(&s.Concurrency, "concurrency"),
		readZeroIsDefault(&s.PDFDPI, "pdf_dpi"),
		readEnv(&s.PDFText, "pdf_text", strconv.ParseBool),
		readEnv(&s.PDFMaxPixels, "pdf_max_pixels", parseCount[int64]),
		readEnv(&s.FrameMaxSide, "frame_max_side", parseCount[int]),
		readEnv(&s.MagickArea, "magick_area", parseCount[int64]),
		readEnv(&s.MagickMemory, "magick_memory", parseCount[int64]),
		readEnv(&s.MagickMap, "magick_map", parseCount[int64]),
		readEnv(&s.MagickDisk, "magick_disk", parseCount[int64]),
		readEnv(&s.AudioLimit, "audio_limit", parseDuration),
		readEnv(&s.Puts, "puts", parseCount[int]),
	}
	run, err := s.Assemble()
	return run, errors.Join(append(errs, variables(err)...)...)
}

func readEnv[T any](dest **T, key string, parse func(string) (T, error)) error {
	return config.SetFromEnv(dest, config.EnvName(envPrefix, key), parse)
}

func readZeroIsDefault(dest **int, key string) error {
	err := readEnv(dest, key, parseCount[int])
	if *dest != nil && **dest == 0 {
		*dest = nil
	}
	return err
}

func variables(err error) []error {
	if err == nil {
		return nil
	}
	refusals := []error{err}
	if joined, ok := err.(interface{ Unwrap() []error }); ok {
		refusals = joined.Unwrap()
	}
	var errs []error
	for _, refusal := range refusals {
		msg := strings.TrimPrefix(refusal.Error(), "settings: ")
		msg = strings.TrimSuffix(msg, ": "+settings.ErrRequest.Error())
		keys, reason, _ := strings.Cut(msg, ": ")
		names := strings.Split(keys, " and ")
		for i, key := range names {
			names[i] = config.EnvName(envPrefix, key)
		}
		errs = append(errs, fmt.Errorf("%s: %s", strings.Join(names, " and "), reason))
	}
	return errs
}

func parseCount[T int | int64](s string) (T, error) {
	n, err := strconv.ParseInt(s, 10, 64)
	switch {
	case errors.Is(err, strconv.ErrRange), err == nil && int64(T(n)) != n:
		return 0, fmt.Errorf("%s is out of range", s)
	case err != nil:
		return 0, fmt.Errorf("%q is not a whole number", s)
	}
	return T(n), nil
}

func parseSize(s string) (uint64, error) {
	n, err := parseCount[int64](s)
	if err == nil && n < 0 {
		return 0, fmt.Errorf("%d is below zero", n)
	}
	return uint64(n), err
}

func parseDuration(s string) (time.Duration, error) {
	d, err := time.ParseDuration(s)
	if err != nil {
		return 0, fmt.Errorf("%q is not a duration, such as 90s or 10m", s)
	}
	return d, nil
}

func parseRatio(s string) (float64, error) {
	r, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0, fmt.Errorf("%q is not a number", s)
	}
	return r, nil
}
