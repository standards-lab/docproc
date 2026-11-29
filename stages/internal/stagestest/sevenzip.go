//go:build linux

package stagestest

import (
	"fmt"
	"os"

	"github.com/standards-lab/docproc/internal/tooltest"
	"github.com/standards-lab/docproc/sevenzip"
)

// SevenZipSettings is a stand-in 7zz's settings: the listing it prints, the content it extracts,
// and whether the archive's headers are encrypted.
type SevenZipSettings struct {
	Listing          string `json:"listing"`
	Content          []byte `json:"content"`
	EncryptedHeaders bool   `json:"encrypted_headers"`
}

func sevenZipStandin(r tooltest.Run) int {
	var s SevenZipSettings
	if err := r.Settings(&s); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 2
	}
	switch {
	case len(r.Args) > 0 && r.Args[0] == "l" && s.EncryptedHeaders:
		fmt.Fprintf(os.Stderr, "ERROR: %s : Cannot open encrypted archive. Wrong password?\n", r.Args[len(r.Args)-1])
		return 2
	case len(r.Args) > 0 && r.Args[0] == "l":
		fmt.Print(s.Listing)
		return 0
	case len(r.Args) > 0 && r.Args[0] == "e":
		if _, err := os.Stdout.Write(s.Content); err != nil {
			return 2
		}
		return 0
	}
	fmt.Printf("\n7-Zip (z) %s (x64) : Copyright (c) 1999-2026 Igor Pavlov : 2026-11-06\n", sevenzip.SevenZipMinimum)
	return 0
}
