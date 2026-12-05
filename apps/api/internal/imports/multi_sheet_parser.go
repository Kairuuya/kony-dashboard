package imports

import (
	"context"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"

	"github.com/xuri/excelize/v2"
)

type MasterWorkCenterRow struct {
	RowNo             int
	WorkCenter        string
	MachineType       string
	PairingWorkCenter string
	Status            string
}

type MasterActivityRow struct {
	ActivityID       string
	ActivityName     string
	ActivityScope    string
	MachineType      string
	WorkCenter       string
	PackagingType    string
	CalculationBasis string
	ItemNumber       string
	DefaultCTSec     float64
	DefaultMP        float64
	Status           string
}

type MasterLoadingRuleRow struct {
	ItemNumber  string
	ProductName string
	LoadingType string
	ActivityID  string
	Status      string
}

type MasterProcessRuleRow struct {
	RuleID          string
	FromItemNumber  string
	FromProduct     string
	ToItemNumber    string
	ToProduct       string
	WorkCenter      string
	ProcessType     string
	AdditionalCycle float64
	Status          string
}

type MasterPouringRow struct {
	ItemNumber      string
	ProductName     string
	BasisQuantityKg float64
	SakPerBasis     float64
	DrumPerBasis    float64
	Status          string
	MappingStatus   string
}

type ProductionOverrideRow struct {
	ProductionOrder     string
	ProductionBatch     string
	OverrideCTSec       *float64
	OverrideMP          *float64
	OverrideCycle       *float64
	OverridePouringSak  *float64
	OverridePouringDrum *float64
	DataStatus          string
}

type ProductionActualRow struct {
	ProductionOrder       string
	ProductionBatch       string
	ScheduleDate          *time.Time
	ActualProductionDate  *time.Time
	ItemNumber            string
	ProductName           string
	WorkCenter            string
	PlanningQuantityKg    float64
	ActualMaterialInputKg float64
	ActualOutputKg        float64
	LossKg                float64
	DataStatus            string
}

type WorkingHoursRow struct {
	WorkDate            time.Time
	Shift               string
	ActualMP            float64
	WorkingHours        float64
	OvertimeMH          float64
	TotalWorkingHoursMH float64
	Remarks             string
}

type DailyActivityRow struct {
	ActivityDate   time.Time
	ActivityID     string
	ActivityName   string
	ActivityType   string
	LoadingHoursMH float64
	DataStatus     string
}

type AdditionalScheduleRow struct {
	ScheduleDate   time.Time
	WorkCenter     string
	ActivityName   string
	ActivityID     string
	Cycle          float64
	CTSec          float64
	MP             float64
	LoadingHoursMH float64
	DataStatus     string
}

type MultiSheetWorkbook struct {
	Primary             ParsedWorkbook
	MasterWorkCenters   []MasterWorkCenterRow
	MasterActivities    []MasterActivityRow
	MasterLoadingRules  []MasterLoadingRuleRow
	MasterProcessRules  []MasterProcessRuleRow
	MasterPouring       []MasterPouringRow
	ProductionOverrides []ProductionOverrideRow
	ProductionActuals   []ProductionActualRow
	WorkingHours        []WorkingHoursRow
	DailyActivities     []DailyActivityRow
	AdditionalSchedules []AdditionalScheduleRow
	Warnings            []string
}

