package imports

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/xuri/excelize/v2"
)

func TestParseMultiSheetWorkbook_Synthetic(t *testing.T) {
	f := excelize.NewFile()
	defer func() { _ = f.Close() }()

	// Rename Sheet1 -> raw_ax
	_ = f.SetSheetName("Sheet1", "raw_ax")
	_ = f.SetSheetRow("raw_ax", "A1", &[]string{
		"Production", "Item number", "Text", "Quantity", "Status",
		"Remain status", "Pool", "Work center", "Production Batch",
		"Schedule date", "ModuleID", "Item name",
	})
	_ = f.SetSheetRow("raw_ax", "A2", &[]any{
		"260831014", "061103900000", "CH-50", 3200, "Ended", "Ended", "Kony", "SBA-31", "1", 46266, "KONY", "CH-50",
	})

	_, _ = f.NewSheet("master_work_center")
	_ = f.SetSheetRow("master_work_center", "A1", &[]string{"No", "Work Center", "Machine Type", "Pairing Work Center", "Status"})
	_ = f.SetSheetRow("master_work_center", "A2", &[]any{1, "SBA-31", "PROSES", "SBA-70", "Active"})

	_, _ = f.NewSheet("working_hours_input")
	_ = f.SetSheetRow("working_hours_input", "A1", &[]string{"Date", "Shift", "Actual MP", "Working Hours (Hours)", "Overtime (MH)", "Total Working Hours (MH)", "Remarks"})
	_ = f.SetSheetRow("working_hours_input", "A2", &[]any{46266, "Shift 1", 15, 8, 0, 120, ""})

	var buf bytes.Buffer
	if err := f.Write(&buf); err != nil {
		t.Fatalf("write xlsx: %v", err)
	}

	res, err := ParseMultiSheetWorkbook(context.Background(), &buf)
	if err != nil {
		t.Fatalf("ParseMultiSheetWorkbook failed: %v", err)
	}
	if res.Primary.SheetName != "raw_ax" || len(res.Primary.Rows) != 1 {
		t.Fatalf("unexpected primary: %+v", res.Primary)
	}
	if len(res.MasterWorkCenters) != 1 || res.MasterWorkCenters[0].PairingWorkCenter != "SBA-70" {
		t.Fatalf("unexpected master_work_center: %+v", res.MasterWorkCenters)
	}
	if len(res.WorkingHours) != 1 || res.WorkingHours[0].TotalWorkingHoursMH != 120 {
		t.Fatalf("unexpected working_hours_input: %+v", res.WorkingHours)
	}
}

func TestParseMultiSheetWorkbook_UAT02IfPresent(t *testing.T) {
	samplePath := filepath.Join("..", "..", "..", "..", "docs", "Project KONY Dashboard - UAT 02.xlsm")
	f, err := os.Open(samplePath)
	if err != nil {
		t.Skip("Project KONY Dashboard - UAT 02.xlsm not present; skipping")
	}
	defer func() { _ = f.Close() }()

	res, err := ParseMultiSheetWorkbook(context.Background(), f)
	if err != nil {
		t.Fatalf("ParseMultiSheetWorkbook failed: %v", err)
	}
	if len(res.Primary.Rows) == 0 || len(res.MasterWorkCenters) == 0 || len(res.MasterActivities) == 0 {
		t.Fatalf("expected non-empty sheets, got rows=%d wc=%d act=%d",
			len(res.Primary.Rows), len(res.MasterWorkCenters), len(res.MasterActivities))
	}
}
