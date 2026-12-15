package task5

// NewPhoneBook создаёт пустую телефонную книгу.
func NewPhoneBook() map[string]string {
	// TODO: make или литерал
	return nil
}

// AddContact добавляет или обновляет контакт.
func AddContact(pb map[string]string, name, phone string) {
	// TODO
}

// Find ищет телефон по имени.
func Find(pb map[string]string, name string) (string, bool) {
	// TODO
	return "", false
}

// RemoveContact удаляет контакт.
func RemoveContact(pb map[string]string, name string) {
	// TODO
}

// Count возвращает число контактов.
func Count(pb map[string]string) int {
	// TODO
	return -1
}
