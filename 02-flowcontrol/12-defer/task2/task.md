# Задача 12.2: Логирование через defer

Тема тура: [Defer](https://go.dev/tour/flowcontrol/12)

## Условие

Типичное применение `defer` — гарантированное логирование/очистка.
Реализуйте:

```go
func Compute(a, b int) (result int, log string)
```

- в начале тела: `log = "start;"`;
- зарегистрируйте `defer`, добавляющий `"end;"` к `log`;
- присвойте `result = a + b` и вернитесь.

Ожидаемый `log` — `"start;end;"` независимо от того, откуда произошёл
выход из функции.

## Проверка

```sh
go test ./02-flowcontrol/12-defer/task2/
```
