package domain

import "time"

type BeaconStatus string

const (
	StatusActive      BeaconStatus = "active"
	StatusStale       BeaconStatus = "stale"
	StatusSilenced    BeaconStatus = "silenced"
	StatusMaintenance BeaconStatus = "maintenance"
)

type RiskLevel string

const (
	RiskNormal    RiskLevel = "normal"
	RiskAttention RiskLevel = "attention"
	RiskCritical  RiskLevel = "critical"
)

type Beacon struct {
	ID              string           `json:"id"`
	Route           string           `json:"route"`
	Latitude        float64          `json:"latitude"`
	Longitude       float64          `json:"longitude"`
	Status          BeaconStatus     `json:"status"`
	Risk            RiskLevel        `json:"risk"`
	LastSignalAt    *time.Time       `json:"last_signal_at,omitempty"`
	LastBattery     int              `json:"last_battery"`
	LastTemperature float64          `json:"last_temperature"`
	SilenceUntil    *time.Time       `json:"silence_until,omitempty"`
	MaintenanceNote *MaintenanceNote `json:"maintenance_note,omitempty"`
	CreatedAt       time.Time        `json:"created_at"`
	Version         uint64           `json:"version"`
}

type Signal struct {
	BeaconID    string    `json:"beacon_id"`
	RecordedAt  time.Time `json:"recorded_at"`
	Battery     int       `json:"battery"`
	Temperature float64   `json:"temperature"`
	ReceivedAt  time.Time `json:"received_at"`
}

type MaintenanceNote struct {
	Note       string    `json:"note"`
	Operator   string    `json:"operator"`
	RecordedAt time.Time `json:"recorded_at"`
}

type RouteSnapshot struct {
	Route          string    `json:"route"`
	GeneratedAt    time.Time `json:"generated_at"`
	Nodes          []Beacon  `json:"nodes"`
	NormalCount    int       `json:"normal_count"`
	AttentionCount int       `json:"attention_count"`
	CriticalCount  int       `json:"critical_count"`
	StaleCount     int       `json:"stale_count"`
}
