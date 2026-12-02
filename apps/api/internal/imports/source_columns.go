package imports

import "strings"

// RequiredHeaders defines the 12 exact source column headers from Data Ax Sistem.xlsx.
var RequiredHeaders = []string{
	"Production",
	"Item number",
	"Text",
	"Quantity",
	"Status",
	"Remain status",
	"Pool",
	"Work center",
	"Production Batch",
	"Schedule date",
	"ModuleID",
	"Item name",
}

type HeaderIndex map[string]int

// MapHeaders builds a column-index map by exact header name after trimming outer whitespace.
// Column order may vary. Missing required headers and unknown extra headers are returned separately.
func MapHeaders(rawHeaders []string) (idx HeaderIndex, missing []string, extra []string) {
	idx = make(HeaderIndex, len(rawHeaders))
	requiredSet := make(map[string]struct{}, len(RequiredHeaders))
	for _, h := range RequiredHeaders {
		requiredSet[h] = struct{}{}
	}

	for colIdx, raw := range rawHeaders {
		trimmed := strings.TrimSpace(raw)
		if trimmed == "" {
			continue
		}
		if _, exists := idx[trimmed]; !exists {
			idx[trimmed] = colIdx
		}
		if _, isRequired := requiredSet[trimmed]; !isRequired {
			extra = append(extra, trimmed)
		}
	}

	for _, req := range RequiredHeaders {
		if _, ok := idx[req]; !ok {
			missing = append(missing, req)
		}
	}

	return idx, missing, extra
}
