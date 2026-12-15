package task5

import "io"

// Chain применяет функции к каждому байту последовательно.
func Chain(r io.Reader, fs ...func(byte) byte) io.Reader {
	return r // TODO: применяйте fs по очереди
}

// Pipeline: upper, затем ROT13.
func Pipeline(r io.Reader) io.Reader {
	return r // TODO
}

// ReverseBytes отдаёт байты потока в обратном порядке.
func ReverseBytes(r io.Reader) io.Reader {
	return r // TODO
}
