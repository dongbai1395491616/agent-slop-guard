package skills

import (
	"os"
	"path/filepath"
	"testing"
)

func TestInstallEmbeddedSkills(t *testing.T) {
	for _, target := range []string{"claude", "codex", "cursor"} {
		tmp := t.TempDir()
		written, err := Install(tmp, target, false)
		if err != nil {
			t.Fatalf("Install(%s) failed: %v", target, err)
		}
		if len(written) != 4 {
			t.Fatalf("Install(%s): expected 4 skill files, got %d", target, len(written))
		}
		for _, f := range written {
			if st, err := os.Stat(filepath.Join(tmp, f)); err != nil || st.Size() == 0 {
				t.Fatalf("expected non-empty skill file %s: %v", f, err)
			}
		}
		// Second install without overwrite must skip existing files
		again, err := Install(tmp, target, false)
		if err != nil || len(again) != 0 {
			t.Fatalf("expected 0 written without overwrite, got %d (err=%v)", len(again), err)
		}
		// With overwrite=true must rewrite all 4 files
		rewritten, err := Install(tmp, target, true)
		if err != nil || len(rewritten) != 4 {
			t.Fatalf("expected 4 rewritten with overwrite, got %d (err=%v)", len(rewritten), err)
		}
	}

	if _, err := Install(filepath.Join(t.TempDir(), "x"), "invalid-target", false); err == nil {
		t.Fatal("expected error for unsupported skill target")
	}
}
