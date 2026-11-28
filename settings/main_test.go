package settings_test

import (
	"fmt"
	"os"
	"testing"

	"github.com/standards-lab/docproc/internal/tooltest"
)

func TestMain(m *testing.M) {
	tooltest.Main(m, map[string]tooltest.Program{
		"gs":        version("--version", false, "10.08.0", 0),
		"qpdf":      version("--version", false, "qpdf version 11.9.0", 0),
		"pdfdetach": version("-v", true, "pdfdetach version 26.10.0", 99),
		"pdftotext": version("-v", true, "pdftotext version 26.10.0", 0),
		"pdfinfo":   version("-v", true, "pdfinfo version 26.10.0", 0),
	})
}

func version(flag string, stderr bool, line string, code int) tooltest.Program {
	return func(r tooltest.Run) int {
		if len(r.Args) == 1 && r.Args[0] == flag {
			if stderr {
				fmt.Fprintln(os.Stderr, line)
			} else {
				fmt.Println(line)
			}
			return code
		}
		fmt.Fprintf(os.Stderr, "%s stand-in: unexpected arguments %q\n", r.Program, r.Args)
		return 2
	}
}
