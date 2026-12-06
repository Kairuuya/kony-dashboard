package repacking

import (
	"math"
	"regexp"
	"slices"
	"sort"
	"strings"
	"unicode"

	"kony-dashboard/apps/api/internal/similartext"
)

type ImportPreview struct {
	ActiveWorkCenters  []string            `json:"activeWorkCenters"`
	SourceRows         int                 `json:"sourceRows"`
	CandidateRows      int                 `json:"candidateRows"`
	OutsideScopeRows   int                 `json:"outsideScopeRows"`
	InvalidRows        int                 `json:"invalidRows"`
	ReadyRows          int                 `json:"readyRows"`
	OptionalRows       int                 `json:"optionalRows"`
	Employees          int                 `json:"employees"`
	RejectedCycleTimes []RejectedCycleTime `json:"rejectedCycleTimes"`
	CycleTimes         int                 `json:"cycleTimes"`
	PackingCenters     int                 `json:"packingCenters"`
	IgnoredCenters     int                 `json:"ignoredCenters"`
	SkippedRows        int                 `json:"skippedRows"`
	Issues             []PreviewIssue      `json:"issues"`
}

type PreviewIssue struct {
	Code                 string            `json:"code"`
	WorkCenter           string            `json:"workCenter"`
	ItemNumber           string            `json:"itemNumber,omitempty"`
	ItemName             string            `json:"itemName,omitempty"`
	Count                int               `json:"count"`
	Examples             []ImportExample   `json:"examples"`
	Suggestions          []CycleSuggestion `json:"suggestions,omitempty"`
	OtherWorkCenters     []string          `json:"otherWorkCenters,omitempty"`
	OtherCenterStandards []CycleReference  `json:"otherCenterStandards,omitempty"`
}

type CycleReference struct {
	WorkCenter string `json:"workCenter"`
	CycleSuggestion
}

type CycleSuggestion struct {
	LegacyName string  `json:"legacyName"`
	Score      int     `json:"score"`
	CycleTime  float64 `json:"cycleTimeSec"`
	MP         float64 `json:"mp"`
	Weight     float64 `json:"beratPerKemasan"`
}

type ImportExample struct {
	Production string `json:"production"`
	Row        int    `json:"row"`
}

