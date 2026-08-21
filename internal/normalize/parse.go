package normalize

import (
	"strconv"
	"strings"
	"time"
)

func ParseBattery(value string) (int, error) { return strconv.Atoi(strings.TrimSpace(value)) }
func ParseCoordinate(value string) (float64, error) {
	return strconv.ParseFloat(strings.TrimSpace(value), 64)
}
func ParseTimestamp(value string) (time.Time, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return time.Time{}, nil
	}
	return time.Parse(time.RFC3339, value)
}
func FormatTimestamp(value time.Time) string { return value.UTC().Format(time.RFC3339) }
func SplitRoute(value string) []string {
	raw := strings.FieldsFunc(value, func(r rune) bool { return r == '/' || r == ',' || r == ';' })
	result := make([]string, 0, len(raw))
	for _, item := range raw {
		item = Route(item)
		if item != "" {
			result = append(result, item)
		}
	}
	return result
}
func JoinTags(values []string) string {
	result := make([]string, 0, len(values))
	for _, value := range values {
		value = Identifier(value)
		if value != "" {
			result = append(result, value)
		}
	}
	return strings.Join(result, ",")
}
func Unique(values []string) []string {
	seen := make(map[string]struct{})
	result := make([]string, 0, len(values))
	for _, value := range values {
		if _, ok := seen[value]; ok {
			continue
		}
		seen[value] = struct{}{}
		result = append(result, value)
	}
	return result
}
