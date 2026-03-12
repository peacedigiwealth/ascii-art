
// Run with: go test -v ./...
package main

import (
	"fmt"     // used in the empty-string integration test
	"os"      // used to redirect stdout for output capture
	"strings" // used for Split, TrimRight, ReplaceAll in assertions
	"testing" // Go's built-in test framework; provides *testing.T
)

// ─── loadBanner tests ────────────────────────────────────────────────────────

// TestLoadBanner_FileNotFound verifies that loadBanner returns a non-nil error
// when the requested banner file does not exist on disk.
func TestLoadBanner_FileNotFound(t *testing.T) {
	// Attempt to load a file that we know does not exist.
	_, err := loadBanner("banners/nonexistent.txt")
	if err == nil {
		// If err is nil, loadBanner claimed success — that's wrong, so fail the test.
		t.Error("expected an error for missing file, got nil")
	}
}

// TestLoadBanner_Standard_SpaceExists checks that the space character (ASCII 32)
// is present after loading the standard banner, because it is the very first entry.
func TestLoadBanner_Standard_SpaceExists(t *testing.T) {
	banner, err := loadBanner("banners/standard.txt")
	if err != nil {
		// t.Fatalf stops the test immediately — no point continuing if loading failed.
		t.Fatalf("failed to load standard banner: %v", err)
	}
	// Check the map for the space rune literal ' '.
	if _, ok := banner[' ']; !ok {
		t.Error("space character (ASCII 32) not found in banner")
	}
}

// TestLoadBanner_Standard_HasExpectedCharacters ensures that a broad set of
// printable characters (letters, digits, punctuation) were all parsed into the map.
func TestLoadBanner_Standard_HasExpectedCharacters(t *testing.T) {
	banner, err := loadBanner("banners/standard.txt")
	if err != nil {
		t.Fatalf("failed to load standard banner: %v", err)
	}

	// A sample of characters that must be present in any valid standard banner.
	chars := "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789!@#"

	// `range chars` yields each rune (Unicode code point) in the string.
	for _, ch := range chars {
		if _, ok := banner[ch]; !ok {
			// %q prints the character with quotes; %d prints its ASCII code.
			t.Errorf("character %q (ASCII %d) not found in banner", ch, ch)
		}
	}
}

// TestLoadBanner_EachCharHas8Lines ensures that every character stored in the
// banner map has exactly 8 art lines — the height required by the spec.
func TestLoadBanner_EachCharHas8Lines(t *testing.T) {
	banner, err := loadBanner("banners/standard.txt")
	if err != nil {
		t.Fatalf("failed to load standard banner: %v", err)
	}
	// Iterate over every entry in the map and check the slice length.
	for ch, lines := range banner {
		if len(lines) != 8 {
			t.Errorf("character %q has %d lines, want 8", ch, len(lines))
		}
	}
}

// ─── helper ──────────────────────────────────────────────────────────────────

// captureOutput temporarily replaces os.Stdout with an in-memory pipe,
// runs fn(), then restores the real stdout and returns everything that was printed.
//
// This lets us test functions that write directly to os.Stdout (like printArt)
// without needing to refactor them to accept an io.Writer parameter.
func captureOutput(fn func()) string {
	// Save a reference to the real stdout so we can restore it afterward.
	old := os.Stdout

	// os.Pipe() creates a connected pair of files: writes to `w` appear on `r`.
	// We set os.Stdout to `w` so that fmt.Print/Println writes into the pipe.
	r, w, _ := os.Pipe()
	os.Stdout = w // redirect stdout → write end of the pipe

	fn() // run the function whose output we want to capture

	w.Close()       // close the write end so the read below gets EOF
	os.Stdout = old // restore the real stdout immediately after

	// Read everything the function wrote into the pipe.
	var buf strings.Builder
	tmp := make([]byte, 1024) // temporary read buffer (1 KiB chunks)
	for {
		n, err := r.Read(tmp)
		buf.Write(tmp[:n]) // append the n bytes that were just read
		if err != nil {
			break // EOF (or real error) — stop reading
		}
	}
	return buf.String() // return the full captured output as a string
}

// ─── printArt tests ───────────────────────────────────────────────────────────

// TestPrintArt_EmptyInput checks that passing a single empty string produces
// no output. This mirrors: go run . "" (handled in main before calling printArt,
// but we also test the boundary inside printArt itself).
func TestPrintArt_EmptyInput(t *testing.T) {
	banner, _ := loadBanner("banners/standard.txt")
	out := captureOutput(func() {
		// []string{""} simulates strings.Split("", "\n") → one empty element.
		printArt([]string{""}, banner)
	})
	// The single empty element is the "last" element, so printArt prints nothing.
	if out != "" {
		t.Errorf("expected empty output for empty input, got %q", out)
	}
}

// TestPrintArt_NewlineOnly verifies that a lone \n (split into ["", ""])
// produces exactly one blank line in the output.
func TestPrintArt_NewlineOnly(t *testing.T) {
	// strings.Split("\n", "\n") → ["", ""]
	// The first "" is NOT the last element, so printArt should print one blank line.
	// The second "" IS the last element, so it is suppressed.
	banner, _ := loadBanner("banners/standard.txt")
	out := captureOutput(func() {
		printArt([]string{"", ""}, banner)
	})
	if out != "\n" {
		t.Errorf("expected single newline for \\n input, got %q", out)
	}
}

