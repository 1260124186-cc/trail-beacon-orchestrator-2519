package domain

import "strings"

type RuleSet struct {
	RequireRoute     bool
	RequireSignal    bool
	AllowMaintenance bool
}

func DefaultRuleSet() RuleSet {
	return RuleSet{RequireRoute: true, RequireSignal: true, AllowMaintenance: true}
}
func (r RuleSet) AcceptsBeacon(beacon Beacon) bool {
	if r.RequireRoute && strings.TrimSpace(beacon.Route) == "" {
		return false
	}
	return strings.TrimSpace(beacon.ID) != ""
}
func (r RuleSet) AcceptsSignal(signal Signal) bool {
	if !r.RequireSignal {
		return true
	}
	return strings.TrimSpace(signal.BeaconID) != "" && !signal.RecordedAt.IsZero()
}
func (r RuleSet) AcceptsMaintenance(note MaintenanceNote) bool {
	if !r.AllowMaintenance {
		return false
	}
	return strings.TrimSpace(note.Note) != "" && strings.TrimSpace(note.Operator) != ""
}
func (r RuleSet) WithRoute(required bool) RuleSet      { r.RequireRoute = required; return r }
func (r RuleSet) WithSignal(required bool) RuleSet     { r.RequireSignal = required; return r }
func (r RuleSet) WithMaintenance(allowed bool) RuleSet { r.AllowMaintenance = allowed; return r }
func (r RuleSet) Name() string                         { return "trail-beacon-default-rules" }
func (r RuleSet) Description() string                  { return "routes, signals, and maintenance" }
func (r RuleSet) CountEnabled() int {
	count := 0
	if r.RequireRoute {
		count++
	}
	if r.RequireSignal {
		count++
	}
	if r.AllowMaintenance {
		count++
	}
	return count
}
func (r RuleSet) IsStrict() bool { return r.RequireRoute && r.RequireSignal && r.AllowMaintenance }
func (r RuleSet) Toggle() RuleSet {
	return RuleSet{RequireRoute: !r.RequireRoute, RequireSignal: !r.RequireSignal, AllowMaintenance: !r.AllowMaintenance}
}
func (r RuleSet) Same(other RuleSet) bool { return r == other }
