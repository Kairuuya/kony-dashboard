package repacking

import (
	"fmt"
	"io"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/xuri/excelize/v2"
)

type ParsedWorkbook struct {
	RawAX        []RawAXRow
	Employees    []Employee
	CycleTimes   []MasterCycleTime
	WorkCenters  []WorkCenter
	RawAXSkipped int
	SkippedCount int
}

func ParseWorkbook(r io.Reader, filename string) (*ParsedWorkbook, error) {
	ext := strings.ToLower(strings.TrimSpace(filepath.Ext(filename)))
	if ext != ".xlsx" && ext != ".xlsm" {
		return nil, fmt.Errorf("%w: unsupported file extension %q (only .xlsx and .xlsm are supported)", ErrInvalidInput, ext)
	}

	f, err := excelize.OpenReader(r)
	if err != nil {
		return nil, fmt.Errorf("%w: invalid excel workbook: %v", ErrInvalidInput, err)
	}
	defer func() { _ = f.Close() }()

	sheetByKey := make(map[string]string)
	for _, name := range f.GetSheetList() {
		sheetByKey[normalizeKey(name)] = name
	}

	out := &ParsedWorkbook{}
	foundAny := false

	if name, ok := sheetByKey["raw_ax"]; ok {
		foundAny = true
		rows, skipped, err := parseRawAXSheet(f, name)
		if err != nil {
			return nil, err
		}
		out.RawAX = rows
		out.RawAXSkipped = skipped
		out.SkippedCount += skipped
	}

	if name, ok := sheetByKey["master_employee"]; ok {
		foundAny = true
		rows, skipped, err := parseEmployeesSheet(f, name)
		if err != nil {
			return nil, err
		}
		out.Employees = rows
		out.SkippedCount += skipped
	}

	if name, ok := sheetByKey["master_cycletime"]; ok {
		foundAny = true
		rows, skipped, err := parseCycleTimeSheet(f, name)
		if err != nil {
			return nil, err
		}
		out.CycleTimes = rows
		out.SkippedCount += skipped
	}

	if name, ok := sheetByKey["master_work_center"]; ok {
		foundAny = true
		rows, skipped, err := parseWorkCentersSheet(f, name)
		if err != nil {
			return nil, err
		}
		out.WorkCenters = rows
		out.SkippedCount += skipped
	}

	if !foundAny {
		return nil, fmt.Errorf("%w: workbook must contain at least one of raw_ax, master_employee, master_cycletime, or master_work_center", ErrInvalidInput)
	}

	return out, nil
}

func parseRawAXSheet(f *excelize.File, sheet string) ([]RawAXRow, int, error) {
	rows, err := f.GetRows(sheet, excelize.Options{RawCellValue: true})
	if err != nil {
		return nil, 0, fmt.Errorf("read sheet %s: %w", sheet, err)
	}
	if len(rows) < 2 {
		return nil, 0, nil
	}
	col := headerMap(rows[0])
	props, err := f.GetWorkbookProps()
	if err != nil {
		return nil, 0, fmt.Errorf("read workbook properties: %w", err)
	}
	date1904 := props.Date1904 != nil && *props.Date1904
	var result []RawAXRow
	skipped := 0
	for i, r := range rows[1:] {
		if strings.TrimSpace(strings.Join(r, "")) == "" {
			continue
		}
		prod := cellVal(r, col, "production")
		if prod == "" {
			skipped++
			continue
		}
		qty, _ := parseFloat(cellVal(r, col, "quantity"))
		schedDate := parseDatePtr(cellVal(r, col, "schedule_date", "scheduledate"), date1904)
		result = append(result, RawAXRow{
			SourceRow:       i + 2,
			Production:      prod,
			ItemNumber:      cellVal(r, col, "item_number", "itemnumber"),
			Text:            cellVal(r, col, "text"),
			Quantity:        qty,
			Status:          cellVal(r, col, "status"),
			RemainStatus:    cellVal(r, col, "remain_status", "remainstatus"),
			Pool:            cellVal(r, col, "pool"),
			WorkCenter:      sourceCellVal(r, col, "work_center", "workcenter"),
			ProductionBatch: cellVal(r, col, "production_batch", "productionbatch"),
			ScheduleDate:    schedDate,
			ModuleID:        cellVal(r, col, "moduleid", "module_id"),
			ItemName:        sourceCellVal(r, col, "item_name", "itemname"),
		})
	}
	return result, skipped, nil
}

func parseEmployeesSheet(f *excelize.File, sheet string) ([]Employee, int, error) {
	rows, err := f.GetRows(sheet)
	if err != nil {
		return nil, 0, fmt.Errorf("read sheet %s: %w", sheet, err)
	}
	if len(rows) < 2 {
		return nil, 0, nil
	}
	col := headerMap(rows[0])
	var result []Employee
	skipped := 0
	for _, r := range rows[1:] {
		id := cellVal(r, col, "employee_id", "id")
		name := cellVal(r, col, "employee_name", "name")
		if id == "" || name == "" {
			skipped++
			continue
		}
		result = append(result, Employee{
			ID:       id,
			Name:     name,
			Position: cellVal(r, col, "position"),
			Status:   normalizeStatus(cellVal(r, col, "status")),
		})
	}
	return result, skipped, nil
}

