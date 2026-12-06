package repacking

import (
	"math"
	"testing"
)

func TestCalculateMetrics(t *testing.T) {
	m := CalculateMetrics(MetricInput{
		Quantity:           1000,
		CycleTimeSec:       18,
		ManPower:           2,
		WorkHoursPerPerson: 8,
		BeratPerKemasan:    0.5,
		AktualQtyKemasan:   950,
	})

	if math.Abs(m.LoadingHours-10.0) > 0.0001 {
		t.Fatalf("expected LoadingHours 10.0, got %v", m.LoadingHours)
	}
	if math.Abs(m.WorkingHours-16.0) > 0.0001 {
		t.Fatalf("expected WorkingHours 16.0, got %v", m.WorkingHours)
	}
	if math.Abs(m.WHEPercent-62.5) > 0.0001 {
		t.Fatalf("expected WHEPercent 62.5, got %v", m.WHEPercent)
	}
	if math.Abs(m.PlanningKemasanKg-500.0) > 0.0001 {
		t.Fatalf("expected PlanningKemasanKg 500.0, got %v", m.PlanningKemasanKg)
	}
	if math.Abs(m.AktualBeratKg-475.0) > 0.0001 {
		t.Fatalf("expected AktualBeratKg 475.0, got %v", m.AktualBeratKg)
	}
}

func TestCalculateMetrics_EditableWorkHours(t *testing.T) {
	m := CalculateMetrics(MetricInput{
		Quantity:            720,
		CycleTimeSec:        20,
		ManPower:            3,
		ActualEmployeeCount: 4,
		WorkHoursPerPerson:  6.5,
		BeratPerKemasan:     1.25,
		AktualQtyKemasan:    700,
		LossKemasan:         0.02,
	})

	// LoadingHours = 20 * 3 * 720 / 3600 = 12.0 person-hours
	if math.Abs(m.LoadingHours-12.0) > 0.0001 {
		t.Fatalf("expected LoadingHours 12.0, got %v", m.LoadingHours)
	}
	// WorkingHours = 4 * 6.5 = 26.0 (uses ActualEmployeeCount=4)
	if math.Abs(m.WorkingHours-26.0) > 0.0001 {
		t.Fatalf("expected WorkingHours 26.0, got %v", m.WorkingHours)
	}
	// Loss Packing is the planned shortfall (720 - 700) * 1.25 = 25.0
	if math.Abs(m.LossPacking-25.0) > 0.0001 {
		t.Fatalf("expected LossPacking 25.0, got %v", m.LossPacking)
	}
}

func TestCalculateMetrics_SmallerCrewKeepsStandardLoad(t *testing.T) {
	metrics := CalculateMetrics(MetricInput{
		Quantity: 4, CycleTimeSec: 148, ManPower: 4, ActualEmployeeCount: 2,
	})
	if metrics.EffectiveCycleTimeSec != 296 || metrics.WorkingHours != 16 ||
		math.Abs(metrics.LoadingHours-2368.0/3600) > 1e-8 {
		t.Fatalf("expected 296 seconds for four products with two staff: %+v", metrics)
	}
}

func TestCalculateMetrics_BalancesPlannedAndActualWeight(t *testing.T) {
	input := MetricInput{Quantity: 10, AktualQtyKemasan: 10, BeratPerKemasan: 220}
	if actual := CalculateMetrics(input); actual.AktualBeratKg != 2200 || actual.LossPacking != 0 {
		t.Fatalf("matching ERP and actual quantities should balance: %+v", actual)
	}
	measured := 2180.0
	input.ActualWeightKg = &measured
	if actual := CalculateMetrics(input); actual.AktualBeratKg != 2180 || actual.LossPacking != 20 {
		t.Fatalf("measured weight should account for loss at equal quantity: %+v", actual)
	}
	measured = 2250
	if actual := CalculateMetrics(input); actual.LossPacking != 0 || actual.OverPlanningKg != 50 {
		t.Fatalf("surplus should stay separate from loss: %+v", actual)
	}
}

func TestStrictMasterValidation_NoFallback(t *testing.T) {
	missing := CheckMissingMasters(nil, nil, nil)
	if len(missing) != 3 {
		t.Fatalf("expected 3 missing master flags when all nil, got %v", missing)
	}

	wc := &WorkCenter{WorkCenter: "PACK-01", MachineType: "packing", Status: "active"}
	ct := &MasterCycleTime{ItemNumber: "ITM-1", WorkCenter: "PACK-01", CycleTimeSec: 12, MP: 2, BeratPerKemasan: 0.5}
	emp := &Employee{ID: "EMP-1", Name: "Budi", Status: "active"}

	if okMissing := CheckMissingMasters(wc, ct, emp); len(okMissing) != 0 {
		t.Fatalf("expected 0 missing masters, got %v", okMissing)
	}
}
