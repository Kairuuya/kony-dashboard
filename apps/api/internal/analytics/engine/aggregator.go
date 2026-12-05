package engine

import (
	"math"
	"sort"
	"strings"
	"time"
)

type dailyBucket struct {
	Date            string
	ProductionHrs   float64
	PackingHrs      float64
	PrepareHrs      float64
	DailyActHrs     float64
	PouringHrs      float64
	SprayHrs        float64
	AdditionalHrs   float64
	SupportingHrs   float64
	AvailableHours  float64
	PlanningTonnage float64
	ActualMatInput  float64
	ActualOutput    float64
	ActualLoss      float64
}

// ComputeDashboardMetrics computes all 13 dashboard metrics for [startDateStr, endDateStr].
func ComputeDashboardMetrics(input EngineInput, startDateStr, endDateStr string) DashboardPeriodMetrics {
	evaluated := EvaluateAxRows(input)
	minDate, maxDate := findDateBounds(evaluated, input)

	out := DashboardPeriodMetrics{
		StartDate:          startDateStr,
		EndDate:            endDateStr,
		MinAvailableDate:   minDate,
		MaxAvailableDate:   maxDate,
		Trends:             []TrendSeriesPoint{},
		MachinePerformance: []MachinePerformanceRow{},
		DataCompleteness: DataCompletenessSummary{
			UnresolvedIssues: []RowValidationIssue{},
		},
	}

	if strings.TrimSpace(startDateStr) == "" && strings.TrimSpace(endDateStr) == "" {
		if minDate == "" || maxDate == "" {
			out.PeriodStatus = PeriodNoData
			return out
		}
		startDateStr = minDate
		endDateStr = maxDate
		out.StartDate = minDate
		out.EndDate = maxDate
	} else if strings.TrimSpace(startDateStr) == "" || strings.TrimSpace(endDateStr) == "" {
		out.PeriodStatus = PeriodSelectDate
		return out
	}

	startDt, err1 := time.Parse("2006-01-02", strings.TrimSpace(startDateStr))
	endDt, err2 := time.Parse("2006-01-02", strings.TrimSpace(endDateStr))
	if err1 != nil || err2 != nil || startDt.After(endDt) {
		out.PeriodStatus = PeriodInvalidRange
		return out
	}

	buckets := map[string]*dailyBucket{}
	getBucket := func(d time.Time) *dailyBucket {
		k := d.Format("2006-01-02")
		if b, ok := buckets[k]; ok {
			return b
		}
		b := &dailyBucket{Date: k}
		buckets[k] = b
		return b
	}

	inRange := func(d time.Time) bool {
		day := time.Date(d.Year(), d.Month(), d.Day(), 0, 0, 0, 0, time.UTC)
		return !day.Before(startDt) && !day.After(endDt)
	}

	var unresolvedIssues []RowValidationIssue
	var prodScheduledCount int

	for _, r := range evaluated {
		if !inRange(r.Input.ScheduleDate) {
			continue
		}
		b := getBucket(r.Input.ScheduleDate)
		b.ProductionHrs += r.ProductionLoadingHrs
		b.PackingHrs += r.PackingLoadingHours
		b.PrepareHrs += r.PrepareLoadingHours
		b.PouringHrs += r.TotalPouringHours
		b.SprayHrs += r.SprayLoadingHours
		if r.MachineType == "PROSES" {
			b.PlanningTonnage += r.Input.Quantity
			prodScheduledCount++
		}
		unresolvedIssues = append(unresolvedIssues, r.Issues...)
	}

	for _, w := range input.WorkingHours {
		if inRange(w.WorkDate) {
			getBucket(w.WorkDate).AvailableHours += w.TotalWorkingHoursMH
		}
	}

	for _, da := range input.DailyActivities {
		if !inRange(da.ActivityDate) {
			continue
		}
		if strings.EqualFold(da.ActivityType, "SUPPORTING") {
			if strings.EqualFold(da.DataStatus, "READY") {
				getBucket(da.ActivityDate).SupportingHrs += da.LoadingHoursMH
			} else {
				unresolvedIssues = append(unresolvedIssues, RowValidationIssue{
					ScheduleDate: da.ActivityDate.Format("2006-01-02"),
					Field:        "Daily Activity Input",
					Code:         ErrCheckInput,
					Message:      "Supporting activity status is not READY",
				})
			}
		} else if !strings.EqualFold(da.DataStatus, "READY") {
			unresolvedIssues = append(unresolvedIssues, RowValidationIssue{
				ScheduleDate: da.ActivityDate.Format("2006-01-02"),
				Field:        "Daily Activity Input",
				Code:         ErrCheckInput,
				Message:      "Daily activity input status is not READY",
			})
		} else {
			getBucket(da.ActivityDate).DailyActHrs += da.LoadingHoursMH
		}
	}

	for _, add := range input.AdditionalSchedules {
		if !inRange(add.ScheduleDate) {
			continue
		}
		if strings.EqualFold(add.DataStatus, "READY") {
			getBucket(add.ScheduleDate).AdditionalHrs += add.LoadingHoursMH
		} else {
			unresolvedIssues = append(unresolvedIssues, RowValidationIssue{
				WorkCenter:   add.WorkCenter,
				ScheduleDate: add.ScheduleDate.Format("2006-01-02"),
				Field:        "Additional Schedule",
				Code:         ErrCheckInput,
				Message:      "Additional schedule status is not READY",
			})
		}
	}

	var prodCompletedCount int
	var actualInputByPlanDate float64
	for _, act := range input.ProductionActuals {
		isComplete := strings.EqualFold(strings.TrimSpace(act.DataStatus), "COMPLETE")
		if isComplete && act.ScheduleDate != nil && inRange(*act.ScheduleDate) {
			prodCompletedCount++
			actualInputByPlanDate += act.ActualMaterialInputKg
		}
		if isComplete && act.ActualProductionDate != nil && inRange(*act.ActualProductionDate) {
			b := getBucket(*act.ActualProductionDate)
			b.ActualMatInput += act.ActualMaterialInputKg
			b.ActualOutput += act.ActualOutputKg
			b.ActualLoss += act.ActualMaterialInputKg - act.ActualOutputKg
		}
	}

	if len(buckets) == 0 {
		out.PeriodStatus = PeriodNoData
		return out
	}

	out.PeriodStatus = PeriodValid

	// Sort dates for trend series
	dates := make([]string, 0, len(buckets))
	for k := range buckets {
		dates = append(dates, k)
	}
	sort.Strings(dates)

	var totalLoading, totalAvailable, planTonnageWithHours, actualMatWithHours float64
	var workingDaysTotal, workingDaysCovered int

	for _, d := range dates {
		b := buckets[d]
		dayLoading := b.ProductionHrs + b.PackingHrs + b.PrepareHrs + b.DailyActHrs +
			b.PouringHrs + b.SprayHrs + b.AdditionalHrs + b.SupportingHrs

		dayOpsHours := b.ProductionHrs + b.PackingHrs + b.PrepareHrs +
			b.PouringHrs + b.SprayHrs + b.AdditionalHrs + b.SupportingHrs + b.AvailableHours
		if dayOpsHours > 0 {
			workingDaysTotal++
		}
		if b.AvailableHours > 0 {
			workingDaysCovered++
			// Dashboard sheet sums loading hours, planning tonnage, and actual mat input for days where AvailableWorkingHours > 0
			out.LoadingBreakdown.Production += b.ProductionHrs
			out.LoadingBreakdown.Packing += b.PackingHrs
			out.LoadingBreakdown.Prepare += b.PrepareHrs
			out.LoadingBreakdown.DailyActivity += b.DailyActHrs
			out.LoadingBreakdown.Pouring += b.PouringHrs
			out.LoadingBreakdown.Spray += b.SprayHrs
			out.LoadingBreakdown.Additional += b.AdditionalHrs
			out.LoadingBreakdown.Supporting += b.SupportingHrs
			totalLoading += dayLoading
			planTonnageWithHours += b.PlanningTonnage
			actualMatWithHours += b.ActualMatInput
		}
		totalAvailable += b.AvailableHours
		out.PlanningTonnageKg += b.PlanningTonnage
		out.ActualMaterialInputKg += b.ActualMatInput
		out.ActualOutputKg += b.ActualOutput
		out.ProductionLossKg += b.ActualLoss

		if b.AvailableHours > 0 {
			var planIdx, actIdx, lossPct float64
			planIdx = b.PlanningTonnage / b.AvailableHours
			if b.ActualMatInput > 0 {
				actIdx = b.ActualMatInput / b.AvailableHours
				lossPct = b.ActualLoss / b.ActualMatInput * 100
			}
			out.Trends = append(out.Trends, TrendSeriesPoint{
				Date:              d,
				PlanningProdIndex: planIdx,
				ActualProdIndex:   actIdx,
				LossPercent:       lossPct,
				TotalLoadingHours: dayLoading,
				AvailableHours:    b.AvailableHours,
			})
		}
	}

	if totalAvailable > 0 {
		out.WHEPercent = totalLoading / totalAvailable * 100
		out.PlanningProductivityIndex = planTonnageWithHours / totalAvailable
		if actualMatWithHours > 0 {
			out.ProductivityIndexKgPerMH = actualMatWithHours / totalAvailable
		}
	}
	if out.ActualMaterialInputKg > 0 {
		out.ProductionLossPercent = out.ProductionLossKg / out.ActualMaterialInputKg * 100
	}
	if out.PlanningTonnageKg > 0 {
		out.ProductionAchievementPct = actualInputByPlanDate / out.PlanningTonnageKg * 100
	}

	out.LoadingDonut = LoadingDonut{
		UtilizedHours:    math.Min(totalLoading, totalAvailable),
		RemainingHours:   math.Max(totalAvailable-totalLoading, 0),
		OverloadHours:    math.Max(totalLoading-totalAvailable, 0),
		TotalLoading:     totalLoading,
		AvailableWorking: totalAvailable,
	}

	out.MachinePerformance = computeMachinePerformance(evaluated, input, inRange)
	out.DataCompleteness = computeDataCompleteness(
		prodScheduledCount,
		prodCompletedCount,
		workingDaysTotal,
		workingDaysCovered,
		unresolvedIssues,
	)

	return out
}

