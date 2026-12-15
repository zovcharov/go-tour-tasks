# Задача 20.2: Частота рун

Тема тура: [Exercise: Maps](https://go.dev/tour/moretypes/20)

## Условие

Реализуйте подсчёт частоты **рун** (не байт!) в строке:

```go
func RuneFreq(s string) map[rune]int
func MostFrequentRune(s string) (rune, int) // самая частая руна; пустая — (0, 0)
```

`MostFrequentRune` при равенстве частот возвращает руну, которая
встретилась **раньше** в строке.

## Проверка

```sh
go test ./03-moretypes/20-exercise-maps/task2/
```
