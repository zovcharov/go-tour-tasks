package task5

// Renderable — то, что можно отрендерить.
type Renderable interface {
	Render() string
}

// Heading — заголовок.
type Heading struct {
	Text  string
	Level int
}

// Render возвращает HTML заголовка.
func (h Heading) Render() string {
	// TODO
	return ""
}

// Paragraph — абзац.
type Paragraph struct {
	Text string
}

// Render возвращает HTML абзаца.
func (p Paragraph) Render() string {
	// TODO
	return ""
}

// List — маркированный список.
type List struct {
	Items []string
}

// Render возвращает HTML списка.
func (l List) Render() string {
	// TODO
	return ""
}

// RenderDocument рендерит документ целиком.
func RenderDocument(parts []Renderable) string {
	// TODO
	return ""
}

// CountTags считает вхождения открывающего тега в строке.
func CountTags(doc string, tag string) int {
	// TODO: strings.Count
	return -1
}
