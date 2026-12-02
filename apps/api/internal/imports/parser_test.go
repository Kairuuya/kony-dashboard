package imports

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/xuri/excelize/v2"
)

func buildTestXLSX(t *testing.T, headers []string, rows [][]any) *bytes.Buffer {
	t.Helper()
	f := excelize.NewFile()
	defer func() { _ = f.Close() }()

	if err := f.SetSheetRow("Sheet1", "A1", &headers); err != nil {
		t.Fatalf("set header row: %v", err)
	}
	for i, r := range rows {
		cell, _ := excelize.CoordinatesToCellName(1, i+2)
		if err := f.SetSheetRow("Sheet1", cell, &r); err != nil {
			t.Fatalf("set row %d: %v", i+2, err)
		}
	}

	var buf bytes.Buffer
	if err := f.Write(&buf); err != nil {
		t.Fatalf("write xlsx: %v", err)
	}
	return &buf
}

func TestParseWorkbook_ReorderedAndMissingHeaders(t *testing.T) {
	reorderedHeaders := []string{
		"Item name", "ModuleID", "Schedule date", "Production Batch",
		"Work center", "Pool", "Remain status", "Status",
		"Quantity", "Text", "Item number", "Production", "ExtraCol",
	}
	buf := buildTestXLSX(t, reorderedHeaders, [][]any{
		{"Primer Base", "", 46000, "1", "Kony-41", "Kony", "", "Ended", 500, "Primer Gray", "000998", "001234", "ignore-me"},
	})

	parsed, err := ParseWorkbook(context.Background(), buf)
	if err != nil {
		t.Fatalf("ParseWorkbook failed: %v", err)
	}
	if len(parsed.Rows) != 1 {
		t.Fatalf("expected 1 row, got %d", len(parsed.Rows))
	}
	if parsed.Rows[0].Production != "001234" || parsed.Rows[0].ItemNumber != "000998" {
		t.Fatalf("leading zeros lost: %+v", parsed.Rows[0])
	}

	norm, report := ValidateRows(parsed.ExtraHeaders, parsed.Rows)
	if report.InvalidRows != 0 || len(norm) != 1 {
		t.Fatalf("expected 1 valid row, got %+v", report)
	}

	// Missing header fails clearly
	missingBuf := buildTestXLSX(t, []string{"Production", "Item number"}, [][]any{{"P1", "I1"}})
	_, err = ParseWorkbook(context.Background(), missingBuf)
	if err == nil || !strings.Contains(err.Error(), "Work center") {
		t.Fatalf("expected missing header error naming Work center, got %v", err)
	}
}

func TestParseWorkbook_RealSampleWorkbookIfPresent(t *testing.T) {
	samplePath := filepath.Join("..", "..", "..", "..", "Data Ax Sistem.xlsx")
	f, err := os.Open(samplePath)
	if err != nil {
		t.Skip("Data Ax Sistem.xlsx not present; skipping real workbook smoke test")
	}
	defer func() { _ = f.Close() }()

	parsed, err := ParseWorkbook(context.Background(), f)
	if err != nil {
		t.Fatalf("ParseWorkbook on sample workbook failed: %v", err)
	}
	norm, report := ValidateRows(parsed.ExtraHeaders, parsed.Rows)
	if report.TotalRows != 16377 || report.ValidRows != 16377 || report.InvalidRows != 0 || len(norm) != 16377 {
		t.Fatalf("expected 16377 valid rows on Data Ax Sistem.xlsx, got total=%d valid=%d invalid=%d errors=%v",
			report.TotalRows, report.ValidRows, report.InvalidRows, report.Errors)
	}
}
