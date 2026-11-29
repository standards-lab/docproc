//go:build linux

package stagestest

import (
	"cmp"
	"fmt"
	"os"
	"path/filepath"
	"syscall"
	"time"

	"github.com/standards-lab/docproc/internal/tooltest"
)

// EnvelopeSettings is a stand-in envelope reader's settings, docproc-onenote's, docproc-mail's, or
// docproc-ooxml's: what it prints, the media it writes, how it exits, and the home it requires.
type EnvelopeSettings struct {
	Stdout string            `json:"stdout"`
	Stderr string            `json:"stderr"`
	Exit   int               `json:"exit"`
	Media  map[string]string `json:"media"`
	HoldMS int               `json:"hold_ms,omitzero"`
	Signal string            `json:"signal,omitzero"`
	Limit  bool              `json:"limit,omitzero"`
	Home   string            `json:"home,omitzero"`
}

func envelopeStandin(minimum string) tooltest.Program {
	return func(r tooltest.Run) int { return envelopeRun(r, minimum) }
}

func envelopeRun(r tooltest.Run, minimum string) int {
	var s EnvelopeSettings
	if err := r.Settings(&s); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 2
	}
	if home := cmp.Or(os.Getenv("HOME"), s.Home); s.Home != "" && home != s.Home {
		fmt.Fprintf(os.Stderr, "mise ERROR Config files in %s are not trusted.\n", filepath.Join(s.Home, ".config", "mise", "config.toml"))
		return 1
	}
	if len(r.Args) == 1 && r.Args[0] == "--version" {
		fmt.Printf("%s\nschema 2\n", minimum)
		return 0
	}
	if s.Limit {
		var l syscall.Rlimit
		if err := syscall.Getrlimit(syscall.RLIMIT_AS, &l); err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 2
		}
		fmt.Fprintf(os.Stderr, "docproc-onenote: warning: limit: %d\n", l.Cur)
	}
	time.Sleep(time.Duration(s.HoldMS) * time.Millisecond)
	for i, arg := range r.Args {
		if arg != "--media" || i+1 >= len(r.Args) {
			continue
		}
		for name, content := range s.Media {
			if err := os.WriteFile(filepath.Join(r.Args[i+1], name), []byte(content), 0o644); err != nil {
				fmt.Fprintln(os.Stderr, err)
				return 1
			}
		}
	}
	fmt.Print(s.Stdout)
	fmt.Fprint(os.Stderr, s.Stderr)
	if s.Signal != "" {
		err := syscall.Exec("/bin/sh", []string{"sh", "-c", "kill -s " + s.Signal + " $$"}, nil)
		fmt.Fprintln(os.Stderr, err)
		return 2
	}
	return s.Exit
}
