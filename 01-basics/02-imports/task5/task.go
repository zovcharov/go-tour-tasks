package task5

import (
	"strings"
)

// Initials возвращает инициалы: "ivan petrov" -> "I.P.".
func Initials(fullName string) string {
	// TODO: используйте strings.Fields, strings.ToUpper и strings.Builder
	var res strings.Builder

	for _, word := range strings.Fields(fullName) {
		res.WriteString(strings.ToUpper(string([]rune(word)[0])))
		res.WriteString(".")
	}

	return res.String()
}
