# Задача 18.5: Дерево категорий

Тема тура: [Map literals continued](https://go.dev/tour/moretypes/18)

## Условие

В заготовке объявлен тип `Node`. Реализуйте иерархию через map:

```go
func CategoryTree() map[string]Node // литерал дерева (см. ниже)
func ParentOf(tree map[string]Node, name string) (string, bool) // родитель; у корня — ("", false)
func ChildrenOf(tree map[string]Node, name string) []string // отсортированные дети
```

Структура дерева:

- `"root"` — корень (Parent: "");
- `"electronics"` → родитель `"root"`;
- `"books"` → родитель `"root"`;
- `"phones"` → родитель `"electronics"`;
- `"laptops"` → родитель `"electronics"`;
- `"fiction"` → родитель `"books"`.

## Проверка

```sh
go test ./03-moretypes/18-map-literals-continued/task5/
```
