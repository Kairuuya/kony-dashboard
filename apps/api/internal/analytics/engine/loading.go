package engine

import (
	"fmt"
	"strconv"
	"strings"

	"kony-dashboard/apps/api/internal/imports"
)

// EvaluateAxRows runs the modular ax_data calculation pipeline for all raw_ax rows.
func EvaluateAxRows(input EngineInput) []AxRowResult {
	secPerHour := input.SecondsPerHour
	if secPerHour <= 0 {
		secPerHour = 3600
	}

	wcMap := BuildWorkCenterMap(input.MasterWorkCenters)
	results := make([]AxRowResult, 0, len(input.AxRows))

	for idx, row := range input.AxRows {
		wcInfo, foundWC := ResolveWorkCenter(row.WorkCenter, wcMap)
		if !foundWC {
			// Excel ax_data filters raw_ax to active work centers defined in master_work_center.
			continue
		}

		res := AxRowResult{
			Input:             row,
			MachineType:       wcInfo.MachineType,
			PairingWorkCenter: wcInfo.PairingWorkCenter,
		}

		if res.MachineType == "PACKING" {
			pkg, issue := ResolvePackagingType(row, res.MachineType, input.MasterActivities)
			res.PackagingType = pkg
			if issue != nil {
				res.Issues = append(res.Issues, *issue)
			} else {
				evaluatePackingRow(&res, input.MasterActivities, secPerHour)
				res.TotalRecordLoadingHrs = res.PackingLoadingHours + res.PrepareLoadingHours
			}
		} else if res.MachineType == "PROSES" {
			autoCycle := resolveAutomaticProcessCycle(idx, input.AxRows, wcMap, input.MasterProcessRules)
			evaluateProcessRow(&res, input, secPerHour, autoCycle)
			if len(res.Issues) == 0 {
				res.TotalRecordLoadingHrs = res.ProductionLoadingHrs + res.TotalPouringHours + res.SprayLoadingHours
			}
		}

		results = append(results, res)
	}

	return results
}

func evaluatePackingRow(res *AxRowResult, activities []imports.MasterActivityRow, secPerHour float64) {
	row := res.Input
	wcUpper := strings.ToUpper(strings.TrimSpace(row.WorkCenter))

	// Packing CT & MP: exact item match first, then fallback to ItemNumber == "ALL"
	ct, mp, found := lookupPackingActivity(activities, wcUpper, res.PackagingType, row.ItemNumber)
	if !found {
		ct, mp, found = lookupPackingActivity(activities, wcUpper, res.PackagingType, "ALL")
	}

	if !found || ct <= 0 {
		res.Issues = append(res.Issues, newIssue(row, "Packing CT (Sec)", ErrMissingCT, "Missing Packing CT in master_activity"))
	} else {
		res.PackingCTSec = &ct
	}

	if !found || mp <= 0 {
		res.Issues = append(res.Issues, newIssue(row, "Packing MP", ErrMissingMP, "Missing Packing MP in master_activity"))
	} else {
		res.PackingMP = &mp
	}

	if res.PackingCTSec != nil && res.PackingMP != nil {
		res.PackingLoadingHours = row.Quantity * (*res.PackingCTSec) * (*res.PackingMP) / secPerHour
	}

	// Prepare CT & MP
	prepCT, prepMP, prepFound := lookupPrepareActivity(activities, res.PackagingType)
	if !prepFound {
		res.Issues = append(res.Issues, newIssue(row, "Prepare CT/MP", ErrCheckMaster, "Missing Prepare activity in master_activity"))
	} else {
		res.PrepareCTSec = &prepCT
		res.PrepareMP = &prepMP
		res.PrepareLoadingHours = row.Quantity * prepCT * prepMP / secPerHour
	}
}