func parseCycleTimeSheet(f *excelize.File, sheet string) ([]MasterCycleTime, int, error) {
	rows, err := f.GetRows(sheet)
	if err != nil {
		return nil, 0, fmt.Errorf("read sheet %s: %w", sheet, err)
	}
	if len(rows) < 2 {
		return nil, 0, nil
	}
	col := headerMap(rows[0])
	var result []MasterCycleTime
	skipped := 0
	for index, r := range rows[1:] {
		itemNo := NormalizeItemName(cellVal(r, col, "item_number", "itemnumber", "item_name", "itemname"))
		wc := cellVal(r, col, "work_center", "workcenter")
		ct, ctOk := parseFloat(cellVal(r, col, "cycletime_(s)", "cycle_time_(s)", "cycle_time", "cycletime", "cycle_time_sec", "ct"))
		mp, mpOk := parseFloat(cellVal(r, col, "mp", "man_power", "manpower"))
		berat, bOk := parseFloat(cellVal(r, col, "berat_per_kemasan_(kg)", "berat_per_kemasan", "weight_per_pack"))
		if itemNo == "" || !ctOk || ct <= 0 || !mpOk || mp <= 0 || !bOk || berat <= 0 {
			skipped++
			continue
		}
		result = append(result, MasterCycleTime{
			SourceRow:       index + 2,
			ItemNumber:      itemNo,
			WorkCenter:      wc,
			CycleTimeSec:    ct,
			MP:              mp,
			BeratPerKemasan: berat,
		})
	}
	return result, skipped, nil
}

func parseWorkCentersSheet(f *excelize.File, sheet string) ([]WorkCenter, int, error) {
	rows, err := f.GetRows(sheet)
	if err != nil {
		return nil, 0, fmt.Errorf("read sheet %s: %w", sheet, err)
	}
	if len(rows) < 2 {
		return nil, 0, nil
	}
	col := headerMap(rows[0])
	var result []WorkCenter
	skipped := 0
	for _, r := range rows[1:] {
		wc := cellVal(r, col, "work_center", "workcenter")
		mt := normalizeMachineType(cellVal(r, col, "machine_type", "machinetype"))
		if wc == "" || mt == "" {
			skipped++
			continue
		}
		result = append(result, WorkCenter{
			WorkCenter:        wc,
			MachineType:       mt,
			PairingWorkCenter: cellVal(r, col, "pairing_work_center", "pairingworkcenter"),
			Status:            normalizeStatus(cellVal(r, col, "status")),
		})
	}
	return result, skipped, nil
}

var itemCodeSpacePrefixRe = regexp.MustCompile(`^([A-Za-z]{1,4})\s+(\d+)`)

// NormalizeItemName normalizes ERP item names such as "HQ 203 A..." -> "HQ-203 A...".
func NormalizeItemName(s string) string {
	cleaned := strings.Join(strings.Fields(strings.TrimSpace(s)), " ")
	return itemCodeSpacePrefixRe.ReplaceAllString(cleaned, "$1-$2")
}

func normalizeKey(s string) string {
	s = strings.TrimSpace(strings.ToLower(s))
	s = strings.ReplaceAll(s, " ", "_")
	s = strings.ReplaceAll(s, "-", "_")
	return s
}

func headerMap(headers []string) map[string]int {
	m := make(map[string]int, len(headers))
	for i, h := range headers {
		key := normalizeKey(h)
		if key != "" {
			m[key] = i
		}
	}
	return m
}

func cellVal(row []string, col map[string]int, keys ...string) string {
	return strings.TrimSpace(sourceCellVal(row, col, keys...))
}

func sourceCellVal(row []string, col map[string]int, keys ...string) string {
	for _, k := range keys {
		if idx, ok := col[k]; ok && idx < len(row) {
			return row[idx]
		}
	}
	return ""
}

func parseFloat(s string) (float64, bool) {
	if s == "" {
		return 0, false
	}
	s = strings.ReplaceAll(s, ",", "")
	v, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0, false
	}
	return v, true
}

func parseDatePtr(s string, date1904 bool) *time.Time {
	if s == "" {
		return nil
	}
	for _, layout := range []string{"2006-01-02", "2006/01/02", "02/01/2006", "01/02/2006", time.RFC3339} {
		if t, err := time.Parse(layout, s); err == nil {
			return &t
		}
	}
	if serial, err := strconv.ParseFloat(s, 64); err == nil && serial > 20000 {
		if t, err := excelize.ExcelDateToTime(serial, date1904); err == nil {
			return &t
		}
	}
	return nil
}

func normalizeStatus(s string) string {
	v := strings.ToLower(strings.TrimSpace(s))
	if v == "non" || v == "inactive" || v == "non-active" || v == "non active" {
		return "non"
	}
	return "active"
}

func normalizeMachineType(s string) string {
	v := strings.ToLower(strings.TrimSpace(s))
	switch v {
	case "proses", "process":
		return "proses"
	case "packing", "repacking":
		return "packing"
	default:
		return ""
	}
}
