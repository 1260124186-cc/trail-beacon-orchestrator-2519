package validation

import (
	"example.com/trailbeacon/internal/domain"
	"fmt"
	"strings"
)

type MaintenanceValidator struct {
	MaxNote     int
	MaxOperator int
}

func DefaultMaintenanceValidator() MaintenanceValidator {
	return MaintenanceValidator{MaxNote: 500, MaxOperator: 80}
}
func (v MaintenanceValidator) Validate(note, operator string) error {
	if strings.TrimSpace(note) == "" {
		return domain.ErrInvalidMaintenance
	}
	if strings.TrimSpace(operator) == "" {
		return domain.ErrInvalidMaintenance
	}
	if len([]rune(note)) > v.MaxNote {
		return fmt.Errorf("%w: note length", domain.ErrInvalidMaintenance)
	}
	if len([]rune(operator)) > v.MaxOperator {
		return fmt.Errorf("%w: operator length", domain.ErrInvalidMaintenance)
	}
	return nil
}
func (v MaintenanceValidator) Normalize(note, operator string) (string, string) {
	return strings.TrimSpace(strings.Join(strings.Fields(note), " ")), strings.TrimSpace(operator)
}
func (v MaintenanceValidator) Accepts(note, operator string) bool {
	return v.Validate(note, operator) == nil
}
func (v MaintenanceValidator) Limits() (int, int) { return v.MaxNote, v.MaxOperator }
