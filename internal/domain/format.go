package domain

import (
	"encoding/json"
	"fmt"
	"time"
)

func (b Beacon) Summary() string {
	return fmt.Sprintf("%s@%s status=%s risk=%s", b.ID, b.Route, b.Status, b.Risk)
}
func (b Beacon) JSON() ([]byte, error)          { return json.Marshal(b) }
func (s Signal) JSON() ([]byte, error)          { return json.Marshal(s) }
func (n MaintenanceNote) JSON() ([]byte, error) { return json.Marshal(n) }
func (r RouteSnapshot) JSON() ([]byte, error)   { return json.Marshal(r) }
func ParseTime(value string) (time.Time, error) { return time.Parse(time.RFC3339, value) }
func FormatTime(value time.Time) string         { return value.UTC().Format(time.RFC3339) }
func IsZeroTime(value time.Time) bool           { return value.IsZero() }
func MaxTime(left, right time.Time) time.Time {
	if left.After(right) {
		return left
	}
	return right
}
func MinTime(left, right time.Time) time.Time {
	if left.Before(right) {
		return left
	}
	return right
}
func TimeRange(from, to time.Time) time.Duration { return to.Sub(from) }
func ClampDuration(value, min, max time.Duration) time.Duration {
	if value < min {
		return min
	}
	if value > max {
		return max
	}
	return value
}
func NonEmpty(value string) bool                 { return value != "" }
func (s Signal) Age(now time.Time) time.Duration { return now.Sub(s.RecordedAt) }
func (n MaintenanceNote) IsRecent(now time.Time, window time.Duration) bool {
	return now.Sub(n.RecordedAt) <= window
}
func IsSameBeacon(left, right Beacon) bool { return left.ID == right.ID && left.Route == right.Route }
func (b Beacon) RouteKey() string          { return b.Route }
func IsKnownStatus(status BeaconStatus) bool {
	return status == StatusActive || status == StatusStale || status == StatusSilenced || status == StatusMaintenance
}

func (s Signal) HasIdentity() bool { return s.BeaconID != "" && !s.RecordedAt.IsZero() }
