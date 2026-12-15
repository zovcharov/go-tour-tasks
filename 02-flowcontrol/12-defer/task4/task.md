# Задача 12.4: Открытие и закрытие ресурса

Тема тура: [Defer](https://go.dev/tour/flowcontrol/12)

## Условие

`defer` — стандартный способ гарантировать «закрытие» ресурса. Смоделируйте
это на строке-логе. Реализуйте:

```go
func UseResource(name string) (log string)
```

- присвойте `log = "open(" + name + ");"`;
- зарегистрируйте defer, добавляющий `"close(" + name + ");"`;
- добавьте в середину `"work;"`.

Итог: `"open(db);work;close(db);"`.

## Проверка

```sh
go test ./02-flowcontrol/12-defer/task4/
```