// ParseMultiSheetWorkbook parses raw_ax (or Sheet1) alongside all KONY master and input sheets.
func ParseMultiSheetWorkbook(ctx context.Context, r io.Reader) (MultiSheetWorkbook, error) {
	f, err := excelize.OpenReader(r, excelize.Options{
		UnzipSizeLimit:    maxWorkbookUnzipBytes,
		UnzipXMLSizeLimit: maxWorkbookXMLBytes,
	})
	if err != nil {
		return MultiSheetWorkbook{}, fmt.Errorf("open xlsx workbook: %w", err)
	}
	defer func() { _ = f.Close() }()

	sheetList := f.GetSheetList()
	if len(sheetList) == 0 {
		return MultiSheetWorkbook{}, fmt.Errorf("workbook contains no worksheets")
	}

	primary, err := parsePrimaryFromFile(ctx, f, sheetList)
	if err != nil {
		return MultiSheetWorkbook{}, err
	}

	out := MultiSheetWorkbook{Primary: primary}

	readOptionalSheet(ctx, f, "master_work_center", &out.Warnings, func(idx map[string]int, cols []string) {
		wc := strings.TrimSpace(colVal(cols, idx, "Work Center"))
		if wc == "" {
			return
		}
		out.MasterWorkCenters = append(out.MasterWorkCenters, MasterWorkCenterRow{
			RowNo:             parseIntVal(colVal(cols, idx, "No")),
			WorkCenter:        wc,
			MachineType:       strings.TrimSpace(colVal(cols, idx, "Machine Type")),
			PairingWorkCenter: strings.TrimSpace(colVal(cols, idx, "Pairing Work Center")),
			Status:            defaultString(colVal(cols, idx, "Status"), "Active"),
		})
	})

	readOptionalSheet(ctx, f, "master_activity", &out.Warnings, func(idx map[string]int, cols []string) {
		actID := strings.TrimSpace(colVal(cols, idx, "Activity ID"))
		actName := strings.TrimSpace(colVal(cols, idx, "Activity Name"))
		if actID == "" && actName == "" {
			return
		}
		out.MasterActivities = append(out.MasterActivities, MasterActivityRow{
			ActivityID:       actID,
			ActivityName:     actName,
			ActivityScope:    strings.TrimSpace(colVal(cols, idx, "Activity Scope")),
			MachineType:      strings.TrimSpace(colVal(cols, idx, "Machine Type")),
			WorkCenter:       strings.TrimSpace(colVal(cols, idx, "Work Center")),
			PackagingType:    strings.TrimSpace(colVal(cols, idx, "Packaging Type")),
			CalculationBasis: strings.TrimSpace(colVal(cols, idx, "Calculation Basis")),
			ItemNumber:       strings.TrimSpace(colVal(cols, idx, "Item Number")),
			DefaultCTSec:     parseFloatVal(colVal(cols, idx, "Default CT (Sec)")),
			DefaultMP:        parseFloatVal(colVal(cols, idx, "Default MP")),
			Status:           defaultString(colVal(cols, idx, "Status"), "Active"),
		})
	})

	readOptionalSheet(ctx, f, "master_loading_rule", &out.Warnings, func(idx map[string]int, cols []string) {
		item := strings.TrimSpace(colVal(cols, idx, "Item Number"))
		if item == "" {
			return
		}
		out.MasterLoadingRules = append(out.MasterLoadingRules, MasterLoadingRuleRow{
			ItemNumber:  item,
			ProductName: strings.TrimSpace(colVal(cols, idx, "Product Name")),
			LoadingType: strings.TrimSpace(colVal(cols, idx, "Loading Type")),
			ActivityID:  strings.TrimSpace(colVal(cols, idx, "Activity ID")),
			Status:      defaultString(colVal(cols, idx, "Status"), "Active"),
		})
	})

	readOptionalSheet(ctx, f, "master_process_rule", &out.Warnings, func(idx map[string]int, cols []string) {
		ruleID := strings.TrimSpace(colVal(cols, idx, "Rule ID"))
		if ruleID == "" {
			return
		}
		out.MasterProcessRules = append(out.MasterProcessRules, MasterProcessRuleRow{
			RuleID:          ruleID,
			FromItemNumber:  strings.TrimSpace(colVal(cols, idx, "From Item Number")),
			FromProduct:     strings.TrimSpace(colVal(cols, idx, "From Product")),
			ToItemNumber:    strings.TrimSpace(colVal(cols, idx, "To Item Number")),
			ToProduct:       strings.TrimSpace(colVal(cols, idx, "To Product")),
			WorkCenter:      strings.TrimSpace(colVal(cols, idx, "Work Center")),
			ProcessType:     strings.TrimSpace(colVal(cols, idx, "Process Type")),
			AdditionalCycle: parseFloatVal(colVal(cols, idx, "Additional Cycle")),
			Status:          defaultString(colVal(cols, idx, "Status"), "Active"),
		})
	})

	readOptionalSheet(ctx, f, "master_pouring", &out.Warnings, func(idx map[string]int, cols []string) {
		item := strings.TrimSpace(colVal(cols, idx, "Item Number"))
		if item == "" {
			return
		}
		out.MasterPouring = append(out.MasterPouring, MasterPouringRow{
			ItemNumber:      item,
			ProductName:     strings.TrimSpace(colVal(cols, idx, "Product Name")),
			BasisQuantityKg: parseFloatVal(colVal(cols, idx, "Basis Quantity (Kg)")),
			SakPerBasis:     parseFloatVal(colVal(cols, idx, "Sak per Basis")),
			DrumPerBasis:    parseFloatVal(colVal(cols, idx, "Drum per Basis")),
			Status:          defaultString(colVal(cols, idx, "Status"), "Active"),
			MappingStatus:   strings.TrimSpace(colVal(cols, idx, "Mapping Status")),
		})
	})

	readOptionalSheet(ctx, f, "production_override_input", &out.Warnings, func(idx map[string]int, cols []string) {
		order := strings.TrimSpace(colVal(cols, idx, "Production Order"))
		if order == "" {
			return
		}
		out.ProductionOverrides = append(out.ProductionOverrides, ProductionOverrideRow{
			ProductionOrder:     order,
			ProductionBatch:     strings.TrimSpace(colVal(cols, idx, "Production Batch")),
			OverrideCTSec:       parseNullableFloatVal(colVal(cols, idx, "Override CT (Sec)")),
			OverrideMP:          parseNullableFloatVal(colVal(cols, idx, "Override MP")),
			OverrideCycle:       parseNullableFloatVal(colVal(cols, idx, "Override Cycle")),
			OverridePouringSak:  parseNullableFloatVal(colVal(cols, idx, "Override Pouring Sak")),
			OverridePouringDrum: parseNullableFloatVal(colVal(cols, idx, "Override Pouring Drum")),
			DataStatus:          strings.TrimSpace(colVal(cols, idx, "Data Status")),
		})
	})

	readOptionalSheet(ctx, f, "production_actual_input", &out.Warnings, func(idx map[string]int, cols []string) {
		order := strings.TrimSpace(colVal(cols, idx, "Production Order"))
		if order == "" {
			return
		}
		actualOut := colVal(cols, idx, "Actual FG Output (Kg)")
		if strings.TrimSpace(actualOut) == "" {
			actualOut = colVal(cols, idx, "Actual Output (Kg)")
		}
		out.ProductionActuals = append(out.ProductionActuals, ProductionActualRow{
			ProductionOrder:       order,
			ProductionBatch:       strings.TrimSpace(colVal(cols, idx, "Production Batch")),
			ScheduleDate:          parseExcelDatePtr(colVal(cols, idx, "Schedule Date")),
			ActualProductionDate:  parseExcelDatePtr(colVal(cols, idx, "Actual Production Date")),
			ItemNumber:            strings.TrimSpace(colVal(cols, idx, "Item Number")),
			ProductName:           strings.TrimSpace(colVal(cols, idx, "Product Name")),
			WorkCenter:            strings.TrimSpace(colVal(cols, idx, "Work Center")),
			PlanningQuantityKg:    parseFloatVal(colVal(cols, idx, "Planning Quantity (Kg)")),
			ActualMaterialInputKg: parseFloatVal(colVal(cols, idx, "Actual Material Input (Kg)")),
			ActualOutputKg:        parseFloatVal(actualOut),
			LossKg:                parseFloatVal(colVal(cols, idx, "Loss (Kg)")),
			DataStatus:            strings.TrimSpace(colVal(cols, idx, "Data Status")),
		})
	})

	readOptionalSheet(ctx, f, "working_hours_input", &out.Warnings, func(idx map[string]int, cols []string) {
		dt := parseExcelDatePtr(colVal(cols, idx, "Date"))
		if dt == nil {
			return
		}
		out.WorkingHours = append(out.WorkingHours, WorkingHoursRow{
			WorkDate:            *dt,
			Shift:               strings.TrimSpace(colVal(cols, idx, "Shift")),
			ActualMP:            parseFloatVal(colVal(cols, idx, "Actual MP")),
			WorkingHours:        parseFloatVal(colVal(cols, idx, "Working Hours (Hours)")),
			OvertimeMH:          parseFloatVal(colVal(cols, idx, "Overtime (MH)")),
			TotalWorkingHoursMH: parseFloatVal(colVal(cols, idx, "Total Working Hours (MH)")),
			Remarks:             strings.TrimSpace(colVal(cols, idx, "Remarks")),
		})
	})

	readOptionalSheet(ctx, f, "daily_activity", &out.Warnings, func(idx map[string]int, cols []string) {
		dt := parseExcelDatePtr(colVal(cols, idx, "Date"))
		if dt == nil {
			return
		}
		out.DailyActivities = append(out.DailyActivities, DailyActivityRow{
			ActivityDate:   *dt,
			ActivityID:     strings.TrimSpace(colVal(cols, idx, "Activity ID")),
			ActivityName:   strings.TrimSpace(colVal(cols, idx, "Activity Name")),
			ActivityType:   "DAILY",
			LoadingHoursMH: parseFloatVal(colVal(cols, idx, "Loading Hours")),
			DataStatus:     "READY",
		})
	})

	readOptionalSheet(ctx, f, "daily_activity_input", &out.Warnings, func(idx map[string]int, cols []string) {
		dt := parseExcelDatePtr(colVal(cols, idx, "Date"))
		if dt == nil {
			return
		}
		actType := strings.ToUpper(strings.TrimSpace(colVal(cols, idx, "Activity Type")))
		status := defaultString(colVal(cols, idx, "Data Status"), "READY")
		// daily_activity already includes ROUTINE totals; only store SUPPORTING hours or non-READY input rows for validation.
		if actType != "SUPPORTING" && strings.EqualFold(status, "READY") {
			return
		}
		out.DailyActivities = append(out.DailyActivities, DailyActivityRow{
			ActivityDate:   *dt,
			ActivityID:     strings.TrimSpace(colVal(cols, idx, "Activity ID")),
			ActivityName:   strings.TrimSpace(colVal(cols, idx, "Activity Name")),
			ActivityType:   actType,
			LoadingHoursMH: parseFloatVal(colVal(cols, idx, "Loading Hours (MH)")),
			DataStatus:     status,
		})
	})

	readOptionalSheet(ctx, f, "schedule_additional_input", &out.Warnings, func(idx map[string]int, cols []string) {
		dt := parseExcelDatePtr(colVal(cols, idx, "Schedule Date"))
		if dt == nil {
			return
		}
		out.AdditionalSchedules = append(out.AdditionalSchedules, AdditionalScheduleRow{
			ScheduleDate:   *dt,
			WorkCenter:     strings.TrimSpace(colVal(cols, idx, "Work Center")),
			ActivityName:   strings.TrimSpace(colVal(cols, idx, "Activity Name")),
			ActivityID:     strings.TrimSpace(colVal(cols, idx, "Activity ID")),
			Cycle:          parseFloatVal(colVal(cols, idx, "Cycle")),
			CTSec:          parseFloatVal(colVal(cols, idx, "CT (Sec)")),
			MP:             parseFloatVal(colVal(cols, idx, "MP")),
			LoadingHoursMH: parseFloatVal(colVal(cols, idx, "Loading Hours (MH)")),
			DataStatus:     defaultString(colVal(cols, idx, "Data Status"), "READY"),
		})
	})

	return out, nil
}

