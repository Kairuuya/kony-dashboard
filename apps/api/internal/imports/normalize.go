package imports

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"math"
	"math/big"
	"strings"
	"time"
)

type RawSourceRow struct {
	RowNumber       int
	Production      string
	ItemNumber      string
	Text            string
	Quantity        string
	Status          string
	RemainStatus    string
	Pool            string
	WorkCenter      string
	ProductionBatch string
	ScheduleDate    string
	ModuleID        string
	ItemName        string
}

type NormalizedRow struct {
	RowNumber              int
	ProductionCode         string
	ItemNumber             string
	TextDescription        string
	QuantityCanonical      string
	Status                 string
	RemainStatus           *string
	Pool                   string
	WorkCenterRaw          string
	WorkCenterKey          string
	WorkCenterCasefoldKey  string
	ProductionBatch        string
	ScheduleDate           time.Time
	ModuleID               *string
	ItemName               string
	RowHash                string
}

var KnownStatuses = map[string]struct{}{
	"Ended":                {},
	"Estimated":            {},
	"Created":              {},
	"Reported as finished": {},
}

// CleanText trims leading/trailing whitespace and collapses internal runs of whitespace into single spaces.
func CleanText(raw string) string {
	return strings.Join(strings.Fields(raw), " ")
}

func NormalizeNullableText(raw string) *string {
	cleaned := CleanText(raw)
	if cleaned == "" {
		return nil
	}
	return &cleaned
}

// NormalizeQuantity parses a numeric quantity and formats it canonically with 3 decimal places
// matching PostgreSQL NUMERIC(18,3), without floating-point rounding drift.
func NormalizeQuantity(raw string) (string, error) {
	cleaned := strings.TrimSpace(raw)
	cleaned = strings.ReplaceAll(cleaned, ",", "")
	if cleaned == "" {
		return "", errors.New("quantity is empty")
	}

	rat, ok := new(big.Rat).SetString(cleaned)
	if !ok {
		return "", fmt.Errorf("invalid numeric quantity %q", raw)
	}
	if rat.Sign() < 0 {
		return "", fmt.Errorf("quantity must be non-negative: %q", raw)
	}
	return rat.FloatString(3), nil
}

// ParseScheduleDate parses either an Excel serial number (1900 date system) or common ISO/calendar date strings.
func ParseScheduleDate(raw string) (time.Time, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return time.Time{}, errors.New("schedule date is empty")
	}

	// Check Excel numeric serial date first (e.g., "45990" or "45990.0").
	if serial, ok := parsePositiveSerial(trimmed); ok {
		// Excel 1900 epoch with 1900 leap-year bug adjustment: serial 1 = 1900-01-01, serial 25569 = 1970-01-01.
		days := int(math.Floor(serial))
		if days >= 1 && days <= 2958465 {
			base := time.Date(1899, 12, 30, 0, 0, 0, 0, time.UTC)
			return base.AddDate(0, 0, days), nil
		}
	}

	layouts := []string{
		"2006-01-02",
		"2006/01/02",
		"02/01/2006",
		"01/02/2006",
		"02-01-2006",
		"1/2/2006",
		"2006-01-02 15:04:05",
		"01-02-06",
		"1-2-06",
		time.RFC3339,
	}
	for _, layout := range layouts {
		if parsed, err := time.Parse(layout, trimmed); err == nil {
			return time.Date(parsed.Year(), parsed.Month(), parsed.Day(), 0, 0, 0, 0, time.UTC), nil
		}
	}

	return time.Time{}, fmt.Errorf("unrecognized schedule date %q", raw)
}

func parsePositiveSerial(s string) (float64, bool) {
	if strings.ContainsAny(s, "-/:T") {
		return 0, false
	}
	rat, ok := new(big.Rat).SetString(s)
	if !ok || rat.Sign() <= 0 {
		return 0, false
	}
	f, _ := rat.Float64()
	return f, true
}

func ComputeRowHash(r NormalizedRow) string {
	remainVal := ""
	if r.RemainStatus != nil {
		remainVal = *r.RemainStatus
	}
	moduleVal := ""
	if r.ModuleID != nil {
		moduleVal = *r.ModuleID
	}

	parts := []string{
		r.ProductionCode,
		r.ItemNumber,
		r.TextDescription,
		r.QuantityCanonical,
		r.Status,
		remainVal,
		r.Pool,
		r.WorkCenterRaw,
		r.ProductionBatch,
		r.ScheduleDate.Format("2006-01-02"),
		moduleVal,
		r.ItemName,
	}
	joined := strings.Join(parts, "\x1f")
	sum := sha256.Sum256([]byte(joined))
	return hex.EncodeToString(sum[:])
}
