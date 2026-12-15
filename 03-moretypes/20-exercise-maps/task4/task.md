# Задача 20.4: Индекс поиска

Тема тура: [Exercise: Maps](https://go.dev/tour/moretypes/20)

## Условие

Постройте инвертированный индекс документов: для каждого слова храните
список документов, где оно встречается.

```go
func BuildIndex(docs map[string]string) map[string][]string
```

- `docs`: имя документа → текст;
- результат: слово → отсортированный список имён документов;
- слова разделяются `strings.Fields`;
- в одном документе слово учитывается один раз.

## Пример

```go
docs := map[string]string{
    "a.txt": "go is great",
    "b.txt": "go is fun",
}
// "go" -> ["a.txt", "b.txt"], "great" -> ["a.txt"]
```

## Проверка

```sh
go test ./03-moretypes/20-exercise-maps/task4/
```
