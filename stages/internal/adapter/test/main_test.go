//go:build linux

package adapter_test

import (
	"testing"

	"github.com/standards-lab/docproc/internal/tooltest"
	"github.com/standards-lab/docproc/stages/internal/stagestest"
)

func TestMain(m *testing.M) {
	tooltest.Main(m, stagestest.Programs())
}

func wantPanic(t *testing.T, want string, build func()) {
	t.Helper()
	defer func() {
		t.Helper()
		if got := recover(); got != want {
			t.Errorf("panic %v, want %q", got, want)
		}
	}()
	build()
}
