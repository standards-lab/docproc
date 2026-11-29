//go:build linux

package stagestest

import (
	"encoding/binary"
	"fmt"
	"os"
	"slices"
	"time"

	"github.com/standards-lab/docproc/audio"
	"github.com/standards-lab/docproc/internal/mediatest"
	"github.com/standards-lab/docproc/internal/tooltest"
)

// FFSettings is a stand-in ffmpeg's or ffprobe's settings.
type FFSettings struct {
	Probe    string            `json:"probe"`
	Decode   string            `json:"decode,omitzero"`
	DecodeMS int               `json:"decode_ms,omitzero"`
	PCMMS    int               `json:"pcm_ms,omitzero"`
	Frames   []mediatest.Frame `json:"frames,omitzero"`
	Fail     string            `json:"fail,omitzero"`
	HoldMS   int               `json:"hold_ms,omitzero"`
}

func ffprobeStandin(r tooltest.Run) int {
	if printFFVersion(r) {
		return 0
	}
	var settings FFSettings
	if err := r.Settings(&settings); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 2
	}
	fmt.Print(settings.Probe)
	return 0
}

func printFFVersion(r tooltest.Run) bool {
	if !slices.Equal(r.Args, []string{"-version"}) {
		return false
	}
	fmt.Printf("%s version n9.0.2 Copyright (c) 2000-2026 the FFmpeg developers\n", r.Program)
	return true
}

func ffmpegStandin(r tooltest.Run) int {
	if printFFVersion(r) {
		return 0
	}
	var settings FFSettings
	if err := r.Settings(&settings); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 2
	}
	args := r.Args
	if slices.Contains(args, "-protocol_whitelist") {
		return mediaStandin(args, settings)
	}
	if filter := args[slices.Index(args, "-af")+1]; filter != "aresample=16000" {
		fmt.Fprintf(os.Stderr, "stand-in: filter %q\n", filter)
		return 2
	}
	data, err := os.ReadFile(settings.Decode)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 2
	}
	pcm := data[44:]
	if settings.DecodeMS > 0 {
		pcm = pcm[:2*settings.DecodeMS*audio.SampleRate/1000]
	}
	if _, err := os.Stdout.Write(pcm); err != nil {
		return 2
	}
	if settings.DecodeMS > 0 {
		fmt.Fprintln(os.Stderr, settings.Fail)
		return 1
	}
	return 0
}

func mediaStandin(args []string, settings FFSettings) int {
	if err := mediaStandinRun(args, settings); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 2
	}
	if settings.Fail != "" {
		fmt.Fprintln(os.Stderr, settings.Fail)
		return 1
	}
	return 0
}

// MediaPattern returns the frame pattern a stand-in ffmpeg run's args name, or "" for a run
// that writes no frames.
func MediaPattern(args []string) string {
	if slices.Contains(args, "image2") {
		return args[len(args)-1]
	}
	return ""
}

func mediaStandinRun(args []string, settings FFSettings) error {
	pattern := MediaPattern(args)
	var pcm []byte
	if slices.Contains(args, "pipe:1") {
		n := settings.PCMMS * audio.SampleRate / 1000
		for i := range n {
			pcm = binary.LittleEndian.AppendUint16(pcm, uint16(i%30011))
		}
	}
	var frames []mediatest.Frame
	if pattern != "" {
		frames = settings.Frames
	}
	return mediatest.Stream(pcm, frames,
		func(at, end int) error {
			_, err := os.Stdout.Write(pcm[at:end])
			return err
		},
		func(i int) error {
			mediatest.Report(i, frames[i])
			if err := mediatest.WritePNG(pattern, i, frames[i]); err != nil {
				return err
			}
			if i == 0 {
				time.Sleep(time.Duration(settings.HoldMS) * time.Millisecond)
			}
			return nil
		})
}
