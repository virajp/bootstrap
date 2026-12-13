// Package langtasks tests the tasks of the language tools (setup:deps, the
// gates and the test parts) in scratch consumers, with fake commands in
// place of the real toolchains. harness_test.go holds the scratch consumer;
// each tool has its own <tool>_test.go.
package langtasks

import (
	"testing"

	rc "github.com/virajp/bootstrap/e2e/internal/repocase"
)

func TestMain(m *testing.M) { rc.Main(m) }
