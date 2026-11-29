//go:build linux

package inspect_test

import (
	"io/fs"
	"path/filepath"
	"slices"
	"testing"

	"github.com/standards-lab/docproc/inspect"
	"github.com/standards-lab/docproc/internal/tooltest"
)

var cleanPackages = []string{"office", "document", "picture", "tool", "email"}

var cleanSkipped = map[string]bool{"picture/script-bearing.svg": true}

var cleanFlags = map[string][]inspect.Check{
	"office/ooxml/media.libreoffice.docx":     {inspect.ExternalRelationship},
	"office/ooxml/word-with-attachments.docx": {inspect.OLEObject},
	"office/xlsb/protected_passtika.xlsb":     {inspect.OOXMLEncrypted},
	"office/xlsb/testVarious.xlsb":            {inspect.VBAProject},
	"document/attachments/attachments.pdf":    {inspect.PDFEmbeddedFile},
	"document/portfolio/portfolio.pdf":        {inspect.PDFEmbeddedFile},
	"document/malformed/compacted-syntax.pdf": {inspect.PDFAA, inspect.PDFJavaScript, inspect.PDFJS},
}

func TestCleanFixtures(t *testing.T) {
	n := 0
	seen := map[string]bool{}
	for _, pkg := range cleanPackages {
		dir := tooltest.Testdata(t, pkg)
		err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return err
			}
			rel, err := filepath.Rel(dir, path)
			if err != nil {
				return err
			}
			key := pkg + "/" + filepath.ToSlash(rel)
			if filepath.Ext(path) == ".sh" || cleanSkipped[key] {
				return nil
			}
			n++
			seen[key] = true
			r := mustInspect(t, path, d.Name(), inspect.Options{})
			if got, want := checks(r), cleanFlags[key]; !slices.Equal(got, want) {
				t.Errorf("%s: checks %v, want %v (%+v)", path, got, want, r.Flags)
			}
			if r.Verdict != inspect.Proceed {
				t.Errorf("%s: verdict %s", path, r.Verdict)
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	for key := range cleanFlags {
		if !seen[key] {
			t.Errorf("%s: no such clean fixture", key)
		}
	}
	if n == 0 {
		t.Fatal("no clean fixture inspected")
	}
	t.Logf("inspected %d clean fixtures", n)
}
