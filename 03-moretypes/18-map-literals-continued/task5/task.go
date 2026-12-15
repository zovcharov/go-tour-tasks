package task5

// Node — узел дерева категорий.
type Node struct {
	Name   string
	Parent string // имя родителя; у корня — ""
}

// CategoryTree возвращает дерево категорий.
func CategoryTree() map[string]Node {
	// TODO: литерал из шести узлов
	return nil
}

// ParentOf возвращает имя родителя узла.
func ParentOf(tree map[string]Node, name string) (string, bool) {
	// TODO
	return "", false
}

// ChildrenOf возвращает отсортированные имена детей узла.
func ChildrenOf(tree map[string]Node, name string) []string {
	// TODO
	return nil
}
