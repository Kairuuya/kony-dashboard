package repacking

import "testing"

func TestDashboardIncludesPlansWithoutActualAndUsesComparableWHEDays(t *testing.T) {
	firstDate, secondDate := "2026-09-01", "2026-09-02"
	firstID, secondID := int64(1), int64(2)
	firstEntry, secondEntry := "actual-1", "actual-2"
	lossPerPackage := 0.02
	completed := RepackingOrderView{
		RawAXID: &firstID, EntryID: &firstEntry, ScheduleDate: &firstDate,
		WorkCenter: "SBA-29", MachineType: "packing", Quantity: 1000,
		BeratPerKemasan: 10, CycleTimeSec: 36, ManPower: 1,
		EmployeeID: "employee", WorkHoursPerPerson: 8, LossKemasan: &lossPerPackage,
		Metrics: &CalculatedMetrics{AktualBeratKg: 4000, LossPacking: 8},
	}
	additionalActual := completed
	additionalActual.EntryID = &secondEntry
	additionalActual.Metrics = &CalculatedMetrics{AktualBeratKg: 1000, LossPacking: 2}
	planned := RepackingOrderView{
		RawAXID: &secondID, ScheduleDate: &secondDate, WorkCenter: "29", MachineType: "packing",
		Quantity: 100, BeratPerKemasan: 10, CycleTimeSec: 36, ManPower: 1,
	}
	orders := []RepackingOrderView{planned, completed, additionalActual}
	dashboard := AggregateDashboard(orders, nil, DashboardFilter{})
	if dashboard.TotalOrders != 2 || dashboard.PlanningOrders != 2 || dashboard.ResolvedOrders != 1 ||
		dashboard.TotalPlanningKemasanKg != 11000 || dashboard.TotalAktualBeratKg != 5000 || dashboard.TotalLossPackingKg != 10 ||
		dashboard.TotalLoadingHours != 11 || dashboard.TotalWorkingHours != 8 || dashboard.AverageWHEPercent != 125 {
		t.Fatalf("unexpected KPI totals: %+v", dashboard)
	}
	if len(dashboard.Daily) != 2 || dashboard.Daily[0].Date != firstDate ||
		dashboard.Daily[0].LossPackingKg != 10 || dashboard.Daily[1].ActualOrders != 0 ||
		dashboard.Daily[1].PlanningKemasanKg != 1000 {
		t.Fatalf("unexpected chart data: %+v", dashboard.Daily)
	}
	if len(dashboard.ByWorkCenter) != 1 || dashboard.ByWorkCenter[0].WHEPercent != 125 || dashboard.ByWorkCenter[0].LossPackingKg != 10 {
		t.Fatalf("unexpected work center aggregation: %+v", dashboard.ByWorkCenter)
	}
	firstOnly := AggregateDashboard(orders, nil, DashboardFilter{From: firstDate, To: firstDate})
	if firstOnly.TotalOrders != 1 || firstOnly.TotalPlanningKemasanKg != 10000 || firstOnly.TotalAktualBeratKg != 5000 ||
		firstOnly.TotalLossPackingKg != 10 || firstOnly.TotalLoadingHours != 10 || firstOnly.AverageWHEPercent != 125 ||
		len(firstOnly.Daily) != 1 || firstOnly.ByWorkCenter[0].OrderCount != 1 {
		t.Fatalf("date range must apply to all dashboard totals: %+v", firstOnly)
	}
	secondOnly := AggregateDashboard(orders, nil, DashboardFilter{From: secondDate, To: secondDate})
	if secondOnly.TotalOrders != 1 || secondOnly.TotalPlanningKemasanKg != 1000 || secondOnly.TotalAktualBeratKg != 0 ||
		secondOnly.TotalLossPackingKg != 0 || secondOnly.TotalWorkingHours != 0 || secondOnly.ResolvedOrders != 0 {
		t.Fatalf("out-of-range actual must be excluded: %+v", secondOnly)
	}
	activities := []ActivityLog{
		{Date: firstDate, WorkCenter: "SBA-29", Mode: "packing", LoadingHours: 2, activeCenter: true},
		{Date: firstDate, WorkCenter: "SBA-73", Mode: "packing", LoadingHours: 1, activeCenter: true},
		{Date: firstDate, WorkCenter: "SBA-73", Mode: "proses", LoadingHours: 50, activeCenter: true},
		{Date: secondDate, WorkCenter: "SBA-29", Mode: "packing", LoadingHours: 20, activeCenter: true},
	}
	withActivities := AggregateDashboard(orders, activities, DashboardFilter{From: firstDate, To: firstDate, IncludeOptional: true})
	if withActivities.TotalActivityLoadingHours != 3 || withActivities.TotalLoadingHours != 13 ||
		withActivities.TotalWorkingHours != 8 || withActivities.AverageWHEPercent != 162.5 {
		t.Fatalf("expected Packing activity to affect only loading and WHE in range: %+v", withActivities)
	}
}
