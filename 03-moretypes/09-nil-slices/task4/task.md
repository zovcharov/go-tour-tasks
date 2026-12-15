# Задача 9.4: nil в структурах

Тема тура: [Nil slices](https://go.dev/tour/moretypes/9)

## Условие

Нулевое значение структуры содержит `nil`-слайсы. В заготовке объявлен
тип `Team`. Реализуйте:

```go
func NewTeam(name string) Team // Members — nil (не инициализируйте!)
func AddMember(t *Team, name string) // добавить участника (append работает и с nil)
func MemberCount(t *Team) int // число участников; nil-указатель — 0
```

## Проверка

```sh
go test ./03-moretypes/09-nil-slices/task4/
```