func parsePrimaryFromFile(ctx context.Context, f *excelize.File, sheetList []string) (ParsedWorkbook, error) {
	// Prefer raw_ax if present, otherwise fall back to selectWorksheet
	prioritized := make([]string, 0, len(sheetList))
	for _, s := range sheetList {
		if strings.EqualFold(s, "raw_ax") {
			prioritized = append([]string{s}, prioritized...)
		} else {
			prioritized = append(prioritized, s)
		}
	}

	selectedSheet, headerIdx, extraHeaders, err := selectWorksheet(f, prioritized)
	if err != nil {
		return ParsedWorkbook{}, err
	}

	rowsIter, err := f.Rows(selectedSheet)
	if err != nil {
		return ParsedWorkbook{}, fmt.Errorf("read rows from %q: %w", selectedSheet, err)
	}
	defer func() { _ = rowsIter.Close() }()

	var parsedRows []RawSourceRow
	rowNum := 0
	for rowsIter.Next() {
		if err := ctx.Err(); err != nil {
			return ParsedWorkbook{}, err
		}
		rowNum++
		if rowNum > maxWorkbookRows {
			return ParsedWorkbook{}, fmt.Errorf("workbook exceeds maximum supported rows (%d)", maxWorkbookRows)
		}
		if rowNum == 1 {
			continue
		}
		cols, err := rowsIter.Columns(excelize.Options{RawCellValue: true})
		if err != nil {
			return ParsedWorkbook{}, fmt.Errorf("read row %d: %w", rowNum, err)
		}
		if isCompletelyBlankRow(cols) {
			continue
		}
		parsedRows = append(parsedRows, RawSourceRow{
			RowNumber:       rowNum,
			Production:      cellAt(cols, headerIdx["Production"]),
			ItemNumber:      cellAt(cols, headerIdx["Item number"]),
			Text:            cellAt(cols, headerIdx["Text"]),
			Quantity:        cellAt(cols, headerIdx["Quantity"]),
			Status:          cellAt(cols, headerIdx["Status"]),
			RemainStatus:    cellAt(cols, headerIdx["Remain status"]),
			Pool:            cellAt(cols, headerIdx["Pool"]),
			WorkCenter:      cellAt(cols, headerIdx["Work center"]),
			ProductionBatch: cellAt(cols, headerIdx["Production Batch"]),
			ScheduleDate:    cellAt(cols, headerIdx["Schedule date"]),
			ModuleID:        cellAt(cols, headerIdx["ModuleID"]),
			ItemName:        cellAt(cols, headerIdx["Item name"]),
		})
	}
	if err := rowsIter.Error(); err != nil {
		return ParsedWorkbook{}, err
	}
	return ParsedWorkbook{
		SheetName:    selectedSheet,
		ExtraHeaders: extraHeaders,
		Rows:         parsedRows,
	}, nil
}

