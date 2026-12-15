# Задача 1.5: Вектор и его методы

Тема тура: [Methods](https://go.dev/tour/methods/1)

## Условие

Реализуйте методы для `Vec`:

```go
func (v Vec) Norm() float64        // длина вектора
func (v Vec) Dot(w Vec) float64    // скалярное произведение
func (v Vec) Add(w Vec) Vec        // сумма векторов
func (v Vec) Normalize() Vec       // единичный вектор; для нулевого — нулевой
func (v Vec) AngleCos(w Vec) float64 // косинус угла: Dot / (Norm*Norm); для нулевого — 0
```

## Проверка

```sh
go test ./04-methods/01-methods/task5/
```
