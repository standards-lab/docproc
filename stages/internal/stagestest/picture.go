//go:build linux

package stagestest

import (
	"cmp"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"
	"syscall"
	"testing"

	"github.com/standards-lab/docproc/internal/tooltest"
	"github.com/standards-lab/docproc/picture"
	"github.com/standards-lab/docproc/route"
	"github.com/standards-lab/docproc/stages/internal/adapter"
	"github.com/standards-lab/docproc/tool"
)

// PictureSettings is a stand-in magick's settings: its format listing, the pages it converts, the
// EXIF it reports by its input's SHA-256, or fails with, and the RLIMIT_AS its version command
// requires, any when zero.
type PictureSettings struct {
	Formats  string            `json:"formats"`
	Pages    int               `json:"pages"`
	EXIF     map[string]string `json:"exif,omitzero"`
	EXIFFail string            `json:"exif_fail,omitzero"`
	Limit    int64             `json:"limit,omitzero"`
}

// SofficeSettings is a stand-in soffice's settings: the RLIMIT_AS its version command requires,
// any when zero, and the signal a conversion dies by; without one, a conversion exits 2.
type SofficeSettings struct {
	Limit  int64  `json:"limit,omitzero"`
	Signal string `json:"signal,omitzero"`
}

// PictureListing is a magick format listing that reads AVIF, HEIC, and WebP.
const PictureListing = `   Format  Module    Mode  Description
-------------------------------------------------------------------------------
     AVIF  HEIC      rw+   AV1 Image File Format (1.23.6)
     HEIC  HEIC      rw+   High Efficiency Image Format (1.23.6)
     WEBP* WEBP      rw+   WebP Image Format (libwebp 1.6.0 [0210])
`

func pictureStandin(r tooltest.Run) int {
	var settings PictureSettings
	if err := r.Settings(&settings); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 2
	}
	args := r.Args
	switch {
	case len(args) == 1 && args[0] == "-version":
		if err := requireLimit(settings.Limit); err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 2
		}
		fmt.Println("Version: ImageMagick 7.1.2-34 Q16-HDRI x86_64 https://imagemagick.org")
		return 0
	case slices.Equal(args, []string{"-list", "format", "null:"}):
		fmt.Print(settings.Formats)
		return 0
	case len(args) > 0 && args[len(args)-1] == "info:":
		return pictureEXIFStandin(settings)
	case len(args) < 2:
		fmt.Fprintf(os.Stderr, "stand-in: unexpected arguments %q\n", args)
		return 2
	}
	_, out, _ := strings.Cut(args[len(args)-1], ":")
	if !slices.Contains(args, "+adjoin") {
		if err := os.WriteFile(out, []byte(route.PNGSignature+args[0]), 0o644); err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 2
		}
		return 0
	}
	for i := range settings.Pages {
		if err := os.WriteFile(fmt.Sprintf(out, i), []byte(fmt.Sprintf("%spage %d", route.PNGSignature, i+1)), 0o644); err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 2
		}
	}
	return 0
}

func sofficeStandin(r tooltest.Run) int {
	var settings SofficeSettings
	if err := r.Settings(&settings); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 2
	}
	if len(r.Args) == 1 && r.Args[0] == "--version" {
		if err := requireLimit(settings.Limit); err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 2
		}
		fmt.Println("LibreOffice 26.8.1.1 680(Build:1)")
		return 0
	}
	if settings.Signal != "" {
		err := syscall.Exec("/bin/sh", []string{"sh", "-c", "kill -s " + settings.Signal + " $$"}, nil)
		fmt.Fprintln(os.Stderr, err)
		return 2
	}
	fmt.Fprintf(os.Stderr, "stand-in: unexpected arguments %q\n", r.Args)
	return 2
}

// RsvgSettings is a stand-in rsvg-convert's settings: the version its version command prints,
// 2.60.0 when empty.
type RsvgSettings struct {
	Version string `json:"version,omitzero"`
}

func rsvgStandin(r tooltest.Run) int {
	var settings RsvgSettings
	if err := r.Settings(&settings); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 2
	}
	if len(r.Args) == 1 && r.Args[0] == "--version" {
		fmt.Printf("rsvg-convert version %s\n", cmp.Or(settings.Version, "2.60.0"))
		return 0
	}
	var output string
	for _, a := range r.Args {
		if path, ok := strings.CutPrefix(a, "--output="); ok {
			output = path
		}
	}
	if output == "" {
		fmt.Fprintf(os.Stderr, "stand-in: unexpected arguments %q\n", r.Args)
		return 2
	}
	if err := os.WriteFile(output, []byte(route.PNGSignature+r.Args[0]), 0o644); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 2
	}
	return 0
}

func requireLimit(want int64) error {
	if want == 0 {
		return nil
	}
	var l syscall.Rlimit
	if err := syscall.Getrlimit(syscall.RLIMIT_AS, &l); err != nil {
		return err
	}
	if l.Cur != uint64(want) {
		return fmt.Errorf("stand-in: RLIMIT_AS %d, want %d", l.Cur, want)
	}
	return nil
}

const noEXIF = "1 1\n"

func pictureEXIFStandin(settings PictureSettings) int {
	input, err := io.ReadAll(os.Stdin)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 2
	}
	if settings.EXIFFail != "" {
		fmt.Fprint(os.Stderr, settings.EXIFFail)
		return 1
	}
	sum := sha256.Sum256(input)
	out, ok := settings.EXIF[hex.EncodeToString(sum[:])]
	if !ok {
		out = noEXIF
	}
	fmt.Print(out)
	return 0
}

// StandinEXIF returns a stand-in magick with settings and an EXIF reader over it.
func StandinEXIF(t *testing.T, settings PictureSettings) (*tool.Tool, *picture.EXIFReader) {
	t.Helper()
	spec := picture.MagickSpec()
	spec.Program = tooltest.Link(t, t.TempDir(), "magick", settings)
	mg, err := tool.NewExec(t.Context(), spec)
	if err != nil {
		t.Fatal(err)
	}
	r, err := picture.NewEXIFReader(picture.Config{Magick: mg})
	if err != nil {
		t.Fatal(err)
	}
	return mg, r
}

// StandinPictureStage returns a picture stage over a stand-in magick listing listing and converting
// pages pages.
func StandinPictureStage(t *testing.T, listing string, pages int) *adapter.PictureStage {
	t.Helper()
	return PictureStageOver(t, PictureSettings{Formats: listing, Pages: pages})
}

// PictureStageOver returns a picture stage over a stand-in magick with settings, a stand-in
// soffice, and a stand-in rsvg-convert.
func PictureStageOver(t *testing.T, settings PictureSettings) *adapter.PictureStage {
	t.Helper()
	mg, r := StandinEXIF(t, settings)
	spec := picture.LibreOfficeSpec()
	spec.Program = tooltest.Link(t, t.TempDir(), "soffice", struct{}{})
	lo, err := tool.NewExec(t.Context(), spec)
	if err != nil {
		t.Fatal(err)
	}
	rspec := picture.RsvgConvertSpec()
	rspec.Program = tooltest.Link(t, t.TempDir(), "rsvg-convert", RsvgSettings{})
	rs, err := tool.NewExec(t.Context(), rspec)
	if err != nil {
		t.Fatal(err)
	}
	c, err := picture.NewConverter(t.Context(), picture.Config{Magick: mg, LibreOffice: lo, RsvgConvert: rs})
	if err != nil {
		t.Fatal(err)
	}
	s := adapter.NewPictureStage(adapter.PictureConfig{Converter: c, EXIF: r, Version: adapter.Versions(mg)})
	return s
}
