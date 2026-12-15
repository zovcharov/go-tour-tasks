package task4

import "io"

// RepeatReader выдаёт один байт N раз.
type RepeatReader struct {
	B byte
	N int
	n int
}

// NewRepeatReader создаёт reader.
func NewRepeatReader(b byte, n int) *RepeatReader {
	return &RepeatReader{B: b, N: n}
}

// Read выдаёт очередную порцию байта B.
func (r *RepeatReader) Read(b []byte) (int, error) {
	// TODO
	return 0, io.EOF
}

// CycleReader бесконечно повторяет данные.
type CycleReader struct {
	Data []byte
	pos  int
}

// NewCycleReader создаёт циклический reader.
func NewCycleReader(data []byte) *CycleReader {
	return &CycleReader{Data: data}
}

// Read выдаёт очередную порцию по кругу.
func (r *CycleReader) Read(b []byte) (int, error) {
	// TODO
	return 0, io.EOF
}
