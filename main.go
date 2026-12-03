package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"time"

	"os/exec"
	"strings"

	"github.com/pdfcpu/pdfcpu/pkg/api"
	"runtime"
)

// Hardcoded mapping: (source page in new PDF, destination page in new file)
// All destination pages are in ascending order, so we just need the source pages in order.
var pageMapping = []int{
	151, 226, 251, 252, 276, 301, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 63, 64,
}

const excelConversionTimeout = 2 * time.Minute

func main() {
	excelFile, err := findLatestExcel()
	if err != nil {
		fmt.Println(err.Error())
		return
	}

	dateStr, err := extractDate(excelFile)
	if err != nil {
		fmt.Println(err.Error())
		return
	}

	output := fmt.Sprintf("Atlas Catalog %s.pdf", dateStr)

	if err := buildPDFFromExcel(excelFile, output); err != nil {
		fmt.Printf("Error creating catalog: %v\n", err)
		return
	}

	fmt.Printf("Using Excel file: %s\n", excelFile)
	fmt.Printf("New catalog created: %s\n", output)
}

func findLatestExcel() (string, error) {
	entries, err := os.ReadDir(".")
	if err != nil {
		return "", fmt.Errorf("Error reading directory: %v", err)
	}

	var latestName string
	var latestTime time.Time
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		if !strings.HasPrefix(name, "ATLAS") {
			continue
		}
		ext := strings.ToLower(filepath.Ext(name))
		if ext != ".xlsx" && ext != ".xls" {
			continue
		}
		info, infoErr := entry.Info()
		if infoErr != nil {
			continue
		}
		if latestName == "" || info.ModTime().After(latestTime) {
			latestName = name
			latestTime = info.ModTime()
		}
	}

	if latestName == "" {
		return "", fmt.Errorf("No Excel files found starting with 'ATLAS' in the current directory.")
	}
	return latestName, nil
}

func extractDate(filename string) (string, error) {
	re := regexp.MustCompile(`\d{2}-\d{2}-\d{2}`)
	match := re.FindString(filename)
	if match == "" {
		return "", fmt.Errorf("No date (MM-DD-YY) found in Excel filename: %s", filename)
	}
	return match, nil
}

func buildPDFFromExcel(excelFile, output string) error {
	tmpDir, err := os.MkdirTemp("", "atlas-catalog-*")
	if err != nil {
		return fmt.Errorf("Error creating temp dir: %v", err)
	}
	defer func() {
		_ = os.RemoveAll(tmpDir)
	}()

	base := strings.TrimSuffix(filepath.Base(excelFile), filepath.Ext(excelFile))

	converted, err := convertWithWindowsExcel(excelFile, tmpDir, base)
	if err != nil {
		var fallbackErr error
		converted, fallbackErr = convertWithLibreOffice(excelFile, tmpDir, base)
		if fallbackErr != nil {
			return fmt.Errorf("%v\nLibreOffice fallback failed: %v", err, fallbackErr)
		}
	}

	if err := reorderPDFPages(converted, output); err != nil {
		return err
	}

	return nil
}

func findConvertedPDF(dir, base string) (string, error) {
	candidates := []string{
		filepath.Join(dir, base+".pdf"),
		filepath.Join(dir, base+".PDF"),
	}
	for _, name := range candidates {
		if info, err := os.Stat(name); err == nil && !info.IsDir() {
			return name, nil
		}
	}
	return "", fmt.Errorf("Converted PDF not found for %s", base)
}