func readOptionalSheet(
	ctx context.Context,
	f *excelize.File,
	sheetName string,
	warnings *[]string,
	onRow func(headerIdx map[string]int, cols []string),
) {
	rowsIter, err := f.Rows(sheetName)
	if err != nil {
		*warnings = append(*warnings, fmt.Sprintf("optional sheet %q not found", sheetName))
		return
	}
	defer func() { _ = rowsIter.Close() }()

	headerIdx := map[string]int{}
	rowNum := 0
	for rowsIter.Next() {
		if ctx.Err() != nil {
			return
		}
		rowNum++
		cols, err := rowsIter.Columns(excelize.Options{RawCellValue: true})
		if err != nil {
			continue
		}
		if rowNum == 1 {
			for i, h := range cols {
				trimmed := strings.TrimSpace(h)
				if trimmed != "" {
					if _, exists := headerIdx[trimmed]; !exists {
						headerIdx[trimmed] = i
					}
				}
			}
			continue
		}
		if isCompletelyBlankRow(cols) {
			continue
		}
		onRow(headerIdx, cols)
	}
}

func colVal(cols []string, idx map[string]int, name string) string {
	pos, ok := idx[name]
	if !ok {
		return ""
	}
	return cellAt(cols, pos)
}

func defaultString(val, fallback string) string {
	trimmed := strings.TrimSpace(val)
	if trimmed == "" {
		return fallback
	}
	return trimmed
}

func parseIntVal(raw string) int {
	v, err := strconv.Atoi(strings.TrimSpace(raw))
	if err != nil {
		return 0
	}
	return v
}

func parseFloatVal(raw string) float64 {
	v, err := strconv.ParseFloat(strings.TrimSpace(raw), 64)
	if err != nil {
		return 0
	}
	return v
}

func parseNullableFloatVal(raw string) *float64 {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return nil
	}
	v, err := strconv.ParseFloat(trimmed, 64)
	if err != nil {
		return nil
	}
	return &v
}

func parseExcelDatePtr(raw string) *time.Time {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return nil
	}
	if serial, err := strconv.ParseFloat(trimmed, 64); err == nil && serial > 1000 {
		t, err := excelize.ExcelDateToTime(serial, false)
		if err == nil {
			d := time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
			return &d
		}
	}
	for _, layout := range []string{"2006-01-02", "02/01/2006", "2006/01/02", time.RFC3339} {
		if t, err := time.Parse(layout, trimmed); err == nil {
			d := time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
			return &d
		}
	}
	return nil
}
