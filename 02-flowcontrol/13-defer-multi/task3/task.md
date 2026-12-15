# Задача 13.3: Стек через defer

Тема тура: [Stacking defers](https://go.dev/tour/flowcontrol/13)

## Условие

Реализуйте «выгрузку стека» через defer с вариадическими параметрами:

```go
func PopOrder(items ...string) (s string)
```

- для каждого элемента `items` зарегистрируйте defer, добавляющий его к
  `s` через `;` (формат: `item;`);
- без аргументов → `""`.

Пример: `PopOrder("a", "b", "c")` → `"c;b;a;"` — последний положенный на
стек элемент «вынимается» первым.

## Проверка

```sh
go test ./02-flowcontrol/13-defer-multi/task3/
```