func convertWithWindowsExcel(excelFile, outDir, base string) (string, error) {
	psPath, err := findPowerShell()
	if err != nil {
		return "", err
	}

	absPath, err := filepath.Abs(excelFile)
	if err != nil {
		return "", fmt.Errorf("Error resolving path for '%s': %v", excelFile, err)
	}

	intermediate := filepath.Join(outDir, base+".pdf")
	absOutput, err := filepath.Abs(intermediate)
	if err != nil {
		return "", fmt.Errorf("Error resolving output path for '%s': %v", intermediate, err)
	}

	winPath := absPath
	if runtime.GOOS != "windows" {
		winPath, err = wslPathToWindows(absPath)
		if err != nil {
			return "", err
		}
	}

	winOutput := absOutput
	if runtime.GOOS != "windows" {
		winOutput, err = wslPathToWindows(absOutput)
		if err != nil {
			return "", err
		}
	}

	psExcel := escapePowerShellString(winPath)
	psOutput := escapePowerShellString(winOutput)
	psScript := strings.Join([]string{
		"$ErrorActionPreference = 'Stop'",
		"$xl = $null",
		"$wb = $null",
		"$xl = New-Object -ComObject Excel.Application",
		"$xl.Visible = $false",
		"$xl.DisplayAlerts = $false",
		"$xl.EnableEvents = $false",
		"try {",
		"$wb = $xl.Workbooks.Open('" + psExcel + "', 0, $true)",
		"$wb.ExportAsFixedFormat(0, '" + psOutput + "')",
		"} finally {",
		"if ($wb -ne $null) { $wb.Close($false); [void][System.Runtime.InteropServices.Marshal]::FinalReleaseComObject($wb) }",
		"if ($xl -ne $null) { $xl.Quit(); [void][System.Runtime.InteropServices.Marshal]::FinalReleaseComObject($xl) }",
		"[GC]::Collect()",
		"[GC]::WaitForPendingFinalizers()",
		"}",
		"if (-not (Test-Path '" + psOutput + "')) { throw 'Export failed: output file not found.' }",
	}, "; ")

	ctx, cancel := context.WithTimeout(context.Background(), excelConversionTimeout)
	defer cancel()

	cmd := exec.CommandContext(ctx, psPath, "-NoProfile", "-Command", psScript)
	if outputBytes, err := cmd.CombinedOutput(); err != nil {
		if ctx.Err() == context.DeadlineExceeded {
			return "", fmt.Errorf("Windows Excel conversion timed out after %s. A hidden Excel prompt or stuck Excel process may be blocking export", excelConversionTimeout)
		}
		return "", fmt.Errorf("Windows Excel conversion failed: %v\n%s", err, strings.TrimSpace(string(outputBytes)))
	}

	if _, err := os.Stat(absOutput); err != nil {
		return "", fmt.Errorf("Windows Excel conversion did not produce '%s'", absOutput)
	}
	return absOutput, nil
}

func convertWithLibreOffice(excelFile, outDir, base string) (string, error) {
	sofficePath, err := exec.LookPath("soffice")
	if err != nil {
		return "", fmt.Errorf("LibreOffice not found (soffice). Install it or add it to PATH.")
	}

	convertCmd := exec.Command(
		sofficePath,
		"--headless",
		"--nologo",
		"--nolockcheck",
		"--nodefault",
		"--norestore",
		"--convert-to",
		"pdf:calc_pdf_Export",
		"--outdir",
		outDir,
		excelFile,
	)
	if outputBytes, err := convertCmd.CombinedOutput(); err != nil {
		return "", fmt.Errorf("LibreOffice conversion failed: %v\n%s", err, strings.TrimSpace(string(outputBytes)))
	}

	converted, err := findConvertedPDF(outDir, base)
	if err != nil {
		return "", err
	}
	return converted, nil
}

func findPowerShell() (string, error) {
	candidates := []string{"powershell.exe", "powershell", "pwsh.exe", "pwsh"}
	for _, name := range candidates {
		if path, err := exec.LookPath(name); err == nil {
			return path, nil
		}
	}
	return "", fmt.Errorf("PowerShell not found (powershell.exe/pwsh). Ensure it is on PATH.")
}

func wslPathToWindows(path string) (string, error) {
	cmd := exec.Command("wslpath", "-w", path)
	output, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("Error converting path to Windows format: %v", err)
	}
	return strings.TrimSpace(string(output)), nil
}

func escapePowerShellString(value string) string {
	return strings.ReplaceAll(value, "'", "''")
}

func reorderPDFPages(inputPDF, output string) error {
	pageCount, err := api.PageCountFile(inputPDF)
	if err != nil {
		return fmt.Errorf("Error reading '%s': %v", inputPDF, err)
	}

	for _, p := range pageMapping {
		if p < 1 || p > pageCount {
			return fmt.Errorf("Error: Page %d does not exist in %s (PDF has %d pages).", p, inputPDF, pageCount)
		}
	}

	selectedPages := make([]string, len(pageMapping))
	for i, p := range pageMapping {
		selectedPages[i] = strconv.Itoa(p)
	}

	if err := api.CollectFile(inputPDF, output, selectedPages, nil); err != nil {
		return fmt.Errorf("Error creating catalog: %v", err)
	}
	return nil
}
