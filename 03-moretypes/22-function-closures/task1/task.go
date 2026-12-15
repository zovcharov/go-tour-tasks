package task1

// Counter возвращает функцию-счётчик: 1, 2, 3, ...
func Counter() func() int {
	return func() int { return -1 } // TODO: захватите переменную n
}
