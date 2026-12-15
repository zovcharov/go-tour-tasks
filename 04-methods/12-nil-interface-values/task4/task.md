# Задача 12.4: Значение по умолчанию

Тема тура: [Nil interface values](https://go.dev/tour/methods/12)

## Условие

Реализуйте функции, подставляющие значение по умолчанию для
nil-интерфейсов:

```go
type Encoder interface { Encode(v string) string }

type JSONEncoder struct{}
func (JSONEncoder) Encode(v string) string // `{"value": "<v>"}`

func OrDefault(e Encoder, def Encoder) Encoder // e, если не nil, иначе def
func EncodeSafe(e Encoder, v string) string     // e.Encode(v) или "<nil>" для nil-интерфейса
func FirstNonNil(encoders ...Encoder) Encoder   // первый не-nil; все nil — nil
```

## Проверка

```sh
go test ./04-methods/12-nil-interface-values/task4/
```
