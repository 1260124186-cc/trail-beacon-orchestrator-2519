package domain

import (
	"fmt"
	"sort"
	"strings"
	"time"
)

type BeaconMetadata struct {
	Labels    map[string]string `json:"labels"`
	Tags      []string          `json:"tags"`
	Source    string            `json:"source"`
	UpdatedAt time.Time         `json:"updated_at"`
}

func (b Beacon) CoordinateString() string {
	return fmt.Sprintf("%.6f,%.6f", b.Latitude, b.Longitude)
}

func (b Beacon) Identity() string {
	return strings.Join([]string{b.Route, b.ID}, "/")
}

func (b Beacon) HasSignal() bool             { return b.LastSignalAt != nil }
func (b Beacon) BatteryPercent() int         { return b.LastBattery }
func (b Beacon) TemperatureCelsius() float64 { return b.LastTemperature }

func (b Beacon) Age(now time.Time) time.Duration {
	if b.LastSignalAt == nil {
		return 0
	}
	age := now.Sub(*b.LastSignalAt)
	if age < 0 {
		return 0
	}
	return age
}

func SortBeaconsByRoute(items []Beacon) []Beacon {
	result := append([]Beacon(nil), items...)
	sort.SliceStable(result, func(i, j int) bool {
		if result[i].Route == result[j].Route {
			return result[i].ID < result[j].ID
		}
		return result[i].Route < result[j].Route
	})
	return result
}

func CloneBeacon(input Beacon) Beacon {
	output := input
	if input.LastSignalAt != nil {
		value := *input.LastSignalAt
		output.LastSignalAt = &value
	}
	if input.SilenceUntil != nil {
		value := *input.SilenceUntil
		output.SilenceUntil = &value
	}
	if input.MaintenanceNote != nil {
		value := *input.MaintenanceNote
		output.MaintenanceNote = &value
	}
	return output
}

func CloneSignals(items []Signal) []Signal {
	result := make([]Signal, len(items))
	copy(result, items)
	return result
}

func SignalWindow(items []Signal, from, to time.Time) []Signal {
	result := make([]Signal, 0, len(items))
	for _, item := range items {
		if !item.RecordedAt.Before(from) && item.RecordedAt.Before(to) {
			result = append(result, item)
		}
	}
	return result
}

// AcceptsSignal reports whether a signal can update the beacon's current reading.
func (b Beacon) AcceptsSignal(signal Signal) bool {
	if b.LastSignalAt == nil {
		return true
	}
	return !signal.RecordedAt.Before(*b.LastSignalAt)
}
