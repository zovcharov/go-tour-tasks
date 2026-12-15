package task1

import "io"

// MyReader — бесконечный поток байт 'A'.
type MyReader struct{}

// Read заполняет буфер байтами 'A'.
func (r MyReader) Read(b []byte) (int, error) {
	// TODO: заполните b байтами 'A' и верните (len(b), nil)
	// ВНИМАНИЕ: возврат (0, nil) зациклит читателей — верните io.EOF,
	// пока не реализуете настоящую логику.
	return 0, io.EOF
}
