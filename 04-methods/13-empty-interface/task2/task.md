# Задача 13.2: Коробка для любых значений

Тема тура: [Empty interface](https://go.dev/tour/methods/13)

## Условие

Реализуйте тип-контейнер для значения любого типа:

```go
func NewBox(v any) *Box
func (b *Box) Get() any      // значение; nil-Box -> nil
func (b *Box) Set(v any)
func (b *Box) IsEmpty() bool // значение nil (или Box nil)
func (b *Box) Type() string  // тип значения; пусто -> "<nil>"
func (b *Box) String() string // "Box(<значение>)" или "Box(empty)"
```

## Проверка

```sh
go test ./04-methods/13-empty-interface/task2/
```
