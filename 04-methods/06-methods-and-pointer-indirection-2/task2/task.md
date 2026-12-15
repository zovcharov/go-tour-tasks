# Задача 6.2: Карта и адресуемость

Тема тура: [Methods and pointer indirection 2](https://go.dev/tour/methods/6)

## Условие

Элемент map **не адресуем**: `m["k"].PointerMethod()` не скомпилируется.
Правильный паттерн — достать, изменить, положить обратно. Реализуйте:

```go
type Score struct { Points int }
func (s *Score) Add(p int)

func IncrementWrong(m map[string]Score, key string) bool // достать-изменить-положить; false если ключа нет
func IncrementByPointer(m map[string]*Score, key string) bool // указатели в map — можно менять на месте
```

Вторая функция работает, потому что указатель можно скопировать из map,
а объект по нему остаётся тем же.

## Проверка

```sh
go test ./04-methods/06-methods-and-pointer-indirection-2/task2/
```
