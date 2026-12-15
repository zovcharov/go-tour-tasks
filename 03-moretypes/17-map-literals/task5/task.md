# Задача 17.5: Оценки студентов

Тема тура: [Map literals](https://go.dev/tour/moretypes/17)

## Условие

Реализуйте функции над литералом map:

```go
func Grades() map[string][]int // {"ann": {5, 4, 5}, "bob": {3, 4}, "cat": {5}}
func AverageGrade(grades map[string][]int, name string) (float64, bool)
func BestStudent(grades map[string][]int) string // имя с лучшим средним; пустая map — ""
```

`AverageGrade` для отсутствующего имени или пустого списка оценок
возвращает `(0, false)`.

## Проверка

```sh
go test ./03-moretypes/17-map-literals/task5/
```
