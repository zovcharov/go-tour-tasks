package task4

// User — пользователь.
type User struct {
	Name string
	Age  int
}

// NewUser создаёт пользователя; отрицательный возраст заменяется нулём.
func NewUser(name string, age int) *User {
	return &User{} // TODO
}

// Rename переименовывает пользователя.
func Rename(u *User, name string) {
	// TODO
}

// Birthday увеличивает возраст на 1.
func Birthday(u *User) {
	// TODO
}
