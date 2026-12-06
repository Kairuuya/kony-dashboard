package repacking

import (
	"slices"
	"testing"
	"time"
)

func TestPreviewExplainsStandardOnAnotherWorkCenter(t *testing.T) {
	const name = "QBond Sakata A Dus 24 x 500 gr"
	date := time.Now()
	parsed := &ParsedWorkbook{
		RawAX:       []RawAXRow{{SourceRow: 40, Production: "260902006", ItemNumber: "062017424028", ItemName: name, WorkCenter: "SBA-79", ScheduleDate: &date}},
		WorkCenters: []WorkCenter{{WorkCenter: "SBA-79", MachineType: "packing", Status: "active"}},
		CycleTimes: []MasterCycleTime{
			{ItemNumber: name, WorkCenter: "92", CycleTimeSec: 576, MP: 2, BeratPerKemasan: 12},
			{ItemNumber: "QBond Sakata Dus 24 x 500 gr", WorkCenter: "81", CycleTimeSec: 500, MP: 2, BeratPerKemasan: 12},
			{ItemNumber: "QBond Sakata Dus 48 x 500 gr", WorkCenter: "82", CycleTimeSec: 500, MP: 2, BeratPerKemasan: 24},
		},
	}
	centers := append(append([]WorkCenter(nil), parsed.WorkCenters...),
		WorkCenter{WorkCenter: "KONY-81", MachineType: "packing", Status: "active"},
		WorkCenter{WorkCenter: "KONY-82", MachineType: "packing", Status: "active"},
		WorkCenter{WorkCenter: "KONY-92", MachineType: "packing", Status: "active"})
	result := BuildImportPreview(parsed, centers, nil, nil)
	if result.ReadyRows != 0 || len(result.Issues) != 1 ||
		result.Issues[0].Code != "MISSING_MASTER_CYCLETIME" ||
		!slices.Equal(result.Issues[0].OtherWorkCenters, []string{"KONY-92"}) ||
		len(result.Issues[0].Suggestions) != 0 {
		t.Fatalf("expected a cross-machine explanation without a substitute standard: %+v", result)
	}
	references := result.Issues[0].OtherCenterStandards
	if len(references) != 2 || references[0].WorkCenter != "KONY-92" || references[0].Score != 100 ||
		references[0].CycleTime != 576 || references[1].WorkCenter != "KONY-81" || references[1].Score >= 100 {
		t.Fatalf("expected exact and similar references, excluding a different package: %+v", references)
	}
}

func TestImportPreviewGroupsMissingMasterByNormalizedCenter(t *testing.T) {
	date := time.Date(2026, 10, 21, 0, 0, 0, 0, time.UTC)
	item := "HQ-203 A Dus 28 x 700 gr"
	parsed := &ParsedWorkbook{
		RawAXSkipped: 1, SkippedCount: 1,
		WorkCenters: []WorkCenter{
			{WorkCenter: "SBA-80", MachineType: "proses", Status: "active"},
			{WorkCenter: "SBA-73", MachineType: "packing", Status: "active"},
		},
		CycleTimes: []MasterCycleTime{{WorkCenter: "82", ItemNumber: item}},
		RawAX: []RawAXRow{
			{SourceRow: 2, Production: "261021046", ItemName: item, WorkCenter: "Kony-82", ScheduleDate: &date},
			{SourceRow: 4, Production: "261021047", ItemName: item, WorkCenter: "KONY 82", ScheduleDate: &date},
			{SourceRow: 5, Production: "optional", ItemNumber: "123", WorkCenter: "SBA-73", ScheduleDate: &date},
			{SourceRow: 6, Production: "process", WorkCenter: "SBA-80", ScheduleDate: &date},
			{SourceRow: 7, Production: "other", WorkCenter: "KONY-95", ScheduleDate: &date},
		},
	}
	preview := BuildImportPreview(parsed, parsed.WorkCenters, []MasterCycleTime{{WorkCenter: "73", ItemNumber: "123"}}, nil)
	if preview.SourceRows != 6 || preview.CandidateRows != 3 || preview.ReadyRows != 1 ||
		preview.OutsideScopeRows != 2 || preview.OptionalRows != 1 || preview.InvalidRows != 1 || len(preview.Issues) != 2 ||
		len(preview.RejectedCycleTimes) != 1 || preview.RejectedCycleTimes[0].Reason != "UNKNOWN_WORK_CENTER" {
		t.Fatalf("unexpected preview: %+v", preview)
	}
	issue := preview.Issues[1]
	if issue.Code != "MISSING_WORK_CENTER" || issue.WorkCenter != "KONY-82" || issue.Count != 2 ||
		issue.Examples[0].Row != 2 || issue.Examples[1].Row != 4 {
		t.Fatalf("unexpected issue: %+v", issue)
	}
}

