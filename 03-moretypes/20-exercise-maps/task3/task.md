# Задача 20.3: Анализ текста

Тема тура: [Exercise: Maps](https://go.dev/tour/moretypes/20)

## Условие

Реализуйте функции анализа текста через map:

```go
func WordLengths(s string) map[int]int   // длина слова -> число слов этой длины
func UniqueWords(s string) int           // число различных слов
func TopWords(s string, n int) []string  // n самых частых слов по убыванию частоты
```

`TopWords`:
- сортировка по убыванию частоты; при равенстве — по алфавиту;
- `n <= 0` или `n > числа слов` — вернуть все слова (отсортированные).

## Проверка

```sh
go test ./03-moretypes/20-exercise-maps/task3/
```
