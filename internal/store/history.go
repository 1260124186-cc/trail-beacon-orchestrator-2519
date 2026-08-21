package store

import (
	"example.com/trailbeacon/internal/domain"
	"sort"
	"sync"
	"time"
)

type History struct {
	mu      sync.RWMutex
	entries map[string][]domain.Signal
}

func NewHistory() *History { return &History{entries: make(map[string][]domain.Signal)} }
func (h *History) Append(signal domain.Signal) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.entries[signal.BeaconID] = append(h.entries[signal.BeaconID], signal)
}
func (h *History) ForBeacon(id string) []domain.Signal {
	h.mu.RLock()
	defer h.mu.RUnlock()
	result := domain.CloneSignals(h.entries[id])
	sort.SliceStable(result, func(i, j int) bool { return result[i].RecordedAt.Before(result[j].RecordedAt) })
	return result
}
func (h *History) Between(id string, from, to time.Time) []domain.Signal {
	return domain.SignalWindow(h.ForBeacon(id), from, to)
}
func (h *History) Last(id string) (domain.Signal, bool) {
	items := h.ForBeacon(id)
	if len(items) == 0 {
		return domain.Signal{}, false
	}
	return items[len(items)-1], true
}
func (h *History) Count(id string) int { h.mu.RLock(); defer h.mu.RUnlock(); return len(h.entries[id]) }
func (h *History) CountAll() int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	total := 0
	for _, items := range h.entries {
		total += len(items)
	}
	return total
}
func (h *History) RemoveBefore(cutoff time.Time) int {
	h.mu.Lock()
	defer h.mu.Unlock()
	removed := 0
	for id, items := range h.entries {
		kept := items[:0]
		for _, item := range items {
			if !item.RecordedAt.Before(cutoff) {
				kept = append(kept, item)
			} else {
				removed++
			}
		}
		h.entries[id] = kept
	}
	return removed
}
func (h *History) IDs() []string {
	h.mu.RLock()
	defer h.mu.RUnlock()
	ids := make([]string, 0, len(h.entries))
	for id := range h.entries {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return ids
}
