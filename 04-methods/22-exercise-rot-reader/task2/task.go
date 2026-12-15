package task2

import "io"

// rotNReader — reader с ROT-N-трансформацией.
type rotNReader struct {
	r io.Reader
	n int
}

// NewRotNReader создаёт ROT-N-reader.
func NewRotNReader(r io.Reader, n int) io.Reader {
	return &rotNReader{r: r, n: n}
}

// Read читает и сдвигает буквы на n позиций.
func (rot *rotNReader) Read(b []byte) (int, error) {
	// TODO
	return 0, io.EOF
}
