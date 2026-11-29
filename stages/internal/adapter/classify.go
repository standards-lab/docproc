package adapter

import (
	"context"
	"encoding/json/jsontext"
	jsonv2 "encoding/json/v2"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/standards-lab/docproc/audio"
	"github.com/standards-lab/docproc/dispatch"
	"github.com/standards-lab/docproc/document"
	"github.com/standards-lab/docproc/internal/cli"
	"github.com/standards-lab/docproc/media"
	"github.com/standards-lab/docproc/picture"
	"github.com/standards-lab/docproc/sevenzip"
	"github.com/standards-lab/docproc/tool"
)

var contentErrors = []error{
	audio.ErrNoAudio, media.ErrNoMedia, document.ErrXMP, picture.ErrMetadata,
	sevenzip.ErrNotArchive, sevenzip.ErrListing, sevenzip.ErrEntries, sevenzip.ErrContent,
}

func runCodes(program string) []int {
	switch {
	case strings.HasPrefix(program, "docproc-"):
		return []int{1, 2}
	case program == "7zz":
		return []int{7, 255}
	case program == "soffice":
		return []int{77}
	}
	return nil
}

// Classify reads err, a unit's or a part's failure under a memory bound of memory bytes, zero for
// none, by the failure table: content reports it the content's, recorded, rather than the run's,
// retried, and reason is the failure as recorded.
func Classify(ctx context.Context, err error, memory int64) (content bool, reason string) {
	reason = err.Error()
	if ctx.Err() != nil || errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return false, reason
	}
	if exit, ok := errors.AsType[*tool.ExitError](err); ok {
		switch {
		case exit.TimedOut:
			content = true
		case exit.Signal != "":
			content = cli.OwnFault(exit.Signal)
			if content && memory > 0 {
				reason = fmt.Sprintf("%s: killed by %s under a %s memory bound", exit.Program, exit.Signal, bytesOf(memory))
				if exit.Message != "" {
					reason += ": " + exit.Message
				}
			}
		default:
			content = !slices.Contains(runCodes(exit.Program), exit.Code)
		}
		return content, reason
	}
	var syntax *jsontext.SyntacticError
	var semantic *jsonv2.SemanticError
	content = errors.As(err, &syntax) || errors.As(err, &semantic) ||
		slices.ContainsFunc(contentErrors, func(c error) bool { return errors.Is(err, c) })
	return content, reason
}

// PartErr is a part's failure err as the stage returns it: a named dispatch error as is, one of
// the run's class unchanged, and one of the content's wrapped with dispatch.ErrRefused, its
// reason the recorded one.
func PartErr(ctx context.Context, err error, memory int64) error {
	for _, named := range []error{dispatch.ErrEncrypted, dispatch.ErrReadElsewhere, dispatch.ErrNoProcessor, dispatch.ErrRefused} {
		if errors.Is(err, named) {
			return err
		}
	}
	content, reason := Classify(ctx, err, memory)
	if !content {
		return err
	}
	return &refused{reason: reason, err: err}
}

func runMemory(err error, memory, soffice int64) int64 {
	if exit, ok := errors.AsType[*tool.ExitError](err); ok && exit.Program == "soffice" {
		return soffice
	}
	return memory
}

func unitWarning(ctx context.Context, program, where string, err error, memory int64) (dispatch.Warning, error) {
	content, reason := Classify(ctx, err, memory)
	if !content {
		return dispatch.Warning{}, err
	}
	return dispatch.Warning{Tool: program, Where: where, What: reason}, nil
}

type refused struct {
	reason string
	err    error
}

func (e *refused) Error() string { return e.reason }

func (e *refused) Unwrap() []error { return []error{dispatch.ErrRefused, e.err} }

func bytesOf(n int64) string {
	for _, u := range []struct {
		shift int
		name  string
	}{{40, "TiB"}, {30, "GiB"}, {20, "MiB"}, {10, "KiB"}} {
		if n >= 1<<u.shift && n%(1<<u.shift) == 0 {
			return strconv.FormatInt(n>>u.shift, 10) + " " + u.name
		}
	}
	return strconv.FormatInt(n, 10) + " bytes"
}
