# Задача 9.5: OrEmpty — нормализация nil

Тема тура: [Nil slices](https://go.dev/tour/moretypes/9)

## Условие

Иногда перед сериализацией/выводом нужно заменить `nil` на пустой слайс.
Реализуйте:

```go
func OrEmpty(s []int) []int
```

- если `s == nil` — возвращает пустой **не**-nil слайс (`[]int{}`);
- иначе — возвращает `s` без изменений.

## Проверка

```sh
go test ./03-moretypes/09-nil-slices/task5/
```
