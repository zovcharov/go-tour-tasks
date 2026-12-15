# Задача 3.4: Термостат

Тема тура: [Pointer receivers](https://go.dev/tour/methods/3)

## Условие

Реализуйте термостат с ограничениями температуры (10–30 °C):

```go
func NewThermostat(initial float64) *Thermostat // температура зажимается в 10-30
func (t *Thermostat) Set(temp float64) bool     // установить; за пределами — false и ничего не меняется
func (t *Thermostat) Raise(delta float64)       // повысить с зажимом в 30
func (t *Thermostat) Lower(delta float64)       // понизить с зажимом в 10
func (t Thermostat) Temp() float64
```

## Проверка

```sh
go test ./04-methods/03-methods-with-pointer-receivers/task4/
```
