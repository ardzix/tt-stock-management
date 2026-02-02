package importdata

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"io"
	"mime/multipart"
	"path/filepath"
	"strings"

	"github.com/xuri/excelize/v2"
)

// ReadBulkFile reads a CSV or XLSX file and returns the header row and data rows.
// Header is the first row; rows are the rest (data only).
// Supported extensions: .csv, .xlsx
func ReadBulkFile(file *multipart.FileHeader) (header []string, rows [][]string, err error) {
	ext := strings.ToLower(filepath.Ext(file.Filename))
	switch ext {
	case ".csv":
		return readCSV(file)
	case ".xlsx":
		return readXLSX(file)
	default:
		return nil, nil, fmt.Errorf("unsupported file type: %s (use .csv or .xlsx)", ext)
	}
}

func readCSV(file *multipart.FileHeader) (header []string, rows [][]string, err error) {
	src, err := file.Open()
	if err != nil {
		return nil, nil, fmt.Errorf("failed to open file: %w", err)
	}
	defer src.Close()

	reader := csv.NewReader(src)
	reader.TrimLeadingSpace = true

	header, err = reader.Read()
	if err != nil {
		if err == io.EOF {
			return nil, nil, fmt.Errorf("file is empty")
		}
		return nil, nil, fmt.Errorf("failed to read CSV header: %w", err)
	}

	for {
		record, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, nil, fmt.Errorf("failed to read CSV row: %w", err)
		}
		rows = append(rows, record)
	}

	return header, rows, nil
}

func readXLSX(file *multipart.FileHeader) (header []string, rows [][]string, err error) {
	src, err := file.Open()
	if err != nil {
		return nil, nil, fmt.Errorf("failed to open file: %w", err)
	}
	defer src.Close()

	data, err := io.ReadAll(src)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to read file: %w", err)
	}

	f, err := excelize.OpenReader(bytes.NewReader(data))
	if err != nil {
		return nil, nil, fmt.Errorf("failed to open XLSX: %w", err)
	}
	defer f.Close()

	sheetName := f.GetSheetName(0)
	if sheetName == "" {
		return nil, nil, fmt.Errorf("XLSX has no sheets")
	}

	allRows, err := f.GetRows(sheetName)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to read sheet: %w", err)
	}

	if len(allRows) == 0 {
		return nil, nil, fmt.Errorf("file is empty")
	}

	header = allRows[0]
	// Normalize header: trim spaces
	for i := range header {
		header[i] = strings.TrimSpace(header[i])
	}

	rows = make([][]string, 0, len(allRows)-1)
	for i := 1; i < len(allRows); i++ {
		row := allRows[i]
		// Pad row to header length so record[idx] is safe
		for len(row) < len(header) {
			row = append(row, "")
		}
		// Trim each cell
		for j := range row {
			row[j] = strings.TrimSpace(row[j])
		}
		rows = append(rows, row)
	}

	return header, rows, nil
}
