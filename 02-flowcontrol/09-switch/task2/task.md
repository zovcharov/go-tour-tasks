# Задача 9.2: Несколько значений в одном case

Тема тура: [Switch](https://go.dev/tour/flowcontrol/9)

## Условие

В один `case` можно перечислить несколько значений через запятую.
Реализуйте:

```go
func VowelOrConsonant(ch byte) string
```

для строчных латинских букв:

- гласные (`a, e, i, o, u`) → `"vowel"`;
- остальные буквы `b-z` → `"consonant"`;
- не буква → `"not a letter"`.

Подсказка: один `case 'a', 'e', 'i', 'o', 'u':` покрывает все гласные.

## Проверка

```sh
go test ./02-flowcontrol/09-switch/task2/
```
