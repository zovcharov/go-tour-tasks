# Задача 4.2: Банковский счёт

Тема тура: [Struct Pointers](https://go.dev/tour/moretypes/4)

## Условие

В заготовке объявлен тип `Account`. Реализуйте операции, изменяющие
счёт через указатель:

```go
func Deposit(a *Account, amount int) bool  // пополнение; amount <= 0 — отказ
func Withdraw(a *Account, amount int) bool // снятие; amount <= 0 или недостаточно средств — отказ
func Balance(a *Account) int               // текущий баланс; для nil — 0
```

При отказе баланс не меняется, возвращается `false`.

## Проверка

```sh
go test ./03-moretypes/04-struct-pointers/task2/
```
