package imports

import (
	"context"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/xuri/excelize/v2"
)

type ParsedWorkbook struct {
	SheetName    string
	ExtraHeaders []string
	Rows         []RawSourceRow
}

const (
	maxWorkbookUnzipBytes = 64 << 20 // 64 MiB uncompressed archive cap
	maxWorkbookXMLBytes   = 32 << 20 // 32 MiB per XML part cap
	maxWorkbookRows       = 100_000
)

func ParseWorkbook(ctx context.Context, r io.Reader) (ParsedWorkbook, error) {
	f, err := excelize.OpenReader(r, excelize.Options{
		UnzipSizeLimit:    maxWorkbookUnzipBytes,
		UnzipXMLSizeLimit: maxWorkbookXMLBytes,
	})
	if err != nil {
		return ParsedWorkbook{}, fmt.Errorf("open xlsx workbook: %w", err)
	}
	defer func() { _ = f.Close() }()

	sheetList := f.GetSheetList()
	if len(sheetList) == 0 {
		return ParsedWorkbook{}, errors.New("workbook contains no worksheets")
	}

	// Prefer Sheet1 if present with valid headers; otherwise scan sheets for matching header signature.
	selectedSheet, headerIdx, extraHeaders, err := selectWorksheet(f, sheetList)
	if err != nil {
		return ParsedWorkbook{}, err
	}

	rowsIter, err := f.Rows(selectedSheet)
	if err != nil {
		return ParsedWorkbook{}, fmt.Errorf("read rows from %q: %w", selectedSheet, err)
	}
	defer func() { _ = rowsIter.Close() }()

	var parsedRows []RawSourceRow
	rowNum := 0
	for rowsIter.Next() {
		if err := ctx.Err(); err != nil {
			return ParsedWorkbook{}, err
		}
		rowNum++
		if rowNum > maxWorkbookRows {
			return ParsedWorkbook{}, fmt.Errorf("workbook exceeds maximum supported rows (%d)", maxWorkbookRows)
		}
		if rowNum == 1 {
			continue // header row already mapped
		}

		cols, err := rowsIter.Columns(excelize.Options{RawCellValue: true})
		if err != nil {
			return ParsedWorkbook{}, fmt.Errorf("read row %d: %w", rowNum, err)
		}
		if isCompletelyBlankRow(cols) {
			continue
		}

		parsedRows = append(parsedRows, RawSourceRow{
			RowNumber:       rowNum,
			Production:      cellAt(cols, headerIdx["Production"]),
			ItemNumber:      cellAt(cols, headerIdx["Item number"]),
			Text:            cellAt(cols, headerIdx["Text"]),
			Quantity:        cellAt(cols, headerIdx["Quantity"]),
			Status:          cellAt(cols, headerIdx["Status"]),
			RemainStatus:    cellAt(cols, headerIdx["Remain status"]),
			Pool:            cellAt(cols, headerIdx["Pool"]),
			WorkCenter:      cellAt(cols, headerIdx["Work center"]),
			ProductionBatch: cellAt(cols, headerIdx["Production Batch"]),
			ScheduleDate:    cellAt(cols, headerIdx["Schedule date"]),
			ModuleID:        cellAt(cols, headerIdx["ModuleID"]),
			ItemName:        cellAt(cols, headerIdx["Item name"]),
		})
	}
	if err := rowsIter.Error(); err != nil {
		return ParsedWorkbook{}, fmt.Errorf("iterate worksheet %q: %w", selectedSheet, err)
	}

	return ParsedWorkbook{
		SheetName:    selectedSheet,
		ExtraHeaders: extraHeaders,
		Rows:         parsedRows,
	}, nil
}

func selectWorksheet(f *excelize.File, sheetList []string) (string, HeaderIndex, []string, error) {
	candidates := make([]string, 0, len(sheetList))
	for _, s := range sheetList {
		if s == "Sheet1" {
			candidates = append([]string{s}, candidates...)
		} else {
			candidates = append(candidates, s)
		}
	}

	var firstMissing []string
	for _, sheet := range candidates {
		rowsIter, err := f.Rows(sheet)
		if err != nil {
			continue
		}
		var headerCols []string
		if rowsIter.Next() {
			headerCols, _ = rowsIter.Columns(excelize.Options{RawCellValue: true})
		}
		_ = rowsIter.Close()

		idx, missing, extra := MapHeaders(headerCols)
		if len(missing) == 0 {
			return sheet, idx, extra, nil
		}
		if len(firstMissing) == 0 {
			firstMissing = missing
		}
	}

	return "", nil, nil, fmt.Errorf("missing required headers: %s", strings.Join(firstMissing, ", "))
}

func cellAt(cols []string, idx int) string {
	if idx < 0 || idx >= len(cols) {
		return ""
	}
	return cols[idx]
}

func isCompletelyBlankRow(cols []string) bool {
	for _, c := range cols {
		if strings.TrimSpace(c) != "" {
			return false
		}
	}
	return true
}
