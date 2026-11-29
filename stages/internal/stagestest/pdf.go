//go:build linux

package stagestest

import (
	"cmp"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"

	"github.com/standards-lab/docproc/internal/tooltest"
)

// GSSettings is a stand-in gs's settings: the pages it counts, a page it fails on, and one it
// renders empty.
type GSSettings struct {
	Pages int `json:"pages"`
	Empty int `json:"empty,omitzero"`
	Fail  int `json:"fail,omitzero"`
}

func gsStandin(r tooltest.Run) int {
	var settings GSSettings
	if err := r.Settings(&settings); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 2
	}
	args := r.Args
	if len(args) == 1 && args[0] == "--version" {
		fmt.Println("10.08.0")
		return 0
	}
	if slices.Contains(args, "-dNODISPLAY") {
		fmt.Println(settings.Pages)
		if settings.Pages > 0 && strings.Contains(args[len(args)-1], "/Collection") {
			fmt.Println(false)
		}
		return 0
	}
	for _, page := range tooltest.GSPages(args) {
		if page == settings.Fail {
			fmt.Fprint(os.Stderr, "told to fail")
			return 1
		}
		if _, err := os.Stdout.Write(tooltest.PNG(fmt.Sprintf("page %d", page))); err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 2
		}
	}
	return 0
}

// PDFToTextSettings is a stand-in pdftotext's settings: a page it reads empty, and the version it
// names.
type PDFToTextSettings struct {
	Empty   int    `json:"empty,omitzero"`
	Version string `json:"version,omitzero"`
}

func pdftotextStandin(r tooltest.Run) int {
	var settings PDFToTextSettings
	if err := r.Settings(&settings); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 2
	}
	args := r.Args
	if len(args) == 1 && args[0] == "-v" {
		fmt.Fprintf(os.Stderr, "pdftotext version %s\n", cmp.Or(settings.Version, "26.10.0"))
		return 0
	}
	page, err := strconv.Atoi(args[slices.Index(args, "-f")+1])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 2
	}
	text := fmt.Sprintf("page %d\f", page)
	if page == settings.Empty {
		text = "  \n\f"
	}
	if _, err := os.Stdout.WriteString(text); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 2
	}
	return 0
}

// PDFInfoSettings is a stand-in pdfinfo's settings: what it prints for each mode, or the exit and
// stderr it fails with.
type PDFInfoSettings struct {
	Info   map[string]string `json:"info,omitzero"`
	Exit   int               `json:"exit,omitzero"`
	Stderr string            `json:"stderr,omitzero"`
}

func pdfinfoStandin(r tooltest.Run) int {
	var settings PDFInfoSettings
	if err := r.Settings(&settings); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 2
	}
	if len(r.Args) == 1 && r.Args[0] == "-v" {
		fmt.Fprintln(os.Stderr, "pdfinfo version 26.10.0")
		return 0
	}
	if settings.Exit != 0 {
		fmt.Fprint(os.Stderr, settings.Stderr)
		return settings.Exit
	}
	mode := "summary"
	switch {
	case slices.Contains(r.Args, "-custom"):
		mode = "custom"
	case slices.Contains(r.Args, "-meta"):
		mode = "meta"
	}
	if _, err := os.Stdout.WriteString(settings.Info[mode]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 2
	}
	return 0
}

func qpdfStandin(r tooltest.Run) int {
	if len(r.Args) == 1 && r.Args[0] == "--version" {
		fmt.Println("qpdf version 11.9.0")
		return 0
	}
	fmt.Fprintf(os.Stderr, "qpdf stand-in: unexpected arguments %q\n", r.Args)
	return 2
}

func pdfdetachStandin(r tooltest.Run) int {
	if len(r.Args) == 1 && r.Args[0] == "-v" {
		fmt.Fprintln(os.Stderr, "pdfdetach version 26.10.0")
		return 99
	}
	fmt.Fprintf(os.Stderr, "pdfdetach stand-in: unexpected arguments %q\n", r.Args)
	return 2
}
