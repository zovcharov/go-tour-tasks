# Задача 1.4: Методы пользователя

Тема тура: [Methods](https://go.dev/tour/methods/1)

## Условие

Реализуйте методы для `User`:

```go
func (u User) Greet() string    // "Привет, <Name>!"
func (u User) IsAdult() bool    // Age >= 18
func (u User) NextYear() User   // новый User с возрастом +1
func (u User) Initials() string // первые буквы имени и фамилии: "Иван Петров" -> "ИП"
```

Для `Initials` используйте `strings.Fields` и первую руну каждого слова
(для юникода — `[]rune(word)[0]`).

## Проверка

```sh
go test ./04-methods/01-methods/task4/
```
