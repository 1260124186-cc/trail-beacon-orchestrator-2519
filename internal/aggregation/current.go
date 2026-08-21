package aggregation

import (
	"example.com/trailbeacon/internal/domain"
	"time"
)

// ApplyCurrentState derives the status and risk fields used by current beacon snapshots.
// Keeping this transition in one place makes signal ingestion and other state refreshers
// agree on the same stale-reading policy.
func ApplyCurrentState(beacon domain.Beacon, now time.Time) domain.Beacon {
	beacon.Status = beacon.EffectiveStatus(now, DefaultStaleAfter)
	beacon.Risk = beacon.EffectiveRisk(now, DefaultStaleAfter)
	return beacon
}
