# Задача 18.1: Литерал map со структурами

Тема тура: [Map literals continued](https://go.dev/tour/moretypes/18)

## Условие

В литерале `map[string]Vertex` тип значения можно опустить у вложенных
литералов: `{"origin": {0, 0}}`. В заготовке объявлен тип `Vertex`.
Реализуйте:

```go
func Vertices() map[string]Vertex
```

содержащую:

- `"origin"` → `{0, 0}`;
- `"unitX"` → `{1, 0}`;
- `"unitY"` → `{0, 1}`.

## Проверка

```sh
go test ./03-moretypes/18-map-literals-continued/task1/
```
