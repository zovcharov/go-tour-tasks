package task2

import "io"

// StringReader — reader поверх строки.
type StringReader struct {
	data string
	pos  int
}

// NewStringReader создаёт reader для строки.
func NewStringReader(s string) *StringReader {
	return &StringReader{data: s}
}

// Read читает очередную порцию данных.
func (r *StringReader) Read(b []byte) (int, error) {
	// TODO
	return 0, io.EOF
}
