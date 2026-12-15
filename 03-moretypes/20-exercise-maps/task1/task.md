# Задача 20.1: WordCount — упражнение из тура

Тема тура: [Exercise: Maps](https://go.dev/tour/moretypes/20)

## Условие

Это упражнение прямо из тура: реализуйте подсчёт слов в строке.

```go
func WordCount(s string) map[string]int
```

- слова разделяются пробельными символами (`strings.Fields`);
- регистр важен: `"Go"` и `"go"` — разные слова;
- пустая строка → пустая не-nil map.

## Пример

`WordCount("go go gophers")` → `{"go": 2, "gophers": 1}`

## Проверка

```sh
go test ./03-moretypes/20-exercise-maps/task1/
```
