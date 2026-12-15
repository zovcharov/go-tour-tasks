# Задача 20.5: Сводка по заказам

Тема тура: [Exercise: Maps](https://go.dev/tour/moretypes/20)

## Условие

В заготовке объявлен тип `Order`. Реализуйте аналитику по заказам:

```go
func TotalByUser(orders []Order) map[string]int   // пользователь -> сумма
func CountByUser(orders []Order) map[string]int   // пользователь -> число заказов
func TopUser(orders []Order) (string, int)        // пользователь с макс. суммой; пусто — ("", 0)
```

## Проверка

```sh
go test ./03-moretypes/20-exercise-maps/task5/
```
