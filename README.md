# ascii-art

A simple Go program that turns normal text into ASCII art using banner files.

ASCII art means drawing letters using characters like _, |, and #.

For example:

Input:

Hello

Output (example):

 _   _          _ 
| | | |   ___  | |
| |_| |  / _ \ | |
|  _  | |  __/ | |
|_| |_|  \___| |_|

# Project Structure

ascii-art/
├── main.go            ← Main program (runs everything)
├── main_test.go       ← Tests to check if the program works
├── go.mod             ← Go module configuration
└── banners/
    ├── standard.txt   ← Default banner file
    ├── shadow.txt     ← Shadow style banner
    └── thinkertoy.txt ← Thinkertoy style banner

# Explanation:

main.go → contains the main logic of the program

main_test.go → contains automated tests

go.mod → tells Go how the project is structured

banners/ → folder that contains ASCII art font files

# How to Run the Program

1. Print ASCII art using the default banner
go run . "Hello"
2. Choose a different banner style
go run . "Hello" shadow

or

go run . "Hello" thinkertoy
3. If the input is empty
go run . ""

The program prints nothing.

4. Print multiple lines

You can use \n to create a new line.

go run . "Hello\nWorld"

Output will display Hello and World on separate ASCII-art lines.

5. Create a blank line between words
go run . "Hello\n\nWorld"

This prints a blank line between the two ASCII-art words.

How to Test the Program

Run all tests with:

go test ./...

For more detailed test output:

go test -v ./...

The tests will confirm that the program behaves correctly.

# How the Program Works (Step by Step)

**1. Understanding the Banner File**

A banner file stores the ASCII art for every printable character.

Each character is drawn using 8 lines of text.

**Example structure inside the banner file:**

(blank line)

(space character → 8 lines)

(blank line)

(! character → 8 lines)

(blank line)

(" character → 8 lines)

...

**Characters are stored in order of ASCII codes:**

ASCII 32 → space
ASCII 33 → !
ASCII 34 → "
...
ASCII 126 → ~

**2. Loading the Banner File (loadBanner)**

**Function:**

func loadBanner(filename string) (map[rune][]string, error)

What this function does:

Reads the banner file

Splits the file into individual lines

Groups the lines into blocks of 8 (one block per character)

Stores them inside a map

**Example map structure:**

'H' → [line1, line2, line3, ... line8]
'e' → [line1, line2, line3, ... line8]
'l' → [line1, line2, line3, ... line8]

This allows the program to quickly find the ASCII art for each letter.

**3. Preparing the Input Text**

The program must convert typed newline symbols into real newlines.

Example:

User input:

Hello\nWorld

**This is actually two characters:**

\  and  n

So we convert it using:

strings.ReplaceAll(input, `\n`, "\n")

Then we split the text into lines:

lines := strings.Split(input, "\n")

Now each line can be processed separately.

**4. Printing the ASCII Art (printArt)**

To print the ASCII art, the program does the following:

Process one input line at a time

Each character has 8 lines of art

The program prints row by row

Example word:

Hi

Each character has 8 rows:

Row 0 → top of H + top of i
Row 1 → next row of H + next row of i
Row 2 → ...
Row 7 → bottom row

The result forms the full ASCII-art word.

**Important Go Concepts Used**

Concept	Where it appears	What it does
os.ReadFile	loadBanner	Reads the banner file
strings.Split	loadBanner, main	Splits text into pieces
strings.ReplaceAll	main	Replaces text patterns
map[rune][]string	loadBanner	Stores ASCII art for each character
os.Args	main	Reads command line input
fmt.Print / Println	printArt	Prints ASCII art
range	printArt	Loops through characters correctly
os.Stderr	main	Prints errors
Getting the Banner Files

**Download the official banner files from:**

https://github.com/01-edu/public/tree/master/subjects/ascii-art

You need these files:

standard.txt
shadow.txt
thinkertoy.txt

Place them inside the banners/ folder.
