package imports

import (
	"fmt"
	"sort"
	"strings"
)

type Severity string

const (
	SeverityError   Severity = "error"
	SeverityWarning Severity = "warning"
)

type CaseVariantOption struct {
	Value string `json:"value"`
	Count int    `json:"count"`
}

type ValidationIssue struct {
	RowNumber          int                 `json:"rowNumber"`
	Field              string              `json:"field"`
	Code               string              `json:"code"`
	Message            string              `json:"message"`
	Severity           Severity            `json:"severity"`
	Variants           []CaseVariantOption `json:"variants,omitempty"`
	SuggestedCanonical string              `json:"suggestedCanonical,omitempty"`
	Resolution         string              `json:"resolution,omitempty"`
}

type ValidationReport struct {
	TotalRows   int               `json:"totalRows"`
	ValidRows   int               `json:"validRows"`
	InvalidRows int               `json:"invalidRows"`
	Warnings    []ValidationIssue `json:"warnings"`
	Errors      []ValidationIssue `json:"errors"`
}

type caseTracker struct {
	firstRow map[string]int
	counts   map[string]map[string]int
}

func newCaseTracker() *caseTracker {
	return &caseTracker{
		firstRow: make(map[string]int),
		counts:   make(map[string]map[string]int),
	}
}

func (ct *caseTracker) add(val string, rowNumber int) {
	if val == "" {
		return
	}
	fold := strings.ToUpper(val)
	if _, ok := ct.firstRow[fold]; !ok {
		ct.firstRow[fold] = rowNumber
		ct.counts[fold] = make(map[string]int)
	}
	ct.counts[fold][val]++
}

func (ct *caseTracker) warnings(field, code string) []ValidationIssue {
	folds := make([]string, 0, len(ct.counts))
	for fold, variants := range ct.counts {
		if len(variants) > 1 {
			folds = append(folds, fold)
		}
	}
	sort.Strings(folds)

	out := make([]ValidationIssue, 0, len(folds))
	for _, fold := range folds {
		variants := ct.counts[fold]
		opts := make([]CaseVariantOption, 0, len(variants))
		for val, cnt := range variants {
			opts = append(opts, CaseVariantOption{Value: val, Count: cnt})
		}
		sort.Slice(opts, func(i, j int) bool {
			if opts[i].Count != opts[j].Count {
				return opts[i].Count > opts[j].Count
			}
			return opts[i].Value < opts[j].Value
		})

		parts := make([]string, 0, len(opts))
		for _, o := range opts {
			parts = append(parts, fmt.Sprintf("%q (%d rows)", o.Value, o.Count))
		}
		out = append(out, ValidationIssue{
			RowNumber:          ct.firstRow[fold],
			Field:              field,
			Code:               code,
			Message:            fmt.Sprintf("Case-only variants in %s: %s", field, strings.Join(parts, ", ")),
			Severity:           SeverityWarning,
			Variants:           opts,
			SuggestedCanonical: opts[0].Value,
		})
	}
	return out
}

