# Задача 3.2: Банковский счёт с методами

Тема тура: [Pointer receivers](https://go.dev/tour/methods/3)

## Условие

Перепишите счёт из More Types на методы:

```go
func (a *Account) Deposit(amount int) bool  // amount > 0
func (a *Account) Withdraw(amount int) bool // amount > 0 и хватает средств
func (a Account) GetBalance() int
func (a *Account) TransferTo(to *Account, amount int) bool // снять у себя и положить на to
```

`TransferTo` атомарна: если снять нельзя — ничего не происходит.

## Проверка

```sh
go test ./04-methods/03-methods-with-pointer-receivers/task2/
```
