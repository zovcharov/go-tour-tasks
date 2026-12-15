# Задача 5.2: Индекс массы тела

Тема тура: [Functions continued](https://go.dev/tour/basics/6)

## Условие

Реализуйте функцию (сгруппируйте параметры одного типа):

```go
func BMI(weightKg, heightM float64) float64
```

ИМТ = вес / рост². Дополнительно реализуйте классификацию:

```go
func BMICategory(bmi float64) string
```

- `< 18.5` → `"underweight"`;
- `< 25` → `"normal"`;
- `< 30` → `"overweight"`;
- иначе → `"obese"`.

## Проверка

```sh
go test ./01-basics/05-functions-continued/task2/
```
