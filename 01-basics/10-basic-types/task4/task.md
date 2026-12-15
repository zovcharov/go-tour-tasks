# Задача 10.4: Логические операции

Тема тура: [Basic types](https://go.dev/tour/basics/11)

## Условие

Реализуйте логические функции без использования готовых операторов там,
где это указано:

```go
func Xor(a, b bool) bool  // исключающее ИЛИ (можно через !=)
func Nand(a, b bool) bool // НЕ-И: !(a && b)
func Implication(a, b bool) bool // a → b, то есть !a || b
```

## Таблица истинности Xor

| a | b | Xor |
|---|---|---|
| false | false | false |
| false | true | true |
| true | false | true |
| true | true | false |

## Проверка

```sh
go test ./01-basics/10-basic-types/task4/
```
