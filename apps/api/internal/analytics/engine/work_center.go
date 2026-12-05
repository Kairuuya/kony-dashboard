package engine

import (
	"strings"

	"kony-dashboard/apps/api/internal/imports"
)

type WorkCenterInfo struct {
	MachineType       string
	PairingWorkCenter string
}

// BuildWorkCenterMap indexes master_work_center by normalized uppercase WorkCenter.
func BuildWorkCenterMap(rows []imports.MasterWorkCenterRow) map[string]WorkCenterInfo {
	m := make(map[string]WorkCenterInfo, len(rows))
	for _, r := range rows {
		if !strings.EqualFold(strings.TrimSpace(r.Status), "Active") {
			continue
		}
		key := strings.ToUpper(strings.TrimSpace(r.WorkCenter))
		if key == "" {
			continue
		}
		m[key] = WorkCenterInfo{
			MachineType:       strings.ToUpper(strings.TrimSpace(r.MachineType)),
			PairingWorkCenter: strings.TrimSpace(r.PairingWorkCenter),
		}
	}
	return m
}

// ResolveWorkCenter looks up MachineType and PairingWorkCenter for a raw WorkCenter string.
func ResolveWorkCenter(wc string, wcMap map[string]WorkCenterInfo) (WorkCenterInfo, bool) {
	key := strings.ToUpper(strings.TrimSpace(wc))
	info, ok := wcMap[key]
	return info, ok
}
