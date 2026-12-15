# Задача 7.2: Неизменяемый тип — значение

Тема тура: [Choosing a value or pointer receiver](https://go.dev/tour/methods/7)

## Условие

Для маленьких «неизменяемых» типов ресивер-значение удобнее: методы
возвращают новые значения. Реализуйте `Money`:

```go
func (m Money) Amount() int
func (m Money) Currency() string
func (m Money) Add(other Money) (Money, bool) // false при разных валютах
func (m Money) Sub(other Money) (Money, bool)
func (m Money) Mul(k int) Money
func (m Money) IsZero() bool
func NewMoney(amount int, currency string) Money // отрицательная сумма -> 0
```

## Проверка

```sh
go test ./04-methods/07-choosing-a-value-or-pointer-receiver/task2/
```
