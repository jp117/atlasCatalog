package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/pdfcpu/pdfcpu/pkg/api"
)

// Hardcoded mapping: (source page in new PDF, destination page in new file)
// All destination pages are in ascending order, so we just need the source pages in order.
var pageMapping = []int{
	151, 226, 251, 276, 301, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 63, 64,
}

func main() {
	fmt.Println("Enter the filename of the PDF with the new information (e.g., Atlas-MM-DD-YY.pdf):")
	reader := bufio.NewReader(os.Stdin)
	input, _ := reader.ReadString('\n')
	input = strings.TrimSpace(input)
	if input == "" {
		fmt.Println("File '' not found.")
		return
	}

	info, err := os.Stat(input)
	if err != nil {
		fmt.Printf("File '%s' not found.\n", input)
		return
	}
	if info.IsDir() {
		fmt.Printf("File '%s' is a directory.\n", input)
		return
	}

	pageCount, err := api.PageCountFile(input)
	if err != nil {
		fmt.Printf("Error reading '%s': %v\n", input, err)
		return
	}

	for _, p := range pageMapping {
		if p < 1 || p > pageCount {
			fmt.Printf("Error: Page %d does not exist in %s (PDF has %d pages).\n", p, input, pageCount)
			return
		}
	}

	selectedPages := make([]string, len(pageMapping))
	for i, p := range pageMapping {
		selectedPages[i] = strconv.Itoa(p)
	}

	today := time.Now().Format("1-2-06")
	output := fmt.Sprintf("Atlas Catalog %s.pdf", today)

	if err := api.CollectFile(input, output, selectedPages, nil); err != nil {
		fmt.Printf("Error creating catalog: %v\n", err)
		return
	}

	fmt.Printf("New catalog created: %s\n", output)
}
