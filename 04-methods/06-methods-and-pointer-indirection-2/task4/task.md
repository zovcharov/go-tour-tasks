# Задача 6.4: Указатель на значение в разных контекстах

Тема тура: [Methods and pointer indirection 2](https://go.dev/tour/methods/6)

## Условие

Реализуйте функции, работающие с указателями на структуры в разных
контекстах:

```go
type Config struct { Debug bool; Retries int }

func NewConfig() *Config           // Debug: false, Retries: 3
func (c *Config) EnableDebug()     // включить отладку
func (c *Config) Retry() bool      // потратить попытку; false если попытки кончились
func (c Config) String() string    // "debug=false retries=3"
func Merge(dst, src *Config)       // скопировать настройки src в dst
```

## Проверка

```sh
go test ./04-methods/06-methods-and-pointer-indirection-2/task4/
```
