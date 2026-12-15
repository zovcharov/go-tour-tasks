# Задача 18.3: Расписание на неделю

Тема тура: [Map literals continued](https://go.dev/tour/moretypes/18)

## Условие

В заготовке объявлен тип `Meeting`. Реализуйте:

```go
func Schedule() map[string][]Meeting // день -> список встреч
func MeetingsOn(day string) []Meeting // встречи дня; нет дня — nil
func BusyDays() []string // дни, где есть хотя бы одна встреча (отсортируйте!)
```

Расписание:

- `"mon"`: `{"Standup", 10, 15}`, `{"Review", 16, 60}`;
- `"wed"`: `{"1:1", 14, 30}`;
- `"fri"`: `{"Demo", 11, 45}`.

## Проверка

```sh
go test ./03-moretypes/18-map-literals-continued/task3/
```
