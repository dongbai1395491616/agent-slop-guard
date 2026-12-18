package gitdiff

import "testing"

func TestParseUnifiedDiffTracksAddedLines(t *testing.T) {
	sample := "" +
		"diff --git a/src/foo.py b/src/foo.py\n" +
		"--- a/src/foo.py\n" +
		"+++ b/src/foo.py\n" +
		"@@ -10,0 +11,3 @@\n" +
		"+def newly_added():\n" +
		"+    pass\n" +
		"+    return 1\n" +
		"diff --git a/deleted.py b/deleted.py\n" +
		"--- a/deleted.py\n" +
		"+++ /dev/null\n" +
		"@@ -1,2 +0,0 @@\n" +
		"-old1\n" +
		"-old2\n"

	parsed := ParseUnifiedDiff(sample)
	if len(parsed) != 1 {
		t.Fatalf("expected 1 changed file, got %d: %+v", len(parsed), parsed)
	}
	lines := parsed["src/foo.py"]
	for _, want := range []int{11, 12, 13} {
		if !lines[want] {
			t.Fatalf("expected line %d in diff map, got %+v", want, lines)
		}
	}
}
