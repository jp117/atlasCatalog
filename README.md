# Atlas Catalog PDF Page Rebuilder (Go)

This program creates a new Atlas Catalog PDF by printing the latest `ATLAS*.xlsx` spreadsheet to a PDF using Windows Excel (via PowerShell) when available, with a LibreOffice fallback. It then reorders/removes pages using the catalog mapping. The output is saved as `Atlas Catalog MM-DD-YY.pdf`, using the date from the Excel filename. Intermediate files are created in a temporary folder and cleaned up automatically.

## Requirements
- Go 1.21+
- [pdfcpu](https://github.com/pdfcpu/pdfcpu)

## Setup

1. **Clone or download this repository.**

2. **Open a terminal in the project directory.**

## Usage

1. Place your latest Excel file (e.g., `ATLAS-MM-DD-YY.xlsx`) in the project directory.

2. Run the script:
   ```sh
   go run .
   ```

3. The program will find the most recent Excel file that starts with `ATLAS`, extract the date (MM-DD-YY) from its filename, print it to PDF (Windows Excel preferred, LibreOffice fallback), then reorder/delete pages per the catalog mapping.

4. The program will create a new PDF named `Atlas Catalog MM-DD-YY.pdf` in the same directory.

## Windows EXE

To build a clickable Windows executable:

```sh
go build -o atlas-catalog.exe .
```

Then double-click `atlas-catalog.exe` in File Explorer.

## Notes
- If running in WSL and Windows Excel is installed, the tool will use it via `powershell.exe`.
- Otherwise, LibreOffice must be installed and `soffice` must be available on PATH.
- Page selection and ordering are hardcoded in `main.go`.