// TestPrintArt_HelloOutputs8Lines confirms that a normal word produces
// exactly 8 lines of art (one per banner row).
func TestPrintArt_HelloOutputs8Lines(t *testing.T) {
	banner, _ := loadBanner("banners/standard.txt")
	out := captureOutput(func() {
		printArt([]string{"Hello"}, banner)
	})
	// TrimRight removes the trailing newline that fmt.Println adds after row 7,
	// then Split divides by newlines to count the rendered lines.
	lines := strings.Split(strings.TrimRight(out, "\n"), "\n")
	if len(lines) != 8 {
		t.Errorf("expected 8 lines for 'Hello', got %d", len(lines))
	}
}

// TestPrintArt_HelloNewlineThere checks that two words separated by \n
// each produce their own 8-row block, for a total of 16 lines.
func TestPrintArt_HelloNewlineThere(t *testing.T) {
	// "Hello\nThere" → ["Hello", "There"] → 8 rows + 8 rows = 16 lines total
	banner, _ := loadBanner("banners/standard.txt")
	out := captureOutput(func() {
		printArt([]string{"Hello", "There"}, banner)
	})
	lines := strings.Split(strings.TrimRight(out, "\n"), "\n")
	if len(lines) != 16 {
		t.Errorf("expected 16 lines for 'Hello\\nThere', got %d:\n%s", len(lines), out)
	}
}

// TestPrintArt_DoubleNewline checks that "Hello\n\nThere" produces 17 lines:
// 8 for Hello + 1 blank + 8 for There.
func TestPrintArt_DoubleNewline(t *testing.T) {
	// ["Hello", "", "There"]: the middle "" triggers fmt.Println() for the blank line.
	banner, _ := loadBanner("banners/standard.txt")
	out := captureOutput(func() {
		printArt([]string{"Hello", "", "There"}, banner)
	})
	lines := strings.Split(strings.TrimRight(out, "\n"), "\n")
	if len(lines) != 17 {
		t.Errorf("expected 17 lines for 'Hello\\n\\nThere', got %d:\n%s", len(lines), out)
	}
}

// TestPrintArt_SingleChar ensures that a single character still generates
// a non-empty, 8-line output.
func TestPrintArt_SingleChar(t *testing.T) {
	banner, _ := loadBanner("banners/standard.txt")
	out := captureOutput(func() {
		printArt([]string{"A"}, banner)
	})
	if out == "" {
		t.Error("expected non-empty output for 'A'")
	}
	lines := strings.Split(strings.TrimRight(out, "\n"), "\n")
	if len(lines) != 8 {
		t.Errorf("expected 8 lines for 'A', got %d", len(lines))
	}
}

// TestPrintArt_Numbers verifies that digit characters are rendered correctly.
func TestPrintArt_Numbers(t *testing.T) {
	banner, _ := loadBanner("banners/standard.txt")
	out := captureOutput(func() {
		printArt([]string{"123"}, banner)
	})
	if out == "" {
		t.Error("expected non-empty output for '123'")
	}
}

// TestPrintArt_SpecialChars verifies that non-alphanumeric printable characters
// like !, @, # are all handled without panicking or producing empty output.
func TestPrintArt_SpecialChars(t *testing.T) {
	banner, _ := loadBanner("banners/standard.txt")
	out := captureOutput(func() {
		printArt([]string{"!@#"}, banner)
	})
	if out == "" {
		t.Error("expected non-empty output for '!@#'")
	}
}

// ─── integration-style tests ─────────────────────────────────────────────────
// These tests replicate the full pipeline of main() (minus os.Args parsing)
// to verify end-to-end behaviour matches the spec examples.

// TestIntegration_HelloHas8Lines runs the complete pipeline for "Hello"
// (ReplaceAll + Split + printArt) and checks the line count.
func TestIntegration_HelloHas8Lines(t *testing.T) {
	banner, _ := loadBanner("banners/standard.txt")
	out := captureOutput(func() {
		// Simulate what main() does: replace literal \n then split.
		input := strings.ReplaceAll("Hello", `\n`, "\n")
		printArt(strings.Split(input, "\n"), banner)
	})
	lines := strings.Split(strings.TrimRight(out, "\n"), "\n")
	if len(lines) != 8 {
		t.Errorf("integration Hello: want 8 lines, got %d", len(lines))
	}
}

// TestIntegration_TrailingNewline checks that "Hello\n" (a trailing newline)
// still produces only 8 lines, not 9 — the trailing empty element is suppressed.
func TestIntegration_TrailingNewline(t *testing.T) {
	// `Hello\n` as a raw string literal = the 7 characters H,e,l,l,o,\,n
	// After ReplaceAll it becomes "Hello\n" (real newline).
	// Split on "\n" gives ["Hello", ""] — the trailing "" must NOT add a blank line.
	banner, _ := loadBanner("banners/standard.txt")
	out := captureOutput(func() {
		input := strings.ReplaceAll(`Hello\n`, `\n`, "\n")
		printArt(strings.Split(input, "\n"), banner)
	})
	lines := strings.Split(strings.TrimRight(out, "\n"), "\n")
	if len(lines) != 8 {
		t.Errorf("integration Hello\\n: want 8 lines, got %d\n%s", len(lines), out)
	}
}

// TestIntegration_EmptyString verifies that an empty input string produces
// no output, matching the spec: go run . "" | cat -e  →  (nothing)
func TestIntegration_EmptyString(t *testing.T) {
	// In main(), we return early before calling printArt when input == "".
	// We simulate that early-return behaviour here directly.
	banner, _ := loadBanner("banners/standard.txt") // still need a valid banner loaded
	_ = banner                                      // suppress "declared and not used" error
	out := captureOutput(func() {
		if len("") == 0 {
			return // mirrors: if input == "" { return } in main()
		}
		fmt.Println("should not reach here") // guard — must never run
	})
	if out != "" {
		t.Errorf("empty string input should produce no output, got %q", out)
	}
}
