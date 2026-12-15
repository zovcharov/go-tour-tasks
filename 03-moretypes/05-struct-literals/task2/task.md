# Задача 5.2: Конфигурация по умолчанию

Тема тура: [Struct literals](https://go.dev/tour/moretypes/5)

## Условие

В заготовке объявлен тип `Config`. Реализуйте функции, возвращающие
литералы структур:

```go
func DefaultConfig() Config // Host: "localhost", Port: 8080, Debug: false
func ProductionConfig() Config // Host: "prod.example.com", Port: 443, Debug: false
func DebugConfig() Config   // Host: "localhost", Port: 8080, Debug: true
```

Используйте литералы с именами полей — не указывайте поля, которые должны
остаться нулевыми (например, `Debug: false` можно опустить).

## Проверка

```sh
go test ./03-moretypes/05-struct-literals/task2/
```
