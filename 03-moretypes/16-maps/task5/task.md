# Задача 16.5: Телефонная книга

Тема тура: [Maps](https://go.dev/tour/moretypes/16)

## Условие

Смоделируйте телефонную книгу на map. Реализуйте:

```go
func NewPhoneBook() map[string]string // пустая не-nil map
func AddContact(pb map[string]string, name, phone string) // добавить/обновить
func Find(pb map[string]string, name string) (string, bool)
func RemoveContact(pb map[string]string, name string)
func Count(pb map[string]string) int
```

Все функции безопасны для `nil` (кроме `NewPhoneBook`, которая всегда
возвращает рабочую map).

## Проверка

```sh
go test ./03-moretypes/16-maps/task5/
```
