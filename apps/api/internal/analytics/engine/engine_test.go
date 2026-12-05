package engine

import (
	"math"
	"testing"
	"time"

	"kony-dashboard/apps/api/internal/imports"
)

func d(y int, m time.Month, day int) time.Time {
	return time.Date(y, m, day, 0, 0, 0, 0, time.UTC)
}

func baseEngineInput() EngineInput {
	sched := d(2026, 9, 1)
	return EngineInput{
		SecondsPerHour: 3600,
		MasterWorkCenters: []imports.MasterWorkCenterRow{
			{WorkCenter: "SBA-31", MachineType: "PROSES", PairingWorkCenter: "SBA-70", Status: "Active"},
			{WorkCenter: "SBA-70", MachineType: "PACKING", PairingWorkCenter: "SBA-31", Status: "Active"},
			{WorkCenter: "KONY-96", MachineType: "PACKING", PairingWorkCenter: "", Status: "Active"},
		},
		MasterActivities: []imports.MasterActivityRow{
			{ActivityID: "ACT-01", ActivityName: "Proses Produksi", MachineType: "PROSES", WorkCenter: "SBA-31", CalculationBasis: "CYCLE", DefaultCTSec: 18000, DefaultMP: 2, Status: "Active"},
			{ActivityID: "ACT-02", ActivityName: "Packing Drum", MachineType: "PACKING", WorkCenter: "SBA-70", PackagingType: "DRUM 200 KG", ItemNumber: "ALL", DefaultCTSec: 600, DefaultMP: 2, Status: "Active"},
			{ActivityID: "ACT-03", ActivityName: "Prepare Drum", ActivityScope: "ALL", PackagingType: "DRUM 200 KG", CalculationBasis: "UNIT", DefaultCTSec: 60, DefaultMP: 1, Status: "Active"},
			{ActivityID: "ACT-04", ActivityName: "Penuangan PVA/Filler", WorkCenter: "SBA-31", CalculationBasis: "UNIT", DefaultCTSec: 180, DefaultMP: 2, Status: "Active"},
			{ActivityID: "ACT-05", ActivityName: "Penuangan Drum/Sisa/Repro", WorkCenter: "SBA-31", CalculationBasis: "UNIT", DefaultCTSec: 300, DefaultMP: 2, Status: "Active"},
			{ActivityID: "ACT-06", ActivityName: "Semprot Reaktor", WorkCenter: "SBA-31", CalculationBasis: "CYCLE", DefaultCTSec: 900, DefaultMP: 2, Status: "Active"},
		},
		MasterPouring: []imports.MasterPouringRow{
			{ItemNumber: "061103900000", ProductName: "CH-50", BasisQuantityKg: 1000, SakPerBasis: 10, DrumPerBasis: 2, Status: "Active"},
		},
		AxRows: []AxRowInput{
			{Production: "260831014", ItemNumber: "061103900000", Text: "CH-50", Quantity: 3000, WorkCenter: "SBA-31", ProductionBatch: "1", ScheduleDate: sched, ItemName: "CH-50"},
			{Production: "260831016", ItemNumber: "061103301001", Text: "CH-50 Drum 200 Kg", Quantity: 6, WorkCenter: "SBA-70", ProductionBatch: "1", ScheduleDate: sched, ItemName: "CH-50 Drum 200 Kg"},
		},
		WorkingHours: []imports.WorkingHoursRow{
			{WorkDate: sched, Shift: "1", ActualMP: 10, WorkingHours: 8, TotalWorkingHoursMH: 20},
		},
		ProductionActuals: []imports.ProductionActualRow{
			{
				ProductionOrder:       "260831014",
				ProductionBatch:       "1",
				ScheduleDate:          &sched,
				ActualProductionDate:  &sched,
				WorkCenter:            "SBA-31",
				PlanningQuantityKg:    3000,
				ActualMaterialInputKg: 3000,
				ActualOutputKg:        2970,
				LossKg:                30,
				DataStatus:            "COMPLETE",
			},
		},
		DailyActivities: []imports.DailyActivityRow{
			{ActivityDate: sched, ActivityName: "Supervisor", ActivityType: "DAILY", LoadingHoursMH: 4, DataStatus: "READY"},
			{ActivityDate: sched, ActivityName: "Support", ActivityType: "SUPPORTING", LoadingHoursMH: 2, DataStatus: "READY"},
		},
		AdditionalSchedules: []imports.AdditionalScheduleRow{
			{ScheduleDate: sched, WorkCenter: "SBA-31", ActivityName: "Cuci", LoadingHoursMH: 1, DataStatus: "READY"},
		},
	}
}

func TestResolvePackagingType_SpecialAndUnmapped(t *testing.T) {
	acts := baseEngineInput().MasterActivities

	pkg, issue := ResolvePackagingType(AxRowInput{WorkCenter: "KONY-96", ItemName: "CH-113/PS-2415"}, "PACKING", acts)
	if pkg != "DRUM 170 KG" || issue != nil {
		t.Fatalf("expected DRUM 170 KG without issue, got %q %+v", pkg, issue)
	}

	pkg2, issue2 := ResolvePackagingType(AxRowInput{WorkCenter: "SBA-70", Text: "Unknown Pack"}, "PACKING", acts)
	if pkg2 != "UNMAPPED" || issue2 == nil || issue2.Code != ErrUnmapped {
		t.Fatalf("expected UNMAPPED error, got %q %+v", pkg2, issue2)
	}
}

