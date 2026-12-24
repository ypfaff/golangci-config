package example_test

import (
	"os"
	"path/filepath"
	"testing"

	"example.com/example"
)

func TestGreet(t *testing.T) {
	t.Parallel()

	greeting, err := example.Greet("Ada")
	if err != nil {
		t.Fatal(err)
	}

	// gosec reports this file mode outside of tests, so the write keeps the
	// config's exclusion rule for test files in use.
	path := filepath.Join(t.TempDir(), "greeting.txt")
	if err := os.WriteFile(path, []byte(greeting), 0o644); err != nil {
		t.Fatal(err)
	}
}
