package task4

import "io"

// Rot13String применяет ROT13 к строке.
func Rot13String(s string) string {
	// TODO
	return ""
}

// Transform — универсальный reader-трансформер.
type transformReader struct {
	r io.Reader
	f func(byte) byte
}

// Transform создаёт reader, применяющий f к каждому байту.
func Transform(r io.Reader, f func(byte) byte) io.Reader {
	return &transformReader{r: r, f: f}
}

// Read читает и применяет f.
func (t *transformReader) Read(b []byte) (int, error) {
	// TODO
	return 0, io.EOF
}

// TransformString применяет f к строке.
func TransformString(s string, f func(byte) byte) string {
	// TODO
	return ""
}