func TestImportPreviewGroupsWorkCenterAliasesUnderCanonicalMaster(t *testing.T) {
	date := time.Now()
	workbook := &ParsedWorkbook{RawAX: []RawAXRow{
		{WorkCenter: "Kony-92", ItemNumber: "SKU", ScheduleDate: &date},
		{WorkCenter: "KONY-92", ItemNumber: "SKU", ScheduleDate: &date},
		{WorkCenter: "Kony 92", ItemNumber: "SKU", ScheduleDate: &date},
		{WorkCenter: "92", ItemNumber: "SKU", ScheduleDate: &date},
	}}
	centers := []WorkCenter{
		{ID: 1, WorkCenter: "Kony-92", MachineType: "packing", Status: "non"},
		{ID: 2, WorkCenter: "KONY-92", MachineType: "packing", Status: "active"},
	}
	preview := BuildImportPreview(workbook, centers, nil, nil)
	if len(preview.Issues) != 1 || preview.Issues[0].Code != "MISSING_MASTER_CYCLETIME" ||
		preview.Issues[0].WorkCenter != "KONY-92" || preview.Issues[0].Count != 4 {
		t.Fatalf("expected one issue under the canonical work center: %+v", preview)
	}
}

func TestImportPreviewPrefersERPCodeAndUsesScopedLegacyAlias(t *testing.T) {
	date := time.Now()
	parsed := &ParsedWorkbook{
		RawAX: []RawAXRow{
			{SourceRow: 2, ItemNumber: "050607211007", ItemName: "QBond Optima  Dus 6 x 2.5 Kg", WorkCenter: "SBA-29", ScheduleDate: &date},
			{SourceRow: 3, ItemNumber: "other", ItemName: "QBond Optima Dus 6 x 2.5 Kg", WorkCenter: "SBA-29", ScheduleDate: &date},
			{SourceRow: 4, ItemNumber: "hx", ItemName: "HQ 203", WorkCenter: "KONY-81", ScheduleDate: &date},
		},
		WorkCenters: []WorkCenter{
			{WorkCenter: "SBA-29", MachineType: "packing", Status: "active"},
			{WorkCenter: "KONY-81", MachineType: "packing", Status: "active"},
		},
		CycleTimes: []MasterCycleTime{
			{WorkCenter: "29", ItemNumber: "Optima Dus 6 x 2.5 kg", CycleTimeSec: 176.64, MP: 2, BeratPerKemasan: 15},
			{WorkCenter: "81", ItemNumber: "HQ-203", CycleTimeSec: 100, MP: 2},
			{WorkCenter: "81", ItemNumber: "hx", CycleTimeSec: 120, MP: 2},
		},
	}
	aliases := []CycleNameAlias{{ItemNumber: "050607211007", WorkCenter: "SBA-29", LegacyName: "Optima Dus 6 x 2.5 kg"}}
	preview := BuildImportPreview(parsed, parsed.WorkCenters, nil, aliases)
	if preview.ReadyRows != 2 || len(preview.Issues) != 1 || preview.Issues[0].ItemNumber != "other" {
		t.Fatalf("unexpected preview: %+v", preview)
	}
	parsed.CycleTimes = append(parsed.CycleTimes, MasterCycleTime{WorkCenter: "SBA-29", ItemNumber: "Optima-Dus 6 x 2.5 kg", CycleTimeSec: 100, MP: 4})
	preview = BuildImportPreview(parsed, parsed.WorkCenters, nil, aliases)
	if preview.ReadyRows != 1 || len(preview.Issues) != 2 || preview.Issues[0].Code != "CONFLICTING_CYCLETIME" {
		t.Fatalf("expected ambiguous alias to be flagged: %+v", preview)
	}
}

