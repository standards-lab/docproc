package tooltest

import (
	"os"
	"path/filepath"
	"testing"
)

// Testdata returns the path, from the working directory, of a fixture under pkg's test/testdata,
// for a test to read another package's fixtures in place: pkg is a package's slash-separated
// directory in the base module, such as "office" or "internal/cli", and elem, joined, the
// fixture's path under the package's test/testdata. The base module's root is the directory of the
// go.mod nearest the working directory, as for [Tools]. A fixture that isn't there fails the test.
func Testdata(t testing.TB, pkg string, elem ...string) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	root, err := moduleRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	parts := []string{root, filepath.FromSlash(pkg), "test", "testdata"}
	for _, e := range elem {
		parts = append(parts, filepath.FromSlash(e))
	}
	path, err := filepath.Rel(dir, filepath.Join(parts...))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("tooltest: %v", err)
	}
	return path
}