func evaluateProcessRow(res *AxRowResult, input EngineInput, secPerHour, autoCycle float64) {
	row := res.Input
	wcUpper := strings.ToUpper(strings.TrimSpace(row.WorkCenter))

	// 1. Override Status check
	override, ovStatus := resolveOverride(row, input.ProductionOverrides)
	res.OverrideStatus = ovStatus
	if ovStatus == "DUPLICATE" {
		res.Issues = append(res.Issues, newIssue(row, "Override Status", ErrDuplicate, "Duplicate override rows found in production_override_input"))
		return
	}
	if ovStatus != "STANDARD" && ovStatus != "READY" {
		res.Issues = append(res.Issues, newIssue(row, "Override Status", ErrCheckOverride, "Invalid override status: "+ovStatus))
		return
	}

	// 2. Loading rule lookup
	loadingRule, hasRule := lookupLoadingRule(row.ItemNumber, input.MasterLoadingRules)

	// 3. Base Production CT & MP
	var baseCT, baseMP float64
	var baseFound bool
	if hasRule && strings.TrimSpace(loadingRule.ActivityID) != "" {
		baseCT, baseMP, baseFound = lookupActivityByID(input.MasterActivities, loadingRule.ActivityID)
	} else {
		baseCT, baseMP, baseFound = lookupProcessDefaultActivity(input.MasterActivities, wcUpper)
	}

	if !baseFound {
		res.Issues = append(res.Issues, newIssue(row, "Production CT/MP", ErrCheckMaster, "Missing Proses Produksi CT/MP in master_activity"))
	}

	// Apply Override if READY
	if ovStatus == "READY" && override != nil {
		if override.OverrideCTSec != nil {
			res.ProductionCTSec = override.OverrideCTSec
		} else if baseFound {
			res.ProductionCTSec = &baseCT
		}
		if override.OverrideMP != nil {
			res.ProductionMP = override.OverrideMP
		} else if baseFound {
			res.ProductionMP = &baseMP
		}
		if override.OverrideCycle != nil && *override.OverrideCycle > 0 {
			res.ProductionCycle = *override.OverrideCycle
		} else {
			res.ProductionCycle = autoCycle
		}
	} else {
		if baseFound {
			res.ProductionCTSec = &baseCT
			res.ProductionMP = &baseMP
		}
		res.ProductionCycle = autoCycle
	}

	if res.ProductionCTSec != nil && res.ProductionMP != nil {
		res.ProductionLoadingHrs = res.ProductionCycle * (*res.ProductionCTSec) * (*res.ProductionMP) / secPerHour
	}

	// 4. Pouring (Sak & Drum)
	isRefill := ovStatus == "STANDARD" && hasRule && strings.EqualFold(loadingRule.LoadingType, "REFILL")
	if ovStatus == "READY" && override != nil {
		if override.OverridePouringSak != nil {
			res.PlanningPouringSak = *override.OverridePouringSak
		}
		if override.OverridePouringDrum != nil {
			res.PlanningPouringDrum = *override.OverridePouringDrum
		}
	} else if !isRefill {
		pouring, hasPouring := lookupPouring(row.ItemNumber, input.MasterPouring)
		if !hasPouring || pouring.BasisQuantityKg <= 0 {
			res.Issues = append(res.Issues, newIssue(row, "Master Pouring", ErrCheckMaster, "Missing or invalid basis quantity in master_pouring"))
		} else {
			res.PlanningPouringSak = row.Quantity / pouring.BasisQuantityKg * pouring.SakPerBasis
			res.PlanningPouringDrum = row.Quantity / pouring.BasisQuantityKg * pouring.DrumPerBasis
		}
	}

	pouringFailed := false
	if res.PlanningPouringSak > 0 {
		ct, mp, ok := lookupPouringActivity(input.MasterActivities, wcUpper, "Penuangan PVA/Filler")
		if !ok {
			res.Issues = append(res.Issues, newIssue(row, "PVA/Filler Pouring", ErrCheckMaster, "Missing Penuangan PVA/Filler activity"))
			pouringFailed = true
		} else {
			res.PVAPouringHours = res.PlanningPouringSak * ct * mp / secPerHour
		}
	}
	if res.PlanningPouringDrum > 0 {
		ct, mp, ok := lookupPouringActivity(input.MasterActivities, wcUpper, "Penuangan Drum/Sisa/Repro")
		if !ok {
			res.Issues = append(res.Issues, newIssue(row, "Drum Pouring", ErrCheckMaster, "Missing Penuangan Drum/Sisa/Repro activity"))
			pouringFailed = true
		} else {
			res.DrumPouringHours = res.PlanningPouringDrum * ct * mp / secPerHour
		}
	}
	if !pouringFailed {
		res.TotalPouringHours = res.PVAPouringHours + res.DrumPouringHours
	}

	// 5. Spray
	if isRefill {
		zero := 0.0
		res.SprayCTSec = &zero
		res.SprayMP = &zero
	} else {
		sCT, sMP, ok := lookupActivityByNameAndWC(input.MasterActivities, "Semprot Reaktor", wcUpper)
		if !ok {
			res.Issues = append(res.Issues, newIssue(row, "Spray CT/MP", ErrCheckMaster, "Missing Semprot Reaktor in master_activity"))
		} else {
			res.SprayCTSec = &sCT
			res.SprayMP = &sMP
			res.SprayLoadingHours = sCT * sMP * res.ProductionCycle / secPerHour
		}
	}
}

