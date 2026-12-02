package imports

import "testing"

func TestMapHeaders_ReorderedAndMissing(t *testing.T) {
	reordered := []string{
		"Item name", "ModuleID", "Schedule date", "Production Batch",
		"Work center", "Pool", "Remain status", "Status",
		"Quantity", "Text", "Item number", "Production", "ExtraCol",
	}
	idx, missing, extra := MapHeaders(reordered)
	if len(missing) != 0 {
		t.Fatalf("expected 0 missing headers, got %v", missing)
	}
	if len(extra) != 1 || extra[0] != "ExtraCol" {
		t.Fatalf("expected ExtraCol warning, got %v", extra)
	}
	if idx["Production"] != 11 {
		t.Fatalf("expected Production at col 11, got %d", idx["Production"])
	}

	_, missing2, _ := MapHeaders([]string{"Production", "Item number"})
	if len(missing2) != 10 {
		t.Fatalf("expected 10 missing headers, got %d", len(missing2))
	}
}

func TestValidateRows_EdgeCases(t *testing.T) {
	rows := []RawSourceRow{
		{
			RowNumber:       2,
			Production:      "001234",
			ItemNumber:      "000998",
			Text:            "Primer Gray",
			Quantity:        "1250",
			Status:          "Ended",
			RemainStatus:    "",
			Pool:            "Kony",
			WorkCenter:      "Kony-41",
			ProductionBatch: "1",
			ScheduleDate:    "46000",
			ModuleID:        "",
			ItemName:        "Primer Gray Base",
		},
		{
			RowNumber:       3,
			Production:      "001234", // duplicate
			ItemNumber:      "000999",
			Text:            "Top Coat",
			Quantity:        "bad-num",
			Status:          "CustomStatus",
			RemainStatus:    "Material consumption",
			Pool:            "Kony",
			WorkCenter:      "KONY-41",
			ProductionBatch: "2",
			ScheduleDate:    "2026-05-30",
			ModuleID:        "KONY",
			ItemName:        "Top Coat",
		},
	}

	norm, report := ValidateRows([]string{"ExtraCol"}, rows)
	if report.TotalRows != 2 || report.ValidRows != 1 || report.InvalidRows != 1 {
		t.Fatalf("unexpected counts: %+v", report)
	}
	if norm[0].ProductionCode != "001234" || norm[0].ItemNumber != "000998" {
		t.Fatalf("leading zeros must be preserved: %+v", norm[0])
	}
	if norm[0].RemainStatus != nil || norm[0].ModuleID != nil {
		t.Fatal("blank nullable fields must map to nil")
	}
	if norm[0].WorkCenterKey != "Kony-41" || norm[0].WorkCenterCasefoldKey != "KONY-41" {
		t.Fatalf("work center case preservation failed: %+v", norm[0])
	}
	if norm[0].QuantityCanonical != "1250.000" {
		t.Fatalf("expected 1250.000, got %s", norm[0].QuantityCanonical)
	}
}

func TestValidateRows_CleaningAndCaseVariants(t *testing.T) {
	rows := []RawSourceRow{
		{
			RowNumber:       2,
			Production:      "  WO-001  ",
			ItemNumber:      "000100",
			Text:            "Primer   Gray",
			Quantity:        "10",
			Status:          "ended",
			RemainStatus:    "",
			Pool:            "kony",
			WorkCenter:      "  kony   41 ",
			ProductionBatch: "1",
			ScheduleDate:    "2026-05-30",
			ModuleID:        "",
			ItemName:        "Primer Gray",
		},
		{
			RowNumber:       3,
			Production:      "wo-001",
			ItemNumber:      "000100",
			Text:            "Primer Gray",
			Quantity:        "20",
			Status:          "Ended",
			RemainStatus:    "Material",
			Pool:            "KONY",
			WorkCenter:      "KONY 41",
			ProductionBatch: "1",
			ScheduleDate:    "2026-05-30",
			ModuleID:        "M1",
			ItemName:        "PRIMER GRAY",
		},
	}

	norm, report := ValidateRows(nil, rows)
	if report.InvalidRows != 0 || report.ValidRows != 2 {
		t.Fatalf("expected 2 valid rows, got %+v", report)
	}
	if norm[0].ProductionCode != "WO-001" || norm[0].WorkCenterKey != "kony 41" || norm[0].WorkCenterRaw != "kony 41" {
		t.Fatalf("expected whitespace cleaning, got %+v", norm[0])
	}

	codes := map[string]ValidationIssue{}
	for _, w := range report.Warnings {
		codes[w.Code] = w
	}
	for _, want := range []string{
		"work_center_case_variant",
		"pool_case_variant",
		"production_case_variant",
		"status_case_mismatch",
		"item_name_case_mismatch",
		"nullable_blank",
	} {
		if _, ok := codes[want]; !ok {
			t.Fatalf("expected warning %q, got warnings: %+v", want, report.Warnings)
		}
	}
	if len(codes["work_center_case_variant"].Variants) != 2 {
		t.Fatalf("expected 2 work center variants, got %+v", codes["work_center_case_variant"].Variants)
	}
}
