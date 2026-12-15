# Задача 13.4: События разных типов

Тема тура: [Empty interface](https://go.dev/tour/methods/13)

## Условие

Шина событий, где событие — значение любого типа. Реализуйте:

```go
func NewEventBus() *EventBus
func (b *EventBus) Emit(event any)
func (b *EventBus) Events() []any // все события
func (b *EventBus) Count() int
func (b *EventBus) LastOfType(typeName string) any // последнее событие типа (%T); нет — nil
func (b *EventBus) Clear()
```

## Проверка

```sh
go test ./04-methods/13-empty-interface/task4/
```