func BuildImportPreview(parsed *ParsedWorkbook, savedCenters []WorkCenter, savedCycles []MasterCycleTime, aliases []CycleNameAlias) ImportPreview {
	result := ImportPreview{
		SourceRows: len(parsed.RawAX) + parsed.RawAXSkipped, InvalidRows: parsed.RawAXSkipped,
		Employees: len(parsed.Employees), CycleTimes: len(parsed.CycleTimes),
		SkippedRows: parsed.SkippedCount, Issues: []PreviewIssue{},
	}
	centers := indexWorkCenters(savedCenters)
	for key, center := range centers {
		if center.MachineType == "packing" && center.Status == "active" && isRepackingCenter(center.WorkCenter, true) {
			result.ActiveWorkCenters = append(result.ActiveWorkCenters, workCenterLabel(key))
		}
	}
	sort.Strings(result.ActiveWorkCenters)
	declaredProcess := make(map[string]bool)
	for _, center := range parsed.WorkCenters {
		if center.MachineType != "packing" {
			declaredProcess[lookupWorkCenterKey(center.WorkCenter)] = true
			result.IgnoredCenters++
			continue
		}
		result.PackingCenters++
	}
	validCycles, rejected := validateWorkbookCycles(parsed.CycleTimes, centers)
	result.CycleTimes = len(validCycles)
	result.RejectedCycleTimes = rejected

	type cycleKey struct{ center, item string }
	type standard struct{ seconds, mp, weight float64 }
	standards := make(map[cycleKey][]standard)
	standardValue := func(cycle MasterCycleTime) standard {
		return standard{cycle.CycleTimeSec, cycle.MP, cycle.BeratPerKemasan}
	}
	for _, cycle := range savedCycles {
		key := cycleKey{cycle.WorkCenter, cycle.ItemNumber}
		standards[key] = append(standards[key], standardValue(cycle))
	}
	fromFile := make(map[cycleKey]bool)
	for _, cycle := range validCycles {
		key := cycleKey{cycle.WorkCenter, cycle.ItemNumber}
		if !fromFile[key] {
			standards[key] = nil
			fromFile[key] = true
		}
		standards[key] = append(standards[key], standardValue(cycle))
	}
	type variants map[standard]struct{}
	byCode := make(map[cycleKey]variants)
	byName := make(map[cycleKey]variants)
	add := func(index map[cycleKey]variants, key cycleKey, values []standard) {
		if index[key] == nil {
			index[key] = make(variants)
		}
		for _, value := range values {
			index[key][value] = struct{}{}
		}
	}
	for key, values := range standards {
		center := lookupWorkCenterKey(key.center)
		canonical := workCenterLabel(center)
		if key.center != canonical && len(standards[cycleKey{canonical, key.item}]) > 0 {
			continue
		}
		add(byCode, cycleKey{center, key.item}, values)
		add(byName, cycleKey{center, itemNameKey(key.item)}, values)
	}
	suggestable := make(map[string][]CycleSuggestion)
	namesByCenter := make(map[cycleKey]string)
	for key := range standards {
		normalized := cycleKey{lookupWorkCenterKey(key.center), itemNameKey(key.item)}
		if prior := namesByCenter[normalized]; prior == "" || key.item < prior {
			namesByCenter[normalized] = key.item
		}
	}
	for key, name := range namesByCenter {
		if len(byName[key]) != 1 {
			continue
		}
		for value := range byName[key] {
			suggestable[key.center] = append(suggestable[key.center], CycleSuggestion{
				LegacyName: name, CycleTime: value.seconds, MP: value.mp, Weight: value.weight,
			})
		}
	}
	byAlias := make(map[cycleKey]variants)
	for _, alias := range aliases {
		center := lookupWorkCenterKey(alias.WorkCenter)
		key := cycleKey{center, alias.ItemNumber}
		if byAlias[key] == nil {
			byAlias[key] = make(variants)
		}
		for value := range byName[cycleKey{center, itemNameKey(alias.LegacyName)}] {
			byAlias[key][value] = struct{}{}
		}
	}

	type issueKey struct{ code, center, item string }
	groups := make(map[issueKey]*PreviewIssue)
	for _, row := range parsed.RawAX {
		key := lookupWorkCenterKey(row.WorkCenter)
		center, found := centers[key]
		if !isRepackingCenter(row.WorkCenter, true) || center.MachineType == "proses" || !found && declaredProcess[key] {
			result.OutsideScopeRows++
			continue
		}
		result.CandidateRows++
		if !isRepackingCenter(row.WorkCenter, false) {
			result.OptionalRows++
		}
		issue := func(code string, byItem bool) {
			groupKey := issueKey{code: code, center: key}
			if byItem {
				groupKey.item = row.ItemNumber
				if groupKey.item == "" {
					groupKey.item = strings.ToLower(NormalizeItemName(row.ItemName))
				}
			}
			group := groups[groupKey]
			if group == nil {
				group = &PreviewIssue{Code: code, WorkCenter: workCenterLabel(key)}
				if byItem {
					group.ItemNumber, group.ItemName = row.ItemNumber, row.ItemName
				}
				if code == "MISSING_MASTER_CYCLETIME" && row.ItemNumber != "" {
					group.Suggestions = suggestCycleNames(row.ItemName, suggestable[key])
					other := make(map[string]bool)
					for candidate := range byCode {
						if candidate.center != key && candidate.item == row.ItemNumber {
							other[candidate.center] = true
						}
					}
					name := itemNameKey(row.ItemName)
					for candidate := range byName {
						if name != "" && candidate.center != key && candidate.item == name {
							other[candidate.center] = true
						}
					}
					for center := range other {
						group.OtherWorkCenters = append(group.OtherWorkCenters, workCenterLabel(center))
					}
					sort.Strings(group.OtherWorkCenters)
					var references []CycleReference
					for center, choices := range suggestable {
						if center == key {
							continue
						}
						exact := byCode[cycleKey{center, row.ItemNumber}]
						label := row.ItemName
						if len(exact) == 0 && name != "" {
							nameKey := cycleKey{center, name}
							exact = byName[nameKey]
							label = namesByCenter[nameKey]
						}
						if len(exact) > 0 {
							if len(exact) == 1 {
								for value := range exact {
									references = append(references, CycleReference{
										WorkCenter: workCenterLabel(center),
										CycleSuggestion: CycleSuggestion{
											LegacyName: label, Score: 100, CycleTime: value.seconds, MP: value.mp, Weight: value.weight,
										},
									})
								}
							}
							continue
						}
						for _, choice := range suggestCycleNames(row.ItemName, choices) {
							references = append(references, CycleReference{WorkCenter: workCenterLabel(center), CycleSuggestion: choice})
						}
					}
					sort.Slice(references, func(i, j int) bool {
						a, b := references[i], references[j]
						if a.Score != b.Score {
							return a.Score > b.Score
						}
						if a.WorkCenter != b.WorkCenter {
							return a.WorkCenter < b.WorkCenter
						}
						return a.LegacyName < b.LegacyName
					})
					group.OtherCenterStandards = references[:min(len(references), 3)]
				}
				groups[groupKey] = group
			}
			group.Count++
			if len(group.Examples) < 5 {
				group.Examples = append(group.Examples, ImportExample{Production: row.Production, Row: row.SourceRow})
			}
		}
		ready := true
		if !found || center.Status != "active" {
			issue("MISSING_WORK_CENTER", false)
			ready = false
		}
		code := cycleKey{key, row.ItemNumber}
		matched := byCode[code]
		if len(matched) == 0 {
			matched = byName[cycleKey{key, itemNameKey(row.ItemName)}]
		}
		if len(matched) == 0 {
			matched = byAlias[code]
		}
		if len(matched) == 0 {
			issue("MISSING_MASTER_CYCLETIME", true)
			ready = false
		} else if len(matched) > 1 {
			issue("CONFLICTING_CYCLETIME", true)
			ready = false
		}
		if row.ScheduleDate == nil {
			issue("MISSING_SCHEDULE_DATE", false)
			ready = false
		}
		if ready {
			result.ReadyRows++
		}
	}
	for _, group := range groups {
		result.Issues = append(result.Issues, *group)
	}
	sort.Slice(result.Issues, func(i, j int) bool {
		a, b := result.Issues[i], result.Issues[j]
		if a.Count != b.Count {
			return a.Count > b.Count
		}
		if a.WorkCenter != b.WorkCenter {
			return a.WorkCenter < b.WorkCenter
		}
		if a.Code != b.Code {
			return a.Code < b.Code
		}
		if a.ItemNumber != b.ItemNumber {
			return a.ItemNumber < b.ItemNumber
		}
		return a.ItemName < b.ItemName
	})
	return result
}

