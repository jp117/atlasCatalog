import PyPDF2
import datetime
import os

# Hardcoded mapping: (source page in new PDF, destination page in new file)
# All destination pages are in ascending order, so we just need the source pages in order.
PAGE_MAPPING = [
    151, 226, 251, 276, 301, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 63, 64
]

# Adjust for 0-based indexing in PyPDF2
PAGE_MAPPING = [p - 1 for p in PAGE_MAPPING]

def main():
    print("Enter the filename of the PDF with the new information (e.g., Atlas-MM-DD-YY.pdf):")
    new_pdf_filename = input().strip()
    if not os.path.isfile(new_pdf_filename):
        print(f"File '{new_pdf_filename}' not found.")
        return

    # Open the new PDF
    with open(new_pdf_filename, 'rb') as infile:
        reader = PyPDF2.PdfReader(infile)
        writer = PyPDF2.PdfWriter()

        # Check that all pages exist
        num_pages = len(reader.pages)
        for p in PAGE_MAPPING:
            if p < 0 or p >= num_pages:
                print(f"Error: Page {p+1} does not exist in {new_pdf_filename} (PDF has {num_pages} pages).")
                return

        # Add pages in the specified order
        for p in PAGE_MAPPING:
            writer.add_page(reader.pages[p])

        # Output filename: Atlas Catalog m-d-yy.pdf
        today = datetime.datetime.now().strftime('%-m-%-d-%y') if os.name != 'nt' else datetime.datetime.now().strftime('%#m-%#d-%y')
        output_filename = f"Atlas Catalog {today}.pdf"
        with open(output_filename, 'wb') as outfile:
            writer.write(outfile)
        print(f"New catalog created: {output_filename}")

if __name__ == "__main__":
    main() 