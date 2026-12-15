# Задача 19.4: Голосование

Тема тура: [Mutating maps](https://go.dev/tour/moretypes/19)

## Условие

Смоделируйте систему голосования. Реализуйте:

```go
func NewPoll() map[string]int
func Vote(poll map[string]int, candidate string) // +1 голос
func Unvote(poll map[string]int, candidate string) bool // -1 голос; нельзя уйти в минус
func Winner(poll map[string]int) (string, int)   // победитель; пустая — ("", 0)
func Candidates(poll map[string]int) int         // число кандидатов с голосами > 0
```

`Winner` при равенстве голосов возвращает любого из лидеров, но тесты
используют однозначных победителей. `Unvote` при нулевом счётчике
возвращает `false` и не меняет map.

## Проверка

```sh
go test ./03-moretypes/19-mutating-maps/task4/
```
