# Задача 11.4: Фабрика с nil-реализацией

Тема тура: [Interface values with nil](https://go.dev/tour/methods/11)

## Условие

Реализуйте фабрику обработчиков, которая для неизвестных типов возвращает
**интерфейс с nil-указателем** (а не nil-интерфейс!) — и обработчик,
который с этим корректно работает:

```go
type Handler interface { Handle(input string) string }

type UpperHandler struct{}
func (h *UpperHandler) Handle(input string) string // strings.ToUpper; nil -> input как есть
type LowerHandler struct{}
func (h *LowerHandler) Handle(input string) string // strings.ToLower; nil -> input как есть

func HandlerFor(kind string) Handler // "upper"/"lower"; иначе — (*UpperHandler)(nil)
func Process(h Handler, input string) string // h.Handle с защитой от nil-интерфейса
```

## Проверка

```sh
go test ./04-methods/11-interface-values-with-nil/task4/
```
