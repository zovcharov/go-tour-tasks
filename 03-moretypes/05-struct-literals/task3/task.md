# Задача 5.3: Фабрики пользователей

Тема тура: [Struct literals](https://go.dev/tour/moretypes/5)

## Условие

В заготовке объявлен тип `User` с полями `Name`, `Role`, `Age`.
Реализуйте фабрики через литералы:

```go
func AdminUser(name string) User // Role: "admin", Age: 0
func GuestUser() User            // Name: "guest", Role: "guest"
func CustomUser(name, role string, age int) User
```

Если `role` пустая — `CustomUser` подставляет `"user"`.

## Проверка

```sh
go test ./03-moretypes/05-struct-literals/task3/
```
