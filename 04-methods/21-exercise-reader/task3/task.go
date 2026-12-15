package task3

import "io"

// CountingReader считает прочитанные байты.
type CountingReader struct {
	R io.Reader
	N int
}

// Read делегирует чтение и считает байты.
func (cr *CountingReader) Read(b []byte) (int, error) {
	// TODO
	return 0, io.EOF
}

// LimitReader ограничивает число читаемых байт.
type LimitReader struct {
	R   io.Reader
	Max int64
	n   int64
}

// Read отдаёт не больше Max байт суммарно.
func (lr *LimitReader) Read(b []byte) (int, error) {
	// TODO
	return 0, io.EOF
}
