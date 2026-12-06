package repacking

import (
	"fmt"
	"strings"
)

type RejectedCycleTime struct {
	Row        int     `json:"row"`
	ItemNumber string  `json:"itemNumber"`
	WorkCenter string  `json:"workCenter"`
	Reason     string  `json:"reason"`
	CycleTime  float64 `json:"cycleTimeSec"`
	MP         float64 `json:"mp"`
	Weight     float64 `json:"beratPerKemasan"`
}

type cycleReviewChoices struct {
	WorkCenters map[int]string `json:"workCenters"`
	UseRows     []int          `json:"useRows"`
}

func applyCycleReviewChoices(cycles []MasterCycleTime, choices cycleReviewChoices) ([]MasterCycleTime, error) {
	type key struct{ item, center string }
	standardKey := func(row MasterCycleTime) key {
		return key{row.ItemNumber, lookupWorkCenterKey(row.WorkCenter)}
	}
	cycles = append([]MasterCycleTime(nil), cycles...)
	rowIndex := make(map[int]int, len(cycles))
	for index, row := range cycles {
		rowIndex[row.SourceRow] = index
	}
	for row, workCenter := range choices.WorkCenters {
		index, exists := rowIndex[row]
		if !exists || strings.TrimSpace(workCenter) == "" {
			return nil, fmt.Errorf("%w: pilihan work center baris %d tidak valid", ErrInvalidInput, row)
		}
		cycles[index].WorkCenter = workCenter
	}
	selected := make(map[key]int)
	for _, row := range choices.UseRows {
		index, exists := rowIndex[row]
		if !exists {
			return nil, fmt.Errorf("%w: pilihan cycle time baris %d tidak valid", ErrInvalidInput, row)
		}
		group := standardKey(cycles[index])
		if previous, exists := selected[group]; exists && previous != row {
			return nil, fmt.Errorf("%w: pilih satu baris standar per item dan work center", ErrInvalidInput)
		}
		selected[group] = row
	}
	result := cycles[:0]
	for _, row := range cycles {
		if selectedRow, exists := selected[standardKey(row)]; exists && selectedRow != row.SourceRow {
			continue
		}
		result = append(result, row)
	}
	return result, nil
}

func indexWorkCenters(centers []WorkCenter) map[string]WorkCenter {
	index := make(map[string]WorkCenter, len(centers))
	for _, center := range centers {
		key := lookupWorkCenterKey(center.WorkCenter)
		label := workCenterLabel(key)
		current, found := index[key]
		if !found || center.WorkCenter == label ||
			current.WorkCenter != label && center.ID < current.ID {
			index[key] = center
		}
	}
	return index
}

func validateWorkbookCycles(cycles []MasterCycleTime, centers map[string]WorkCenter) ([]MasterCycleTime, []RejectedCycleTime) {
	type standardKey struct{ item, center string }
	type values struct{ seconds, mp, kg float64 }
	seen := make(map[standardKey]values)
	conflicts := make(map[standardKey]bool)
	var eligible []MasterCycleTime
	rejected := []RejectedCycleTime{}
	reject := func(cycle MasterCycleTime, reason string) {
		rejected = append(rejected, RejectedCycleTime{
			Row: cycle.SourceRow, ItemNumber: cycle.ItemNumber, WorkCenter: cycle.WorkCenter, Reason: reason,
			CycleTime: cycle.CycleTimeSec, MP: cycle.MP, Weight: cycle.BeratPerKemasan,
		})
	}
	for _, cycle := range cycles {
		key := lookupWorkCenterKey(cycle.WorkCenter)
		center, found := centers[key]
		if cycle.WorkCenter == "" || !found {
			reject(cycle, "UNKNOWN_WORK_CENTER")
			continue
		}
		if center.MachineType != "packing" || center.Status != "active" || !isRepackingCenter(center.WorkCenter, true) {
			reject(cycle, "INELIGIBLE_WORK_CENTER")
			continue
		}
		standard := standardKey{cycle.ItemNumber, workCenterLabel(key)}
		value := values{cycle.CycleTimeSec, cycle.MP, cycle.BeratPerKemasan}
		if previous, duplicate := seen[standard]; duplicate && previous != value {
			conflicts[standard] = true
		}
		seen[standard] = value
		eligible = append(eligible, cycle)
	}
	var valid []MasterCycleTime
	for _, cycle := range eligible {
		label := workCenterLabel(lookupWorkCenterKey(cycle.WorkCenter))
		key := standardKey{cycle.ItemNumber, label}
		if conflicts[key] {
			reject(cycle, "CONFLICTING_CYCLE_TIME_ROWS")
			continue
		}
		if _, duplicate := seen[key]; !duplicate {
			continue
		}
		delete(seen, key)
		cycle.WorkCenter = label
		valid = append(valid, cycle)
	}
	return valid, rejected
}