func ValidateRows(extraHeaders []string, rows []RawSourceRow) ([]NormalizedRow, ValidationReport) {
	report := ValidationReport{
		TotalRows: len(rows),
		Warnings:  []ValidationIssue{},
		Errors:    []ValidationIssue{},
	}

	for _, extra := range extraHeaders {
		report.Warnings = append(report.Warnings, ValidationIssue{
			RowNumber: 1,
			Field:     extra,
			Code:      "extra_column_ignored",
			Message:   fmt.Sprintf("extra column %q is ignored", extra),
			Severity:  SeverityWarning,
		})
	}

	knownStatusesFold := make(map[string]string, len(KnownStatuses))
	for k := range KnownStatuses {
		knownStatusesFold[strings.ToUpper(k)] = k
	}

	seenProduction := make(map[string]int, len(rows))
	normalized := make([]NormalizedRow, 0, len(rows))

	wcTracker := newCaseTracker()
	poolTracker := newCaseTracker()
	prodTracker := newCaseTracker()
	moduleTracker := newCaseTracker()
	remainTracker := newCaseTracker()
	statusCaseCounts := make(map[string]int)
	statusCaseFirstRow := make(map[string]int)
	itemNamesByCode := make(map[string]*caseTracker)

	var blankRemainCount, blankRemainFirstRow int
	var blankModuleCount, blankModuleFirstRow int

	for _, raw := range rows {
		var rowErrors []ValidationIssue

		prodCode := CleanText(raw.Production)
		if prodCode == "" {
			rowErrors = append(rowErrors, ValidationIssue{
				RowNumber: raw.RowNumber,
				Field:     "Production",
				Code:      "required_missing",
				Message:   "Production identifier is required",
				Severity:  SeverityError,
			})
		} else if firstRow, dup := seenProduction[prodCode]; dup {
			rowErrors = append(rowErrors, ValidationIssue{
				RowNumber: raw.RowNumber,
				Field:     "Production",
				Code:      "duplicate_production",
				Message:   fmt.Sprintf("duplicate Production identifier %q (first seen at row %d)", prodCode, firstRow),
				Severity:  SeverityError,
			})
		} else {
			seenProduction[prodCode] = raw.RowNumber
		}

		itemNumber := CleanText(raw.ItemNumber)
		if itemNumber == "" {
			rowErrors = append(rowErrors, ValidationIssue{
				RowNumber: raw.RowNumber,
				Field:     "Item number",
				Code:      "required_missing",
				Message:   "Item number is required",
				Severity:  SeverityError,
			})
		}

		textDesc := CleanText(raw.Text)
		if textDesc == "" {
			rowErrors = append(rowErrors, ValidationIssue{
				RowNumber: raw.RowNumber,
				Field:     "Text",
				Code:      "required_missing",
				Message:   "Text is required",
				Severity:  SeverityError,
			})
		}

		qtyCanonical, qtyErr := NormalizeQuantity(raw.Quantity)
		if qtyErr != nil {
			rowErrors = append(rowErrors, ValidationIssue{
				RowNumber: raw.RowNumber,
				Field:     "Quantity",
				Code:      "invalid_quantity",
				Message:   qtyErr.Error(),
				Severity:  SeverityError,
			})
		}

		status := CleanText(raw.Status)
		if status == "" {
			rowErrors = append(rowErrors, ValidationIssue{
				RowNumber: raw.RowNumber,
				Field:     "Status",
				Code:      "required_missing",
				Message:   "Status is required",
				Severity:  SeverityError,
			})
		} else if _, known := KnownStatuses[status]; !known {
			if _, foldMatch := knownStatusesFold[strings.ToUpper(status)]; foldMatch {
				statusCaseCounts[status]++
				if _, ok := statusCaseFirstRow[status]; !ok {
					statusCaseFirstRow[status] = raw.RowNumber
				}
			} else {
				report.Warnings = append(report.Warnings, ValidationIssue{
					RowNumber: raw.RowNumber,
					Field:     "Status",
					Code:      "unknown_status",
					Message:   fmt.Sprintf("unrecognized status %q retained as raw value", status),
					Severity:  SeverityWarning,
				})
			}
		}

		pool := CleanText(raw.Pool)
		if pool == "" {
			rowErrors = append(rowErrors, ValidationIssue{
				RowNumber: raw.RowNumber,
				Field:     "Pool",
				Code:      "required_missing",
				Message:   "Pool is required",
				Severity:  SeverityError,
			})
		}

		workCenterKey := CleanText(raw.WorkCenter)
		if workCenterKey == "" {
			rowErrors = append(rowErrors, ValidationIssue{
				RowNumber: raw.RowNumber,
				Field:     "Work center",
				Code:      "required_missing",
				Message:   "Work center is required",
				Severity:  SeverityError,
			})
		}

		batch := CleanText(raw.ProductionBatch)
		if batch == "" {
			rowErrors = append(rowErrors, ValidationIssue{
				RowNumber: raw.RowNumber,
				Field:     "Production Batch",
				Code:      "required_missing",
				Message:   "Production Batch is required",
				Severity:  SeverityError,
			})
		}

		schedDate, dateErr := ParseScheduleDate(raw.ScheduleDate)
		if dateErr != nil {
			rowErrors = append(rowErrors, ValidationIssue{
				RowNumber: raw.RowNumber,
				Field:     "Schedule date",
				Code:      "invalid_schedule_date",
				Message:   dateErr.Error(),
				Severity:  SeverityError,
			})
		}

		itemName := CleanText(raw.ItemName)
		if itemName == "" {
			rowErrors = append(rowErrors, ValidationIssue{
				RowNumber: raw.RowNumber,
				Field:     "Item name",
				Code:      "required_missing",
				Message:   "Item name is required",
				Severity:  SeverityError,
			})
		}

		remainStatus := NormalizeNullableText(raw.RemainStatus)
		if remainStatus == nil {
			blankRemainCount++
			if blankRemainFirstRow == 0 {
				blankRemainFirstRow = raw.RowNumber
			}
		}

		moduleID := NormalizeNullableText(raw.ModuleID)
		if moduleID == nil {
			blankModuleCount++
			if blankModuleFirstRow == 0 {
				blankModuleFirstRow = raw.RowNumber
			}
		}

		if len(rowErrors) > 0 {
			report.InvalidRows++
			report.Errors = append(report.Errors, rowErrors...)
			continue
		}

		wcTracker.add(workCenterKey, raw.RowNumber)
		poolTracker.add(pool, raw.RowNumber)
		prodTracker.add(prodCode, raw.RowNumber)
		if moduleID != nil {
			moduleTracker.add(*moduleID, raw.RowNumber)
		}
		if remainStatus != nil {
			remainTracker.add(*remainStatus, raw.RowNumber)
		}
		tracker, ok := itemNamesByCode[itemNumber]
		if !ok {
			tracker = newCaseTracker()
			itemNamesByCode[itemNumber] = tracker
		}
		tracker.add(itemName, raw.RowNumber)

		norm := NormalizedRow{
			RowNumber:             raw.RowNumber,
			ProductionCode:        prodCode,
			ItemNumber:            itemNumber,
			TextDescription:       textDesc,
			QuantityCanonical:     qtyCanonical,
			Status:                status,
			RemainStatus:          remainStatus,
			Pool:                  pool,
			WorkCenterRaw:         workCenterKey,
			WorkCenterKey:         workCenterKey,
			WorkCenterCasefoldKey: strings.ToUpper(workCenterKey),
			ProductionBatch:       batch,
			ScheduleDate:          schedDate,
			ModuleID:              moduleID,
			ItemName:              itemName,
		}
		norm.RowHash = ComputeRowHash(norm)
		normalized = append(normalized, norm)
		report.ValidRows++
	}

	// Summarize case-only variants & hygiene warnings without flooding per-row output.
	report.Warnings = append(report.Warnings, wcTracker.warnings("Work center", "work_center_case_variant")...)
	report.Warnings = append(report.Warnings, poolTracker.warnings("Pool", "pool_case_variant")...)
	report.Warnings = append(report.Warnings, prodTracker.warnings("Production", "production_case_variant")...)
	report.Warnings = append(report.Warnings, moduleTracker.warnings("ModuleID", "module_id_case_variant")...)
	report.Warnings = append(report.Warnings, remainTracker.warnings("Remain status", "remain_status_case_variant")...)

	if len(statusCaseCounts) > 0 {
		badStatuses := make([]string, 0, len(statusCaseCounts))
		for s := range statusCaseCounts {
			badStatuses = append(badStatuses, s)
		}
		sort.Strings(badStatuses)
		for _, s := range badStatuses {
			canonical := knownStatusesFold[strings.ToUpper(s)]
			cnt := statusCaseCounts[s]
			report.Warnings = append(report.Warnings, ValidationIssue{
				RowNumber:          statusCaseFirstRow[s],
				Field:              "Status",
				Code:               "status_case_mismatch",
				Message:            fmt.Sprintf("Status %q (%d rows) differs only by casing from standard %q", s, cnt, canonical),
				Severity:           SeverityWarning,
				Variants:           []CaseVariantOption{{Value: s, Count: cnt}, {Value: canonical, Count: 0}},
				SuggestedCanonical: canonical,
			})
		}
	}

	itemCodes := make([]string, 0, len(itemNamesByCode))
	for code := range itemNamesByCode {
		itemCodes = append(itemCodes, code)
	}
	sort.Strings(itemCodes)
	for _, code := range itemCodes {
		for _, w := range itemNamesByCode[code].warnings("Item name", "item_name_case_mismatch") {
			w.Message = fmt.Sprintf("Item %s — %s", code, w.Message)
			report.Warnings = append(report.Warnings, w)
		}
	}

	if blankRemainCount > 0 {
		report.Warnings = append(report.Warnings, ValidationIssue{
			RowNumber: blankRemainFirstRow,
			Field:     "Remain status",
			Code:      "nullable_blank",
			Message:   fmt.Sprintf("Remain status is blank on %d row(s) (stored as NULL)", blankRemainCount),
			Severity:  SeverityWarning,
		})
	}
	if blankModuleCount > 0 {
		report.Warnings = append(report.Warnings, ValidationIssue{
			RowNumber: blankModuleFirstRow,
			Field:     "ModuleID",
			Code:      "nullable_blank",
			Message:   fmt.Sprintf("ModuleID is blank on %d row(s) (stored as NULL)", blankModuleCount),
			Severity:  SeverityWarning,
		})
	}

	return normalized, report
}
