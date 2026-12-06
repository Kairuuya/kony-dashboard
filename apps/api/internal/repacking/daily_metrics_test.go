package repacking

import (
	"math"
	"testing"
)

func TestDailyMetricsCountSharedCrewAndLoadingOnce(t *testing.T) {
	date, entry := "2026-01-03", "entry"
	orders := make([]RepackingOrderView, 0, 5)
	for i, quantity := range []float64{16, 14, 39} {
		rawID := int64(i + 1)
		orders = append(orders, RepackingOrderView{
			RawAXID: &rawID, ScheduleDate: &date, WorkCenter: "Kony-92", MachineType: "packing",
			CycleTimeSec: 200, ManPower: 2, Quantity: quantity,
		})
	}
	orders[0].EntryID = &entry
	orders[0].EmployeeIDs = []string{"A", "B"}
	orders[1].EntryID = &entry
	orders[1].EmployeeIDs = []string{"B", "A"}
	duplicate := orders[0]
	orders = append(orders, duplicate)
	orders = append(orders, RepackingOrderView{
		ScheduleDate: &date, WorkCenter: "SBA-73", MachineType: "packing", CycleTimeSec: 3600, ManPower: 1, Quantity: 1,
	})

	daily := calculateDailyMetrics(orders, false, false)[date]
	if math.Abs(daily.LoadingHours-7.6666666667) > 1e-8 || daily.WorkingHours != 16 ||
		math.Abs(daily.WHEPercent-47.9166666667) > 1e-8 {
		t.Fatalf("unexpected daily totals: %+v", daily)
	}
	extended := calculateDailyMetrics(orders, false, true)[date]
	if math.Abs(extended.LoadingHours-daily.LoadingHours-1) > 1e-8 {
		t.Fatalf("expected optional work center in extended totals: %+v", extended)
	}
}
