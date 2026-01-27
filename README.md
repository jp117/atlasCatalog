# Atlas Catalog PDF Page Rebuilder (Go)

This program creates a new Atlas Catalog PDF by selecting and reordering specific pages from a source PDF (e.g., `Atlas-MM-DD-YY.pdf`) according to a hardcoded mapping. The output is saved as `Atlas Catalog m-d-yy.pdf` (with today's date).

## Requirements
- Go 1.21+
- [pdfcpu](https://github.com/pdfcpu/pdfcpu)

## Setup

1. **Clone or download this repository.**

2. **Open a terminal in the project directory.**

## Usage

1. Place your source PDF (e.g., `Atlas-MM-DD-YY.pdf`) in the project directory.

2. Run the script:
   ```sh
   go run .
   ```

3. When prompted, enter the filename of the PDF with the new information (e.g., `Atlas-MM-DD-YY.pdf`).

4. The script will create a new PDF named `Atlas Catalog m-d-yy.pdf` (with today's date) in the same directory.

## Notes
- The page mapping is hardcoded in `main.go`. If you need to change which pages are selected or their order, edit the `pageMapping` list in the program.
- The program checks that all required pages exist in the source PDF before creating the new file.