func TestEvaluateAxRows_CalculationsAndErrors(t *testing.T) {
	in := baseEngineInput()
	res := EvaluateAxRows(in)
	if len(res) != 2 {
		t.Fatalf("expected 2 results, got %d", len(res))
	}

	// Row 0: PROSES SBA-31: Prod=18000*2/3600=10h, Pouring=(30*180*2 + 6*300*2)/3600=(10800+3600)/3600=4h, Spray=900*2/3600=0.5h
	if math.Abs(res[0].ProductionLoadingHrs-10.0) > 1e-6 {
		t.Fatalf("expected Prod 10h, got %v", res[0].ProductionLoadingHrs)
	}
	if math.Abs(res[0].TotalPouringHours-4.0) > 1e-6 {
		t.Fatalf("expected Pouring 4h, got %v", res[0].TotalPouringHours)
	}
	if math.Abs(res[0].SprayLoadingHours-0.5) > 1e-6 {
		t.Fatalf("expected Spray 0.5h, got %v", res[0].SprayLoadingHours)
	}

	// Row 1: PACKING SBA-70: Packing=6*600*2/3600=2h, Prepare=6*60*1/3600=0.1h
	if math.Abs(res[1].PackingLoadingHours-2.0) > 1e-6 {
		t.Fatalf("expected Packing 2h, got %v", res[1].PackingLoadingHours)
	}
	if math.Abs(res[1].PrepareLoadingHours-0.1) > 1e-6 {
		t.Fatalf("expected Prepare 0.1h, got %v", res[1].PrepareLoadingHours)
	}

	// Duplicate override error
	in.ProductionOverrides = []imports.ProductionOverrideRow{
		{ProductionOrder: "260831014", ProductionBatch: "1", DataStatus: "READY"},
		{ProductionOrder: "260831014", ProductionBatch: "1", DataStatus: "READY"},
	}
	resDup := EvaluateAxRows(in)
	if resDup[0].OverrideStatus != "DUPLICATE" || len(resDup[0].Issues) == 0 {
		t.Fatalf("expected DUPLICATE override issue, got status=%q issues=%+v", resDup[0].OverrideStatus, resDup[0].Issues)
	}
}

func TestComputeDashboardMetrics_PeriodAndAggregations(t *testing.T) {
	in := baseEngineInput()

	if m := ComputeDashboardMetrics(in, "", ""); m.PeriodStatus != PeriodValid || m.StartDate != "2026-09-01" || m.EndDate != "2026-09-01" {
		t.Fatalf("expected auto full-range VALID PERIOD, got %s (%s..%s)", m.PeriodStatus, m.StartDate, m.EndDate)
	}
	if m := ComputeDashboardMetrics(in, "2026-09-01", ""); m.PeriodStatus != PeriodSelectDate {
		t.Fatalf("expected SELECT DATE for partial range, got %s", m.PeriodStatus)
	}
	if m := ComputeDashboardMetrics(in, "2026-09-05", "2026-09-01"); m.PeriodStatus != PeriodInvalidRange {
		t.Fatalf("expected INVALID DATE RANGE, got %s", m.PeriodStatus)
	}
	if m := ComputeDashboardMetrics(in, "2026-10-01", "2026-10-05"); m.PeriodStatus != PeriodNoData {
		t.Fatalf("expected NO DATA, got %s", m.PeriodStatus)
	}

	m := ComputeDashboardMetrics(in, "2026-09-01", "2026-09-01")
	if m.PeriodStatus != PeriodValid {
		t.Fatalf("expected VALID PERIOD, got %s", m.PeriodStatus)
	}
	// Total Loading = 10 + 2 + 0.1 + 4 (daily) + 4 (pouring) + 0.5 (spray) + 1 (additional) + 2 (supporting) = 23.6h
	// Available = 20h => WHE = 118%, Overload = 3.6h
	if math.Abs(m.LoadingDonut.TotalLoading-23.6) > 1e-6 {
		t.Fatalf("expected TotalLoading 23.6, got %v", m.LoadingDonut.TotalLoading)
	}
	if math.Abs(m.LoadingDonut.OverloadHours-3.6) > 1e-6 {
		t.Fatalf("expected Overload 3.6, got %v", m.LoadingDonut.OverloadHours)
	}
	if math.Abs(m.WHEPercent-118.0) > 1e-6 {
		t.Fatalf("expected WHE 118%%, got %v", m.WHEPercent)
	}
	if math.Abs(m.ProductionAchievementPct-100.0) > 1e-6 {
		t.Fatalf("expected Achievement 100%% (ActualMaterialInput / PlanningTonnage), got %v", m.ProductionAchievementPct)
	}
	if math.Abs(m.ProductionLossPercent-1.0) > 1e-6 {
		t.Fatalf("expected Loss 1%%, got %v", m.ProductionLossPercent)
	}
	if len(m.MachinePerformance) != 1 || m.MachinePerformance[0].WorkCenter != "SBA-31" {
		t.Fatalf("unexpected machine performance: %+v", m.MachinePerformance)
	}
}
