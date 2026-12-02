package reports

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"strconv"
	"time"

	"github.com/xuri/excelize/v2"
	"kony-dashboard/apps/api/internal/imports"
	"kony-dashboard/apps/api/internal/production"
)

const DefaultMaxReportRows = 50000

var ErrRowLimitExceeded = errors.New("filtered report exceeds maximum exportable row limit")

type Service interface {
	BuildProductionWorkbook(ctx context.Context, filters production.ProductionFilters) (io.ReadCloser, string, error)
}

type service struct {
	repo    production.Repository
	maxRows int
}

func NewService(repo production.Repository, maxRows int) Service {
	if maxRows <= 0 {
		maxRows = DefaultMaxReportRows
	}
	return &service{repo: repo, maxRows: maxRows}
}

func (s *service) BuildProductionWorkbook(ctx context.Context, filters production.ProductionFilters) (io.ReadCloser, string, error) {
	f := excelize.NewFile()
	defer func() { _ = f.Close() }()

	// Stream Sheet1 matching the 12 exact source AX columns.
	sw, err := f.NewStreamWriter("Sheet1")
	if err != nil {
		return nil, "", fmt.Errorf("create xlsx stream writer: %w", err)
	}

	headerRow := make([]any, len(imports.RequiredHeaders))
	for i, h := range imports.RequiredHeaders {
		headerRow[i] = h
	}
	if err := sw.SetRow("A1", headerRow); err != nil {
		return nil, "", err
	}

	rowIndex := 2
	page := 1
	const batchSize = 100
	var exportedCount int64

	for {
		res, err := s.repo.ListProductionOrders(ctx, production.ListOrdersInput{
			Filters:       filters,
			Page:          page,
			PageSize:      batchSize,
			SortBy:        "scheduleDate",
			SortDirection: "DESC",
		})
		if err != nil {
			return nil, "", err
		}
		if page == 1 && res.Meta.Pagination.TotalItems > int64(s.maxRows) {
			return nil, "", fmt.Errorf("%w (%d > %d)", ErrRowLimitExceeded, res.Meta.Pagination.TotalItems, s.maxRows)
		}
		if len(res.Data) == 0 {
			break
		}

		for _, o := range res.Data {
			exportedCount++
			cell, _ := excelize.CoordinatesToCellName(1, rowIndex)
			qtyVal, parseErr := strconv.ParseFloat(o.Quantity, 64)
			var qtyCell any = o.Quantity
			if parseErr == nil {
				qtyCell = qtyVal
			}
			remainVal := ""
			if o.RemainStatus != nil {
				remainVal = *o.RemainStatus
			}
			moduleVal := ""
			if o.ModuleID != nil {
				moduleVal = *o.ModuleID
			}
			if err := sw.SetRow(cell, []any{
				sanitizeSpreadsheetCell(o.ProductionCode),
				sanitizeSpreadsheetCell(o.ItemNumber),
				sanitizeSpreadsheetCell(o.TextDescription),
				qtyCell,
				sanitizeSpreadsheetCell(o.Status),
				sanitizeSpreadsheetCell(remainVal),
				sanitizeSpreadsheetCell(o.Pool),
				sanitizeSpreadsheetCell(o.WorkCenterRaw),
				sanitizeSpreadsheetCell(o.ProductionBatch),
				o.ScheduleDate,
				sanitizeSpreadsheetCell(moduleVal),
				sanitizeSpreadsheetCell(o.ItemName),
			}); err != nil {
				return nil, "", err
			}
			rowIndex++
		}

		if page >= res.Meta.Pagination.TotalPages {
			break
		}
		page++
	}

	if err := sw.Flush(); err != nil {
		return nil, "", err
	}

	// Add Report Metadata worksheet with source disclaimer.
	metaSheet := "Report Metadata"
	_, _ = f.NewSheet(metaSheet)
	metaRows := [][]any{
		{"Exported At (UTC)", time.Now().UTC().Format(time.RFC3339)},
		{"Snapshot Scope", string(filters.SnapshotScope)},
		{"Exported Rows", exportedCount},
		{"Quantity Unit Notice", "Unit not supplied in AX source workbook; values are numeric without physical unit conversion."},
	}
	if filters.SnapshotID != nil {
		metaRows = append(metaRows, []any{"Snapshot Batch ID", filters.SnapshotID.String()})
	}
	if filters.From != nil {
		metaRows = append(metaRows, []any{"Schedule Date From", filters.From.Format("2006-01-02")})
	}
	if filters.To != nil {
		metaRows = append(metaRows, []any{"Schedule Date To", filters.To.Format("2006-01-02")})
	}
	for i, row := range metaRows {
		cell, _ := excelize.CoordinatesToCellName(1, i+1)
		_ = f.SetSheetRow(metaSheet, cell, &row)
	}

	var buf bytes.Buffer
	if err := f.Write(&buf); err != nil {
		return nil, "", err
	}

	filename := fmt.Sprintf("production-report-%s.xlsx", time.Now().UTC().Format("20060102-150405"))
	return io.NopCloser(bytes.NewReader(buf.Bytes())), filename, nil
}

func sanitizeSpreadsheetCell(val string) string {
	if val == "" {
		return val
	}
	switch val[0] {
	case '=', '+', '-', '@', '\t', '\r':
		return "'" + val
	default:
		return val
	}
}
