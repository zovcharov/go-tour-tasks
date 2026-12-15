# Задача 4.5: Масштабирование прямоугольника

Тема тура: [Struct Pointers](https://go.dev/tour/moretypes/4)

## Условие

В заготовке объявлен тип `Rect`. Реализуйте:

```go
func Scale(r *Rect, k float64)  // умножить W и H на k
func IsSquare(r *Rect) bool     // W == H; для nil — false
func Normalize(r *Rect)         // если W < H — поменять местами (чтобы W >= H)
```

Все функции, кроме `IsSquare`, игнорируют `nil`.

## Проверка

```sh
go test ./03-moretypes/04-struct-pointers/task5/
```
