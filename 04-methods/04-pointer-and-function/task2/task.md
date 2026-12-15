# Задача 4.2: Конвертер — функция и метод

Тема тура: [Methods vs. pointer receivers](https://go.dev/tour/methods/4)

## Условие

Реализуйте два API для конвертации валют и сравните их:

```go
func ConvertRubToUsd(rub float64, rate float64) float64 // функция
type Wallet struct { Rub float64 }
func (w Wallet) ToUsd(rate float64) float64   // метод-значение
func (w *Wallet) Spend(amount float64) bool   // метод-указатель
func (w Wallet) CanAfford(amount float64) bool
```

`Spend` уменьшает `Rub`, если хватает средств (`amount > 0`).

## Проверка

```sh
go test ./04-methods/04-pointer-and-function/task2/
```
