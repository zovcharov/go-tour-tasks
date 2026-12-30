package task4

import (
	"fmt"
)

// FormatUser возвращает строку вида "Alice (30)".
func FormatUser(name string, age int) string {
	return fmt.Sprintf("%s (%d)", name, age)
}
