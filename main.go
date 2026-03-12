
// It reads a string from the command line and prints it as ASCII art
// using a banner file that defines how each character looks across 8 rows.
package main

import (
	"fmt"     // for printing to stdout and stderr
	"os"      // for reading files (os.ReadFile) and CLI args (os.Args)
	"strings" // for ReplaceAll, Split, Repeat
)

func main() {
	// os.Args is a slice of strings holding the command-line arguments.
	// os.Args[0] = the program name (e.g. "./ascii-art")
	// os.Args[1] = the input string the user wants to render
	// os.Args[2] = optional: name of the banner (e.g. "shadow", "thinkertoy")
	// We need at least 2 args (program + input) and at most 3 (program + input + banner).
	if len(os.Args) < 2 || len(os.Args) > 3 {
		// fmt.Fprintln writes to a specific writer; os.Stderr is the error output stream.
		// Errors go to stderr so they don't mix with the program's real output on stdout.
		fmt.Fprintln(os.Stderr, "Usage: go run . <string> [banner]")
		os.Exit(1) // exit with code 1 to signal an error to the shell
	}

	// os.Args[1] is the raw text the user wants to render as ASCII art.
	input := os.Args[1]

	// If no banner name is given, fall back to "standard".
	bannerName := "standard"
	if len(os.Args) == 3 {
		// The user passed a third argument — use it as the banner name.
		bannerName = os.Args[2]
	}

	// Build the file path from the banner name, then load it.
	// e.g. "standard" becomes "banners/standard.txt"
	banner, err := loadBanner("banners/" + bannerName + ".txt")
	if err != nil {
		// %v formats the error value as a string (its .Error() message).
		fmt.Fprintf(os.Stderr, "Error: could not load banner '%s': %v\n", bannerName, err)
		os.Exit(1) // exit with error code so the shell knows something went wrong
	}

	// The spec says: go run . "" produces no output at all, so just return.
	if input == "" {
		return
	}

	// The user types \n as two literal characters (backslash + n) in the terminal.
	// We must convert that two-character sequence into a real newline (ASCII 10).
	// Backtick string `\n` = raw string containing backslash + n (NOT a newline).
	// Double-quoted "\n" = the actual newline character.
	input = strings.ReplaceAll(input, `\n`, "\n")

	// Split the input on real newlines to get each line rendered separately.
	// "Hello\nWorld"   splits into ["Hello", "World"]
	// "Hello\n\nWorld" splits into ["Hello", "", "World"] (empty = blank line)
	lines := strings.Split(input, "\n")

	// Delegate all rendering to printArt.
	printArt(lines, banner)
}

// printArt renders each line of text as 8-row-tall ASCII art.
// lines  - the input text already split on newlines
// banner - a map from rune (character) to its 8 art lines
func printArt(lines []string, banner map[rune][]string) {
	// Iterate over every line of input; each one becomes its own 8-row art block.
	// We need the index `i` to detect whether an empty line is mid-string or trailing.
	for i, line := range lines {
		// An empty string here means there was a \n with nothing after it (or between two \n).
		if line == "" {
			// Only print a blank line when this empty element is NOT the last one.
			// The last element being empty just means a trailing \n was present;
			// printing an extra blank for it would not match the expected spec output.
			if i < len(lines)-1 {
				fmt.Println() // outputs a single blank line (just the newline character)
			}
			continue // skip the 8-row loop below and move to the next element
		}

		// Each character in the banner is exactly 8 rows tall.
		// We loop rows 0 to 7. On each pass we print ONE row from every character
		// side-by-side, building up the full word one horizontal slice at a time.
		for row := 0; row < 8; row++ {
			// `range line` iterates over Unicode code points (runes), not raw bytes.
			// This is correct behaviour for any multi-byte UTF-8 character.
			for _, ch := range line {
				// Look up this character's art in the banner map.
				artLines, ok := banner[ch]
				if !ok {
					// Character not found in the banner (e.g. an emoji or accented letter).
					// Print spaces as wide as the space character for this row,
					// so the rest of the word still lines up correctly.
					fmt.Print(strings.Repeat(" ", len(banner[' '][row])))
					continue // skip to the next character
				}
				// Print only this single row of the character's art.
				// No newline yet — the remaining characters still belong on this line.
				fmt.Print(artLines[row])
			}
			// Finished printing all characters for this row.
			// Newline moves the cursor down so the next row starts on a fresh line.
			fmt.Println()
		}
	}
}

// loadBanner reads an ASCII-art banner file and returns a map of rune -> 8 art lines.
//
// Expected file format (characters run from ASCII 32 ' ' through 126 '~'):
//
//	Line 0:        blank  (the file always opens with an empty line)
//	Lines 1-8:     8 art rows for ' ' (ASCII 32, the space character)
//	Line 9:        blank separator
//	Lines 10-17:   8 art rows for '!' (ASCII 33)
//	Line 18:       blank separator
//	...            9 lines per character (8 art + 1 blank) continuing in ASCII order
func loadBanner(filename string) (map[rune][]string, error) {
	// os.ReadFile opens the file, reads all its contents, and closes it.
	// It returns the data as a []byte and an error (nil on success).
	data, err := os.ReadFile(filename)
	if err != nil {
		// The file doesn't exist or can't be read — return nil and the error.
		return nil, err
	}

	// Cast the byte slice to a string, then normalise Windows line endings.
	// Windows files use "\r\n" (carriage return + newline); we replace those
	// with "\n" only so the subsequent Split works identically on all OS.
	content := strings.ReplaceAll(string(data), "\r\n", "\n")

	// Chop the entire file into individual lines on the newline boundary.
	// "a\nb\nc" becomes the slice ["a", "b", "c"].
	allLines := strings.Split(content, "\n")

	// Create the empty map that will hold rune -> []string (8 art rows).
	banner := make(map[rune][]string)

	// We start assigning characters from ASCII 32 (space ' ').
	// `rune` is Go's alias for int32 and represents a Unicode code point.
	ascii := rune(32)

	// i starts at 1 to skip the blank opening line of the file.
	// We step by 9 each iteration (8 art lines + 1 blank separator line).
	// The guard `i+8 <= len(allLines)` prevents a slice-out-of-bounds panic
	// when we reach the end of the file.
	for i := 1; i+8 <= len(allLines); i += 9 {
		// Slice exactly 8 lines starting at position i.
		// Go slice [start:end] includes index start and excludes index end,
		// so [i : i+8] gives us indices i, i+1, ..., i+7 — exactly 8 elements.
		banner[ascii] = allLines[i : i+8]

		// Advance to the next ASCII character for the next iteration.
		ascii++ // same as: ascii = ascii + 1
	}

	// Return the filled map; nil error means everything succeeded.
	return banner, nil
}