func computeMachinePerformance(
	evaluated []AxRowResult,
	input EngineInput,
	inRange func(time.Time) bool,
) []MachinePerformanceRow {
	wcSet := map[string]struct{}{}
	byWC := map[string]*MachinePerformanceRow{}
	ensureWC := func(wc string) *MachinePerformanceRow {
		k := strings.ToUpper(strings.TrimSpace(wc))
		if r, ok := byWC[k]; ok {
			return r
		}
		r := &MachinePerformanceRow{WorkCenter: strings.TrimSpace(wc)}
		byWC[k] = r
		return r
	}

	for _, r := range evaluated {
		if r.MachineType != "PROSES" || strings.TrimSpace(r.Input.WorkCenter) == "" {
			continue
		}
		wcSet[strings.ToUpper(strings.TrimSpace(r.Input.WorkCenter))] = struct{}{}
		ensureWC(r.Input.WorkCenter)
		if inRange(r.Input.ScheduleDate) {
			row := ensureWC(r.Input.WorkCenter)
			if len(r.Issues) == 0 {
				row.LoadingHoursMH += r.TotalRecordLoadingHrs
			}
			row.PlanKg += r.Input.Quantity
		}
	}

	for _, add := range input.AdditionalSchedules {
		if !inRange(add.ScheduleDate) || !strings.EqualFold(add.DataStatus, "READY") {
			continue
		}
		if _, isProses := wcSet[strings.ToUpper(strings.TrimSpace(add.WorkCenter))]; isProses {
			ensureWC(add.WorkCenter).LoadingHoursMH += add.LoadingHoursMH
		}
	}

	actualInputBySched := map[string]float64{}
	lossByWC := map[string]float64{}
	for _, act := range input.ProductionActuals {
		if !strings.EqualFold(strings.TrimSpace(act.DataStatus), "COMPLETE") {
			continue
		}
		k := strings.ToUpper(strings.TrimSpace(act.WorkCenter))
		if _, isProses := wcSet[k]; !isProses {
			continue
		}
		if act.ActualProductionDate != nil && inRange(*act.ActualProductionDate) {
			ensureWC(act.WorkCenter).ActualKg += act.ActualMaterialInputKg
			lossByWC[k] += act.ActualMaterialInputKg - act.ActualOutputKg
		}
		if act.ScheduleDate != nil && inRange(*act.ScheduleDate) {
			actualInputBySched[k] += act.ActualMaterialInputKg
		}
	}

	keys := make([]string, 0, len(byWC))
	for k := range byWC {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	rows := make([]MachinePerformanceRow, 0, len(keys))
	for _, k := range keys {
		r := byWC[k]
		if r.ActualKg > 0 {
			r.LossPercent = lossByWC[k] / r.ActualKg * 100
		}
		if r.PlanKg > 0 {
			r.AchievementPercent = actualInputBySched[k] / r.PlanKg * 100
		}
		rows = append(rows, *r)
	}
	return rows
}

func computeDataCompleteness(
	prodTotal, prodCompleted, daysTotal, daysCovered int,
	issues []RowValidationIssue,
) DataCompletenessSummary {
	var prodPct, whPct float64
	if prodTotal > 0 {
		prodPct = float64(prodCompleted) / float64(prodTotal) * 100
	}
	if daysTotal > 0 {
		whPct = float64(daysCovered) / float64(daysTotal) * 100
	}

	status := "DATA COMPLETE"
	if prodCompleted > prodTotal || daysCovered > daysTotal {
		status = "CHECK DATA"
	} else if (prodTotal-prodCompleted) > 0 || (daysTotal-daysCovered) > 0 || len(issues) > 0 {
		status = "DATA INCOMPLETE"
	} else if prodTotal == 0 && daysTotal == 0 {
		status = "NO SCHEDULE"
	}

	if issues == nil {
		issues = []RowValidationIssue{}
	}
	return DataCompletenessSummary{
		ProductionTotal:     prodTotal,
		ProductionCompleted: prodCompleted,
		ProductionPercent:   prodPct,
		WorkingDaysTotal:    daysTotal,
		WorkingDaysCovered:  daysCovered,
		WorkingHoursPercent: whPct,
		UnresolvedCount:     len(issues),
		DashboardDataStatus: status,
		UnresolvedIssues:    issues,
	}
}

func findDateBounds(evaluated []AxRowResult, input EngineInput) (string, string) {
	var minD, maxD *time.Time
	update := func(d time.Time) {
		day := time.Date(d.Year(), d.Month(), d.Day(), 0, 0, 0, 0, time.UTC)
		if minD == nil || day.Before(*minD) {
			minD = &day
		}
		if maxD == nil || day.After(*maxD) {
			maxD = &day
		}
	}
	for _, r := range evaluated {
		update(r.Input.ScheduleDate)
	}
	for _, w := range input.WorkingHours {
		update(w.WorkDate)
	}
	for _, da := range input.DailyActivities {
		update(da.ActivityDate)
	}
	for _, add := range input.AdditionalSchedules {
		update(add.ScheduleDate)
	}
	for _, act := range input.ProductionActuals {
		if act.ActualProductionDate != nil {
			update(*act.ActualProductionDate)
		}
	}
	if minD == nil || maxD == nil {
		return "", ""
	}
	return minD.Format("2006-01-02"), maxD.Format("2006-01-02")
}
