# Задача 5.1: Конструкторы через литералы

Тема тура: [Struct literals](https://go.dev/tour/moretypes/5)

## Условие

Структуру можно создать литералом: `Point{1, 2}` (позиционно) или
`Point{X: 1, Y: 2}` (по именам полей). В заготовке объявлен тип `Point`.
Реализуйте:

```go
func NewPoint(x, y int) Point   // литерал с именами полей
func Origin() Point             // литерал без полей: Point{} — все нули
func Unit() Point               // Point{X: 1, Y: 1}
```

## Проверка

```sh
go test ./03-moretypes/05-struct-literals/task1/
```
