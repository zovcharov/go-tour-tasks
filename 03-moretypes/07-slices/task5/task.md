# Задача 7.5: Срез слайса

Тема тура: [Slices](https://go.dev/tour/moretypes/7)

## Условие

Слайсы можно «нарезать»: `s[low:high]`. Реализуйте безопасные срезы с
проверкой границ:

```go
func FirstN(nums []int, n int) []int // первые n элементов; n <= 0 — пустой; n > len — весь слайс
func LastN(nums []int, n int) []int  // последние n элементов; те же правила
func Middle(nums []int) []int        // без первого и последнего; len < 2 — пустой
```

Возвращайте срезы исходного (не копии) — как ведёт себя `s[a:b]`.

## Проверка

```sh
go test ./03-moretypes/07-slices/task5/
```
