package normalize

import "strings"

func Identifier(value string) string { return strings.ToLower(strings.TrimSpace(value)) }
func Route(value string) string {
	value = Identifier(value)
	value = strings.Trim(value, "/")
	return strings.Join(strings.Fields(value), "-")
}
func Operator(value string) string { return strings.TrimSpace(value) }
func Note(value string) string     { return strings.TrimSpace(strings.Join(strings.Fields(value), " ")) }
func IsBlank(value string) bool    { return strings.TrimSpace(value) == "" }
