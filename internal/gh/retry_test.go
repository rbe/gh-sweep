// id: ADR-0001

package gh

import (
	"os"
	"path/filepath"
	"testing"
)

func TestReadRetriesAfterServerError(t *testing.T) {
	root := t.TempDir()
	script := "#!/bin/sh\n" +
		"if [ ! -e \"" + filepath.Join(root, "seen") + "\" ]; then : > \"" + filepath.Join(root, "seen") + "\"; echo 'HTTP 502' >&2; exit 1; fi\n" +
		"echo ok\n"
	if err := os.WriteFile(filepath.Join(root, "gh"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", root+string(os.PathListSeparator)+os.Getenv("PATH"))
	out, err := runGH("api", "user")
	if err != nil || out != "ok\n" {
		t.Fatalf("out=%q err=%v", out, err)
	}
}