func resolveAutomaticProcessCycle(
	idx int,
	rows []AxRowInput,
	wcMap map[string]WorkCenterInfo,
	rules []imports.MasterProcessRuleRow,
) float64 {
	row := rows[idx]
	batchNum, err := strconv.Atoi(strings.TrimSpace(row.ProductionBatch))
	if err != nil || batchNum <= 1 {
		return 1
	}

	wcUpper := strings.ToUpper(strings.TrimSpace(row.WorkCenter))
	schedDay := row.ScheduleDate.Format("2006-01-02")
	prevBatchStr := strconv.Itoa(batchNum - 1)

	for i := 0; i < len(rows); i++ {
		if i == idx {
			continue
		}
		prev := rows[i]
		if !strings.EqualFold(strings.TrimSpace(prev.WorkCenter), wcUpper) {
			continue
		}
		if prev.ScheduleDate.Format("2006-01-02") != schedDay {
			continue
		}
		if strings.TrimSpace(prev.ProductionBatch) != prevBatchStr {
			continue
		}
		info, ok := ResolveWorkCenter(prev.WorkCenter, wcMap)
		if !ok || info.MachineType != "PROSES" {
			continue
		}
		for _, r := range rules {
			if !strings.EqualFold(strings.TrimSpace(r.Status), "Active") {
				continue
			}
			ruleWC := strings.ToUpper(strings.TrimSpace(r.WorkCenter))
			if ruleWC != "ALL" && ruleWC != wcUpper {
				continue
			}
			if strings.TrimSpace(r.FromItemNumber) == strings.TrimSpace(prev.ItemNumber) &&
				strings.TrimSpace(r.ToItemNumber) == strings.TrimSpace(row.ItemNumber) {
				return r.AdditionalCycle
			}
		}
	}
	return 1
}

func lookupPackingActivity(activities []imports.MasterActivityRow, wcUpper, pkgType, itemNumber string) (float64, float64, bool) {
	for _, a := range activities {
		if strings.EqualFold(strings.TrimSpace(a.WorkCenter), wcUpper) &&
			strings.EqualFold(strings.TrimSpace(a.PackagingType), pkgType) &&
			strings.EqualFold(strings.TrimSpace(a.MachineType), "PACKING") &&
			strings.EqualFold(strings.TrimSpace(a.Status), "Active") &&
			strings.EqualFold(strings.TrimSpace(a.ItemNumber), strings.TrimSpace(itemNumber)) &&
			a.DefaultCTSec > 0 {
			return a.DefaultCTSec, a.DefaultMP, true
		}
	}
	return 0, 0, false
}

func lookupPrepareActivity(activities []imports.MasterActivityRow, pkgType string) (float64, float64, bool) {
	var ct, mp float64
	var found bool
	for _, a := range activities {
		if strings.EqualFold(strings.TrimSpace(a.ActivityScope), "ALL") &&
			strings.EqualFold(strings.TrimSpace(a.CalculationBasis), "UNIT") &&
			strings.EqualFold(strings.TrimSpace(a.PackagingType), pkgType) {
			ct, mp, found = a.DefaultCTSec, a.DefaultMP, true
		}
	}
	return ct, mp, found
}

func lookupLoadingRule(itemNumber string, rules []imports.MasterLoadingRuleRow) (imports.MasterLoadingRuleRow, bool) {
	for _, r := range rules {
		if strings.EqualFold(strings.TrimSpace(r.ItemNumber), strings.TrimSpace(itemNumber)) &&
			strings.EqualFold(strings.TrimSpace(r.Status), "Active") {
			return r, true
		}
	}
	return imports.MasterLoadingRuleRow{}, false
}

