# Atlas Catalog PDF Page Rebuilder

This script creates a new Atlas Catalog PDF by selecting and reordering specific pages from a source PDF (e.g., `Atlas-MM-DD-YY.pdf`) according to a hardcoded mapping. The output is saved as `Atlas Catalog m-d-yy.pdf` (with today's date).

## Requirements
- Python 3 (installed and accessible via `py` command)
- [PyPDF2](https://pypi.org/project/PyPDF2/)
- Git Bash (for running commands on Windows)

## Setup

1. **Clone or download this repository.**

2. **Open Git Bash in the project directory.**

3. **Create a virtual environment:**
   ```sh
   py -m venv venv
   ```

4. **Activate the virtual environment:**
   ```sh
   source venv/Scripts/activate
   ```

5. **Install dependencies:**
   ```sh
   pip install PyPDF2
   ```

## Usage

1. Place your source PDF (e.g., `Atlas-MM-DD-YY.pdf`) in the project directory.

2. Run the script:
   ```sh
   py main.py
   ```

3. When prompted, enter the filename of the PDF with the new information (e.g., `Atlas-MM-DD-YY.pdf`).

4. The script will create a new PDF named `Atlas Catalog m-d-yy.pdf` (with today's date) in the same directory.

## Notes
- The page mapping is hardcoded in `main.py`. If you need to change which pages are selected or their order, edit the `PAGE_MAPPING` list in the script.
- The script checks that all required pages exist in the source PDF before creating the new file.
- To deactivate the virtual environment when finished, run:
  ```sh
  deactivate
  ```
