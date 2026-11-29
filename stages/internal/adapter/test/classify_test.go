//go:build linux

package adapter_test

import (
	"context"
	"encoding/json/jsontext"
	"errors"
	"fmt"
	"os"
	"testing"

	"github.com/standards-lab/docproc/audio"
	"github.com/standards-lab/docproc/dispatch"
	"github.com/standards-lab/docproc/sevenzip"
	"github.com/standards-lab/docproc/stages/internal/adapter"
	"github.com/standards-lab/docproc/tool"
)

func TestClassify(t *testing.T) {
	t.Parallel()
	ended, cancel := context.WithCancel(t.Context())
	cancel()
	exit := func(program string, code int) error { return &tool.ExitError{Program: program, Code: code} }
	for _, c := range []struct {
		name    string
		ctx     context.Context
		err     error
		memory  int64
		content bool
		reason  string
	}{
		{"the context ended", ended, exit("gs", 1), 0, false, ""},
		{"a canceled run", t.Context(), fmt.Errorf("tool: gs: %w", context.Canceled), 0, false, ""},
		{"a failed start", t.Context(), &os.PathError{Op: "fork/exec", Path: "/gone", Err: os.ErrNotExist}, 0, false, ""},
		{"timed out after exit 1", t.Context(), &tool.ExitError{Program: "docproc-mail", Code: 1, TimedOut: true}, 0, true, ""},
		{"gs's exit 1", t.Context(), exit("gs", 1), 0, true, ""},
		{"qpdf's exit 2", t.Context(), exit("qpdf", 2), 0, true, ""},
		{"7zz's command line error", t.Context(), exit("7zz", 7), 0, false, ""},
		{"7zz's out of memory", t.Context(), exit("7zz", 8), 0, true, ""},
		{"soffice's fatal error at its start", t.Context(), exit("soffice", 77), 0, false, ""},
		{"soffice's exit 1", t.Context(), exit("soffice", 1), 0, true, ""},
		{"docproc-ooxml's usage", t.Context(), exit("docproc-ooxml", 2), 0, false, ""},
		{"a signal under 512 MiB", t.Context(), &tool.ExitError{Program: "docproc-ooxml", Code: -1, Signal: "SIGABRT", Message: "libssl"}, 512 << 20,
			true, "docproc-ooxml: killed by SIGABRT under a 512 MiB memory bound: libssl"},
		{"a signal under an odd bound", t.Context(), &tool.ExitError{Program: "gs", Code: -1, Signal: "SIGSEGV"}, 1000, true, "gs: killed by SIGSEGV under a 1000 bytes memory bound"},
		{"SIGPIPE", t.Context(), &tool.ExitError{Program: "gs", Code: -1, Signal: "SIGPIPE"}, 0, false, ""},
		{"JSON that doesn't parse", t.Context(), fmt.Errorf("document: %w", &jsontext.SyntacticError{}), 0, true, ""},
		{"no audio", t.Context(), fmt.Errorf("audio: %w", audio.ErrNoAudio), 0, true, ""},
		{"not an archive", t.Context(), fmt.Errorf("sevenzip: %w", sevenzip.ErrNotArchive), 0, true, ""},
		{"docproc's side of the pipe", t.Context(), errors.New("write |1: broken pipe"), 0, false, ""},
	} {
		content, reason := adapter.Classify(c.ctx, c.err, c.memory)
		if content != c.content || c.reason != "" && reason != c.reason {
			t.Errorf("%s: content %t, %q; want %t, %q", c.name, content, reason, c.content, c.reason)
		}
	}
	if err := adapter.PartErr(t.Context(), exit("gs", 1), 0); !errors.Is(err, dispatch.ErrRefused) {
		t.Errorf("PartErr of the content's: %v, want ErrRefused", err)
	}
	for _, named := range []error{dispatch.ErrEncrypted, dispatch.ErrReadElsewhere, dispatch.ErrNoProcessor} {
		if err := adapter.PartErr(t.Context(), named, 0); err != named {
			t.Errorf("PartErr(%v) = %v, want it as it is", named, err)
		}
	}
}
