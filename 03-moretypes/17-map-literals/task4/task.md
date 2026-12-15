# Задача 17.4: Параметры окружения

Тема тура: [Map literals](https://go.dev/tour/moretypes/17)

## Условие

В заготовке объявлен тип `Env`. Реализуйте:

```go
func DefaultEnv() map[string]Env // {"dev": {...}, "staging": {...}, "prod": {...}}
func GetEnv(name string) (Env, bool) // окружение по имени
```

Значения по умолчанию:

| Имя | Host | Port | Debug |
|---|---|---|---|
| dev | localhost | 8080 | true |
| staging | staging.example.com | 8443 | false |
| prod | example.com | 443 | false |

## Проверка

```sh
go test ./03-moretypes/17-map-literals/task4/
```
