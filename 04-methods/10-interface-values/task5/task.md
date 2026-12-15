# Задача 10.5: Полиморфный рендер

Тема тура: [Interface values](https://go.dev/tour/methods/10)

## Условие

Реализуйте рендер документов через интерфейс:

```go
type Renderable interface { Render() string }

type Heading struct { Text string; Level int } // Render: "<h1>Text</h1>" (Level 1-6, иначе 1)
type Paragraph struct{ Text string }           // Render: "<p>Text</p>"
type List struct{ Items []string }             // Render: "<ul><li>a</li><li>b</li></ul>"

func RenderDocument(parts []Renderable) string // склейка Render() всех частей
func CountTags(doc string, tag string) int     // число вхождений "<"+tag+">" в строке
```

## Проверка

```sh
go test ./04-methods/10-interface-values/task5/
```
