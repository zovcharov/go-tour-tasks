# Задача 8.5: Рост ёмкости при append

Тема тура: [Slice length and capacity](https://go.dev/tour/moretypes/8)

## Условие

Когда `append` не хватает ёмкости, слайс перевыделяется и ёмкость растёт.
Реализуйте функцию-наблюдатель:

```go
func GrowthSteps(startCap, appends int) int
```

- создаёт `s := make([]int, 0, startCap)`;
- выполняет `appends` раз `s = append(s, 0)`;
- возвращает, сколько раз ёмкость **изменилась** в процессе
  (сравнивайте `cap` до и после каждого `append`).

Если `startCap < 0` или `appends < 0` — верните `-1`.

Подсказка: при `startCap = 0` первый `append` создаёт ёмкость — это тоже
изменение.

## Проверка

```sh
go test ./03-moretypes/08-slice-len-cap/task5/
```
