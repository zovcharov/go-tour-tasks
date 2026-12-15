# Задача 8.5: Разные способы объявления

Тема тура: [Variables](https://go.dev/tour/basics/9)

## Условие

Реализуйте функцию:

```go
func Describe() string
```

которая возвращает строку `"x=1 y=hello z=true"`, при этом внутри должны
быть использованы **все три** способа объявления:

```go
var x int = 1        // var + тип + значение
var y = "hello"      // var + значение (тип выведен)
var z bool           // var + тип (нулевое значение), затем z = true
```

Соберите строку через `fmt.Sprintf`.

## Проверка

```sh
go test ./01-basics/08-variables/task5/
```
