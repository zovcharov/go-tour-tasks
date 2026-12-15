package task4

import (
	"io"
)

// WriteString записывает строку.
func WriteString(w io.Writer, s string) error {
	// TODO
	return nil
}

// WriteLines записывает строки, каждую с "\n".
func WriteLines(w io.Writer, lines []string) error {
	// TODO
	return nil
}

// CopyUpper копирует src в dst в верхнем регистре.
func CopyUpper(dst io.Writer, src io.Reader) error {
	// TODO
	return nil
}

// Repeat записывает s ровно n раз.
func Repeat(w io.Writer, s string, n int) error {
	// TODO
	return nil
}
