package analytics

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"kony-dashboard/apps/api/internal/analytics/engine"
	"kony-dashboard/apps/api/internal/imports"
)

func TestAxDashboard_IntegrationWithUAT02Workbook(t *testing.T) {
	samplePath := filepath.Join("..", "..", "..", "..", "docs", "Project KONY Dashboard - UAT 02.xlsm")
	f, err := os.Open(samplePath)
	if err != nil {
		t.Skip("Project KONY Dashboard - UAT 02.xlsm not present; skipping")
	}
	defer func() { _ = f.Close() }()

	multi, err := imports.ParseMultiSheetWorkbook(context.Background(), f)
	if err != nil {
		t.Fatalf("ParseMultiSheetWorkbook failed: %v", err)
	}

	norm, _ := imports.ValidateRows(multi.Primary.ExtraHeaders, multi.Primary.Rows)
	axRows := make([]engine.AxRowInput, 0, len(norm))
	for _, r := range norm {
		if r.ScheduleDate.IsZero() {
			continue
		}
		qty := 0.0
		_, _ = parseFloatQuick(r.QuantityCanonical, &qty)
		axRows = append(axRows, engine.AxRowInput{
			Production:      r.ProductionCode,
			ItemNumber:      r.ItemNumber,
			Text:            r.TextDescription,
			Quantity:        qty,
			WorkCenter:      r.WorkCenterRaw,
			ProductionBatch: r.ProductionBatch,
			ScheduleDate:    time.Date(r.ScheduleDate.Year(), r.ScheduleDate.Month(), r.ScheduleDate.Day(), 0, 0, 0, 0, time.UTC),
			ItemName:        r.ItemName,
		})
	}

	input := engine.EngineInput{
		AxRows:              axRows,
		MasterWorkCenters:   multi.MasterWorkCenters,
		MasterActivities:    multi.MasterActivities,
		MasterLoadingRules:  multi.MasterLoadingRules,
		MasterProcessRules:  multi.MasterProcessRules,
		MasterPouring:       multi.MasterPouring,
		ProductionOverrides: multi.ProductionOverrides,
		ProductionActuals:   multi.ProductionActuals,
		WorkingHours:        multi.WorkingHours,
		DailyActivities:     multi.DailyActivities,
		AdditionalSchedules: multi.AdditionalSchedules,
		SecondsPerHour:      3600,
	}

	// Default empty startDate & endDate must auto-select full [minDate, maxDate] and return VALID PERIOD.
	metrics := engine.ComputeDashboardMetrics(input, "", "")
	if metrics.PeriodStatus != engine.PeriodValid {
		t.Fatalf("expected VALID PERIOD, got %s", metrics.PeriodStatus)
	}
	if metrics.StartDate == "" || metrics.EndDate == "" {
		t.Fatalf("expected non-empty default dates, got %q..%q", metrics.StartDate, metrics.EndDate)
	}
	if metrics.PlanningTonnageKg <= 0 || metrics.ActualMaterialInputKg <= 0 || metrics.WHEPercent <= 0 {
		t.Fatalf("expected positive KPIs, got plan=%v actual=%v whe=%v",
			metrics.PlanningTonnageKg, metrics.ActualMaterialInputKg, metrics.WHEPercent)
	}
	if len(metrics.MachinePerformance) == 0 || len(metrics.Trends) == 0 {
		t.Fatalf("expected non-empty machinePerformance (%d) and trends (%d)",
			len(metrics.MachinePerformance), len(metrics.Trends))
	}
}

func parseFloatQuick(s string, out *float64) (bool, error) {
	var v float64
	for i := 0; i < len(s); i++ {
		if s[i] == '.' {
			var frac float64
			div := 10.0
			for j := i + 1; j < len(s); j++ {
				if s[j] < '0' || s[j] > '9' {
					break
				}
				frac += float64(s[j]-'0') / div
				div *= 10
			}
			*out = v + frac
			return true, nil
		}
		if s[i] >= '0' && s[i] <= '9' {
			v = v*10 + float64(s[i]-'0')
		}
	}
	*out = v
	return true, nil
}