func lookupActivityByID(activities []imports.MasterActivityRow, actID string) (float64, float64, bool) {
	for _, a := range activities {
		if strings.EqualFold(strings.TrimSpace(a.ActivityID), strings.TrimSpace(actID)) &&
			strings.EqualFold(strings.TrimSpace(a.Status), "Active") {
			return a.DefaultCTSec, a.DefaultMP, true
		}
	}
	return 0, 0, false
}

func lookupProcessDefaultActivity(activities []imports.MasterActivityRow, wcUpper string) (float64, float64, bool) {
	var ct, mp float64
	var found bool
	for _, a := range activities {
		if strings.EqualFold(strings.TrimSpace(a.ActivityName), "Proses Produksi") &&
			strings.EqualFold(strings.TrimSpace(a.MachineType), "PROSES") &&
			strings.EqualFold(strings.TrimSpace(a.WorkCenter), wcUpper) &&
			strings.EqualFold(strings.TrimSpace(a.CalculationBasis), "CYCLE") &&
			strings.EqualFold(strings.TrimSpace(a.Status), "Active") {
			ct, mp, found = a.DefaultCTSec, a.DefaultMP, true
		}
	}
	return ct, mp, found
}

func lookupPouring(itemNumber string, rows []imports.MasterPouringRow) (imports.MasterPouringRow, bool) {
	for _, p := range rows {
		if strings.EqualFold(strings.TrimSpace(p.ItemNumber), strings.TrimSpace(itemNumber)) {
			return p, true
		}
	}
	return imports.MasterPouringRow{}, false
}

func lookupPouringActivity(activities []imports.MasterActivityRow, wcUpper, actName string) (float64, float64, bool) {
	for _, a := range activities {
		if strings.EqualFold(strings.TrimSpace(a.ActivityName), actName) &&
			strings.EqualFold(strings.TrimSpace(a.WorkCenter), wcUpper) &&
			strings.EqualFold(strings.TrimSpace(a.Status), "Active") &&
			strings.EqualFold(strings.TrimSpace(a.CalculationBasis), "UNIT") {
			return a.DefaultCTSec, a.DefaultMP, true
		}
	}
	return 0, 0, false
}

func lookupActivityByNameAndWC(activities []imports.MasterActivityRow, actName, wcUpper string) (float64, float64, bool) {
	for _, a := range activities {
		if strings.EqualFold(strings.TrimSpace(a.ActivityName), actName) &&
			strings.EqualFold(strings.TrimSpace(a.WorkCenter), wcUpper) &&
			strings.EqualFold(strings.TrimSpace(a.Status), "Active") {
			return a.DefaultCTSec, a.DefaultMP, true
		}
	}
	return 0, 0, false
}

func resolveOverride(row AxRowInput, overrides []imports.ProductionOverrideRow) (*imports.ProductionOverrideRow, string) {
	var matched []*imports.ProductionOverrideRow
	for i := range overrides {
		o := &overrides[i]
		if strings.EqualFold(strings.TrimSpace(o.ProductionOrder), strings.TrimSpace(row.Production)) &&
			strings.EqualFold(strings.TrimSpace(o.ProductionBatch), strings.TrimSpace(row.ProductionBatch)) {
			matched = append(matched, o)
		}
	}
	if len(matched) == 0 {
		return nil, "STANDARD"
	}
	if len(matched) > 1 {
		return nil, "DUPLICATE"
	}
	status := strings.ToUpper(strings.TrimSpace(matched[0].DataStatus))
	if status == "" {
		status = "CHECK INPUT"
	}
	return matched[0], status
}

func newIssue(row AxRowInput, field string, code ValidationErrorCode, msg string) RowValidationIssue {
	return RowValidationIssue{
		ProductionOrder: row.Production,
		ProductionBatch: row.ProductionBatch,
		WorkCenter:      row.WorkCenter,
		ItemNumber:      row.ItemNumber,
		ScheduleDate:    row.ScheduleDate.Format("2006-01-02"),
		Field:           field,
		Code:            code,
		Message:         fmt.Sprintf("%s (%s)", msg, code),
	}
}
