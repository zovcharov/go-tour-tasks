package task4

// User — пользователь.
type User struct {
	Name string
	Age  int
}

// Greet возвращает приветствие.
func (u User) Greet() string {
	// TODO
	return ""
}

// IsAdult возвращает true для 18+.
func (u User) IsAdult() bool {
	// TODO
	return false
}

// NextYear возвращает пользователя возрастом на год старше.
func (u User) NextYear() User {
	// TODO
	return User{}
}

// Initials возвращает инициалы: "Иван Петров" -> "ИП".
func (u User) Initials() string {
	// TODO
	return ""
}
