package engine

import (
	"strings"

	"kony-dashboard/apps/api/internal/imports"
)

// ResolvePackagingType mirrors the ax_data Packaging Type formula:
// 1) If MachineType != "PACKING", returns "".
// 2) Special exception: KONY-96 + CH-113/PS-2415 -> "DRUM 170 KG".
// 3) Matches active PACKING master_activity PackagingType contained in row.Text.
// 4) Returns "UNMAPPED" with a validation issue when no match is found.
func ResolvePackagingType(
	row AxRowInput,
	machineType string,
	activities []imports.MasterActivityRow,
) (string, *RowValidationIssue) {
	if machineType != "PACKING" {
		return "", nil
	}

	wcUpper := strings.ToUpper(strings.TrimSpace(row.WorkCenter))
	itemNameUpper := strings.ToUpper(strings.TrimSpace(row.ItemName))
	if wcUpper == "KONY-96" && itemNameUpper == "CH-113/PS-2415" {
		return "DRUM 170 KG", nil
	}

	textUpper := strings.ToUpper(strings.TrimSpace(row.Text))
	matched := ""
	for _, act := range activities {
		pkg := strings.TrimSpace(act.PackagingType)
		if pkg == "" {
			continue
		}
		if !strings.EqualFold(strings.TrimSpace(act.MachineType), "PACKING") {
			continue
		}
		if !strings.EqualFold(strings.TrimSpace(act.Status), "Active") {
			continue
		}
		if strings.Contains(textUpper, strings.ToUpper(pkg)) {
			// Excel LOOKUP(2, 1/...) takes the last matching row
			matched = pkg
		}
	}

	if matched != "" {
		return matched, nil
	}

	return "UNMAPPED", &RowValidationIssue{
		ProductionOrder: row.Production,
		ProductionBatch: row.ProductionBatch,
		WorkCenter:      row.WorkCenter,
		ItemNumber:      row.ItemNumber,
		ScheduleDate:    row.ScheduleDate.Format("2006-01-02"),
		Field:           "Packaging Type",
		Code:            ErrUnmapped,
		Message:         "Packaging type could not be mapped from Text: " + row.Text,
	}
}
