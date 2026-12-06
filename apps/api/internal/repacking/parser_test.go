package repacking

import (
	"bytes"
	"strings"
	"testing"

	"github.com/xuri/excelize/v2"
)

func buildTestRepackingWorkbook(t *testing.T) []byte {
	t.Helper()
	f := excelize.NewFile()
	defer func() { _ = f.Close() }()

	// Sheet raw_ax (12 keys from docs/raw/raw.json line 200)
	_, _ = f.NewSheet("raw_ax")
	_ = f.SetSheetRow("raw_ax", "A1", &[]string{
		"Production", "Item number", "Text", "Quantity", "Status",
		"Remain status", "Pool", "Work center", "Production Batch",
		"Schedule date", "ModuleID", "Item name",
	})
	_ = f.SetSheetRow("raw_ax", "A2", &[]any{
		"260831012", "ITM-001", "Repack 500g", 1000, "Scheduled",
		"Material", "REPACK", "PACK-81", "BATCH-01",
		"2026-12-05", "MOD-1", "Kony Repack 500g",
	})

	// Sheet master_employee
	_, _ = f.NewSheet("master_employee")
	_ = f.SetSheetRow("master_employee", "A1", &[]string{
		"Employee ID", "Employee Name", "Position", "Status",
	})
	_ = f.SetSheetRow("master_employee", "A2", &[]any{
		"EMP-001", "Siti Rahma", "Operator Packing", "Active",
	})

	// Sheet master_cycletime
	_, _ = f.NewSheet("master_cycletime")
	_ = f.SetSheetRow("master_cycletime", "A1", &[]string{
		"Item number", "Work center", "Cycle Time", "MP", "Berat per kemasan",
	})
	_ = f.SetSheetRow("master_cycletime", "A2", &[]any{
		"ITM-001", "PACK-81", 18, 2, 0.5,
	})

	// Sheet master_work_center
	_, _ = f.NewSheet("master_work_center")
	_ = f.SetSheetRow("master_work_center", "A1", &[]string{
		"Work Center", "Machine Type", "Pairing Work Center", "Status",
	})
	_ = f.SetSheetRow("master_work_center", "A2", &[]any{
		"PACK-81", "packing", "PROSES-01", "active",
	})

	_ = f.DeleteSheet("Sheet1")

	var buf bytes.Buffer
	if err := f.Write(&buf); err != nil {
		t.Fatalf("write workbook: %v", err)
	}
	return buf.Bytes()
}

func TestParseWorkbook_XLSXAndXLSM(t *testing.T) {
	data := buildTestRepackingWorkbook(t)

	for _, ext := range []string{"repacking.xlsx", "repacking.xlsm"} {
		parsed, err := ParseWorkbook(bytes.NewReader(data), ext)
		if err != nil {
			t.Fatalf("ParseWorkbook(%s) failed: %v", ext, err)
		}
		if len(parsed.RawAX) != 1 || parsed.RawAX[0].Production != "260831012" {
			t.Fatalf("unexpected raw_ax parsed: %+v", parsed.RawAX)
		}
		if parsed.RawAX[0].Quantity != 1000 || parsed.RawAX[0].ItemName != "Kony Repack 500g" {
			t.Fatalf("unexpected raw_ax fields: %+v", parsed.RawAX[0])
		}
		if len(parsed.Employees) != 1 || parsed.Employees[0].ID != "EMP-001" || parsed.Employees[0].Status != "active" {
			t.Fatalf("unexpected employees parsed: %+v", parsed.Employees)
		}
		if len(parsed.CycleTimes) != 1 || parsed.CycleTimes[0].CycleTimeSec != 18 || parsed.CycleTimes[0].MP != 2 || parsed.CycleTimes[0].BeratPerKemasan != 0.5 {
			t.Fatalf("unexpected cycletime parsed: %+v", parsed.CycleTimes)
		}
		if len(parsed.WorkCenters) != 1 || parsed.WorkCenters[0].MachineType != "packing" || parsed.WorkCenters[0].PairingWorkCenter != "PROSES-01" {
			t.Fatalf("unexpected workcenters parsed: %+v", parsed.WorkCenters)
		}
	}
}

func TestParseWorkbook_RejectsUnsupportedExtension(t *testing.T) {
	_, err := ParseWorkbook(strings.NewReader("not-excel"), "repacking.csv")
	if err == nil {
		t.Fatal("expected error for unsupported .csv extension")
	}
}

func TestParseWorkbook_CycleTimeUnitHeaders(t *testing.T) {
	f := excelize.NewFile()
	defer func() { _ = f.Close() }()
	_, _ = f.NewSheet("master_cycletime")
	_ = f.SetSheetRow("master_cycletime", "A1", &[]string{
		"Item Name", "Berat per kemasan (kg)", "Work Center", "Cycletime (s)", "MP",
	})
	_ = f.SetSheetRow("master_cycletime", "A2", &[]any{
		"Kony Repack 500g", 0.5, "PACK-01", 18, 2,
	})
	_ = f.DeleteSheet("Sheet1")

	var buf bytes.Buffer
	if err := f.Write(&buf); err != nil {
		t.Fatalf("write workbook: %v", err)
	}
	parsed, err := ParseWorkbook(bytes.NewReader(buf.Bytes()), "repacking.xlsm")
	if err != nil {
		t.Fatalf("ParseWorkbook failed: %v", err)
	}
	if len(parsed.CycleTimes) != 1 || parsed.CycleTimes[0].ItemNumber != "Kony Repack 500g" || parsed.CycleTimes[0].CycleTimeSec != 18 || parsed.CycleTimes[0].BeratPerKemasan != 0.5 {
		t.Fatalf("unexpected cycle times: %+v", parsed.CycleTimes)
	}
}

func TestNormalizeItemName_DashPrefix(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"HQ 203 A Dus 28 x 700 gr", "HQ-203 A Dus 28 x 700 gr"},
		{"HQ-203 A Dus 28 x 700 gr", "HQ-203 A Dus 28 x 700 gr"},
		{"P 8017 Tangki 1100 Kg", "P-8017 Tangki 1100 Kg"},
		{"P-8017", "P-8017"},
		{"P 8063 Drum 220 Kg", "P-8063 Drum 220 Kg"},
	}
	for _, tc := range cases {
		if got := NormalizeItemName(tc.in); got != tc.want {
			t.Fatalf("NormalizeItemName(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}
