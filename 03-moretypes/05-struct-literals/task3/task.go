package task3

// User — пользователь с ролью.
type User struct {
	Name string
	Role string
	Age  int
}

// AdminUser создаёт администратора.
func AdminUser(name string) User {
	// TODO
	return User{}
}

// GuestUser создаёт гостя.
func GuestUser() User {
	// TODO
	return User{}
}

// CustomUser создаёт пользователя; пустая role заменяется на "user".
func CustomUser(name, role string, age int) User {
	// TODO
	return User{}
}
