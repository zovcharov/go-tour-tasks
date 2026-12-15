package task3

import "io"

// atbashReader — reader с шифром Атбаш.
type atbashReader struct {
	r io.Reader
}

// NewAtbashReader создаёт Атбаш-reader.
func NewAtbashReader(r io.Reader) io.Reader {
	return &atbashReader{r: r}
}

// Read читает и преобразует по Атбаш.
func (a *atbashReader) Read(b []byte) (int, error) {
	// TODO
	return 0, io.EOF
}

// upperReader — reader в верхний регистр.
type upperReader struct {
	r io.Reader
}

// NewUpperReader создаёт reader верхнего регистра.
func NewUpperReader(r io.Reader) io.Reader {
	return &upperReader{r: r}
}

// Read читает и переводит в верхний регистр.
func (u *upperReader) Read(b []byte) (int, error) {
	// TODO
	return 0, io.EOF
}