func TestCycleReviewChoiceResolvesCenterAndConflictingRows(t *testing.T) {
	cycles := []MasterCycleTime{
		{SourceRow: 10, ItemNumber: "SKU", WorkCenter: "92", CycleTimeSec: 148, MP: 4},
		{SourceRow: 11, ItemNumber: "SKU", WorkCenter: "Kony-92", CycleTimeSec: 152, MP: 4},
		{SourceRow: 121, ItemNumber: "SKU2", CycleTimeSec: 90, MP: 2},
	}
	centers := indexWorkCenters([]WorkCenter{{WorkCenter: "KONY-92", MachineType: "packing", Status: "active"}})
	adjusted, err := applyCycleReviewChoices(cycles, cycleReviewChoices{
		WorkCenters: map[int]string{121: "KONY-92"}, UseRows: []int{10},
	})
	if err != nil {
		t.Fatal(err)
	}
	valid, rejected := validateWorkbookCycles(adjusted, centers)
	if len(valid) != 2 || len(rejected) != 0 || valid[0].CycleTimeSec != 148 ||
		valid[1].WorkCenter != "KONY-92" || cycles[2].WorkCenter != "" {
		t.Fatalf("expected reviewed workbook rows without changing their source: %+v, %+v", valid, rejected)
	}
}

func TestCycleSuggestionsKeepERPSpellingAndRequireMatchingPackage(t *testing.T) {
	if itemNameKey("Qbond PUR B Dus 6 x 500 gram") != itemNameKey("Qbond PUR B Dus 6 x 500 gr") {
		t.Fatal("gram and gr should match internally")
	}
	const erpName = "HQ-113 G Dus 12 X 500 gr"
	const legacy = "HQ-113 Dus 12 X 500 gram"
	date := time.Now()
	parsed := &ParsedWorkbook{
		RawAX:       []RawAXRow{{SourceRow: 2, ItemNumber: "050603511042", ItemName: erpName, WorkCenter: "SBA-29", ScheduleDate: &date}},
		WorkCenters: []WorkCenter{{WorkCenter: "SBA-29", MachineType: "packing", Status: "active"}},
		CycleTimes: []MasterCycleTime{
			{ItemNumber: legacy, WorkCenter: "29", CycleTimeSec: 211.6, MP: 2, BeratPerKemasan: 6},
			{ItemNumber: "HQ-113 Dus 12 X 600 gr", WorkCenter: "29"},
			{ItemNumber: "HQ-113 Pail 12 X 500 gr", WorkCenter: "29"},
			{ItemNumber: "HQ-113 Dus 12 X 500 gr", WorkCenter: "82"},
		},
	}
	preview := BuildImportPreview(parsed, parsed.WorkCenters, nil, nil)
	if preview.ReadyRows != 0 || len(preview.Issues) != 1 || preview.Issues[0].ItemName != erpName ||
		len(preview.Issues[0].Suggestions) != 1 || preview.Issues[0].Suggestions[0].LegacyName != legacy {
		t.Fatalf("expected one suggestion and no automatic mapping: %+v", preview)
	}
	alias := CycleNameAlias{ItemNumber: "050603511042", WorkCenter: "SBA-29", LegacyName: legacy}
	if mapped := BuildImportPreview(parsed, parsed.WorkCenters, nil, []CycleNameAlias{alias}); mapped.ReadyRows != 1 || len(mapped.Issues) != 0 {
		t.Fatalf("expected confirmed mapping to resolve the ERP row: %+v", mapped)
	}
}