func workCenterLabel(center string) string {
	prefix := strings.TrimRight(center, "0123456789")
	if prefix != "" && len(prefix) < len(center) {
		return prefix + "-" + center[len(prefix):]
	}
	return center
}

func itemNameKey(value string) string {
	value = gramUnit.ReplaceAllString(strings.ToLower(value), "${1}gr")
	return strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) || strings.ContainsRune("-‐‑–—", r) {
			return -1
		}
		return r
	}, value)
}

var gramUnit = regexp.MustCompile(`([0-9])[\t\n\r ]*grams?\b`)
var packageMeasures = regexp.MustCompile(`[0-9]+(?:[.,][0-9]+)?(?:kg|gr|ml|liter|lb|ton)?`)
var packageTypes = regexp.MustCompile(`(?i)\b(?:dus|pail|drum|blek|tangki|galon|botol|sachet)\b`)

func suggestCycleNames(name string, choices []CycleSuggestion) []CycleSuggestion {
	key := itemNameKey(name)
	if len(key) < 8 || len(key) > 256 {
		return nil
	}
	measures := packageMeasures.FindAllString(key, -1)
	if len(measures) == 0 {
		return nil
	}
	packaging := packageTypes.FindAllString(strings.ToLower(name), -1)
	var suggestions []CycleSuggestion
	for _, candidate := range choices {
		other := itemNameKey(candidate.LegacyName)
		if len(other) > 256 || !slices.Equal(measures, packageMeasures.FindAllString(other, -1)) ||
			!slices.Equal(packaging, packageTypes.FindAllString(strings.ToLower(candidate.LegacyName), -1)) {
			continue
		}
		score := similartext.Similarity(key, other)
		if score >= 0.85 {
			candidate.Score = int(math.Round(score * 100))
			suggestions = append(suggestions, candidate)
		}
	}
	sort.Slice(suggestions, func(i, j int) bool {
		if suggestions[i].Score != suggestions[j].Score {
			return suggestions[i].Score > suggestions[j].Score
		}
		return suggestions[i].LegacyName < suggestions[j].LegacyName
	})
	return suggestions[:min(len(suggestions), 3)]
}

// Keep the legacy numeric aliases aligned with repacking_work_center_key in PostgreSQL.
func lookupWorkCenterKey(value string) string {
	key := workCenterKey(value)
	switch key {
	case "29", "73", "79", "80":
		return "SBA" + key
	case "81", "82", "92", "98":
		return "KONY" + key
	default:
		return key
	}
}
