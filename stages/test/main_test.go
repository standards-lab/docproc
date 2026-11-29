//go:build linux

package stages_test

import (
	"testing"

	"github.com/standards-lab/docproc/internal/tooltest"
	"github.com/standards-lab/docproc/stages/internal/stagestest"
)

func TestMain(m *testing.M) {
	tooltest.Main(m, stagestest.Programs())
}
