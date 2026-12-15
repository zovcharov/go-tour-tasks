package task1

import "io"

// rot13Reader — reader с ROT13-трансформацией.
type rot13Reader struct {
	r io.Reader
}

// NewRot13Reader создаёт ROT13-reader.
func NewRot13Reader(r io.Reader) io.Reader {
	return &rot13Reader{r: r}
}

// Read читает и преобразует байты.
func (rot *rot13Reader) Read(b []byte) (int, error) {
	// TODO
	return 0, io.EOF
}
