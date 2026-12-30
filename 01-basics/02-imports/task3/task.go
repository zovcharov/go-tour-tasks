package task3

import (
	"strings"
)

// Normalize обрезает пробелы по краям и переводит строку в нижний регистр.
func Normalize(s string) string {
	return strings.TrimSpace(strings.ToLower(s))
}
