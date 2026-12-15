# Задача 18.4: Игровое поле

Тема тура: [Map literals continued](https://go.dev/tour/moretypes/18)

## Условие

В заготовке объявлены типы `Pos` и `Cell`. Игровое поле — map координат
на клетки. Реализуйте:

```go
func NewBoard() map[Pos]Cell // пустое поле
func Place(b map[Pos]Cell, p Pos, c Cell) // поставить клетку
func At(b map[Pos]Cell, p Pos) (Cell, bool)
func Neighbors(b map[Pos]Cell, p Pos) int // число соседей по 4 направлениям (вверх/вниз/влево/вправо)
```

## Проверка

```sh
go test ./03-moretypes/18-map-literals-continued/task4/
```
