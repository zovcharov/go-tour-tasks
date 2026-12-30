package task2

// Greet возвращает приветствие для name.
// Для пустого имени возвращает "Привет, мир!".
func Greet(name string) string {
	// TODO: реализуйте функцию
	if len(name) == 0 {
		return "Привет, мир!"
	}

	return "Привет, " + name + "!"
}
