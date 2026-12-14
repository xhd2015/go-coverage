package line

import (
	"testing"
)

// A trailing newline terminates the last line; it must not be counted as an
// extra one. Every diff previously reported one line too many, and that phantom
// line inflated a coverage denominator with a line that has no source token.
func TestDiff_lineCountExcludesTrailingNewline(t *testing.T) {
	tests := []struct {
		name    string
		content string
		want    int
	}{
		{"trailing newline", "a\nb\n", 2},
		{"no trailing newline", "a\nb", 2},
		{"single line with newline", "a\n", 1},
		{"single line without newline", "a", 1},
		{"empty", "", 0},
		{"only newline", "\n", 1},
		{"blank line in the middle", "a\n\nb\n", 3},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := len(splitLines(tt.content)); got != tt.want {
				t.Fatalf("splitLines(%q) = %d lines, want %d", tt.content, got, tt.want)
			}
		})
	}
}

// The count and the slice handed to the differ must agree: a mismatch would make
// ForeachLineMapping walk past the last real line.
func TestDiff_countsMatchContent(t *testing.T) {
	newContent := "class A {\n  void f() {}\n}\n"
	oldContent := "class A {\n}\n"

	changes, err := Diff(newContent, oldContent)
	if err != nil {
		t.Fatalf("Diff: %v", err)
	}
	if changes.NewLineCount != 3 {
		t.Errorf("NewLineCount = %d, want 3 (the file has 3 real lines)", changes.NewLineCount)
	}
	if changes.OldLineCount != 2 {
		t.Errorf("OldLineCount = %d, want 2", changes.OldLineCount)
	}
}

// No change must produce no changes at all, and still report the real line count.
func TestDiff_identicalContent(t *testing.T) {
	content := "a\nb\nc\n"
	changes, err := Diff(content, content)
	if err != nil {
		t.Fatalf("Diff: %v", err)
	}
	if changes.NewLineCount != 3 {
		t.Errorf("NewLineCount = %d, want 3", changes.NewLineCount)
	}
	if len(changes.Changes) != 0 {
		t.Errorf("identical content produced %d changes: %+v", len(changes.Changes), changes.Changes)
	}
}
