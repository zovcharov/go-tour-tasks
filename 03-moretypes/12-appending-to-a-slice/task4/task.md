# Задача 12.4: Вставка и удаление по индексу

Тема тура: [Appending to a slice](https://go.dev/tour/moretypes/12)

## Условие

Реализуйте операции над слайсом, возвращающие **новый** слайс
(вход не мутируется):

```go
func Insert(s []int, i int, x int) []int // вставить x на позицию i
func Remove(s []int, i int) []int        // удалить элемент с индексом i
```

Правила:
- `Insert`: `i < 0` → в начало; `i > len(s)` → в конец;
- `Remove`: индекс вне границ → вернуть копию без изменений.

## Проверка

```sh
go test ./03-moretypes/12-appending-to-a-slice/task4/
```
