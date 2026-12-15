package task5

import "testing"

func TestHeadingRender(t *testing.T) {
	cases := []struct {
		h    Heading
		want string
	}{
		{Heading{"Title", 1}, "<h1>Title</h1>"},
		{Heading{"Sub", 3}, "<h3>Sub</h3>"},
		{Heading{"X", 0}, "<h1>X</h1>"},  // невалидный уровень -> 1
		{Heading{"X", 10}, "<h1>X</h1>"}, // невалидный уровень -> 1
	}
	for _, c := range cases {
		if got := c.h.Render(); got != c.want {
			t.Errorf("Render = %q, want %q", got, c.want)
		}
	}
}

func TestParagraphListRender(t *testing.T) {
	if got := (Paragraph{"hello"}).Render(); got != "<p>hello</p>" {
		t.Errorf("Paragraph.Render = %q", got)
	}
	l := List{[]string{"a", "b"}}
	if got := l.Render(); got != "<ul><li>a</li><li>b</li></ul>" {
		t.Errorf("List.Render = %q", got)
	}
	if got := (List{}).Render(); got != "<ul></ul>" {
		t.Errorf("пустой List.Render = %q", got)
	}
}

func TestRenderDocument(t *testing.T) {
	doc := RenderDocument([]Renderable{
		Heading{"Title", 1},
		Paragraph{"text"},
		List{[]string{"x"}},
	})
	want := "<h1>Title</h1><p>text</p><ul><li>x</li></ul>"
	if doc != want {
		t.Errorf("RenderDocument = %q, want %q", doc, want)
	}
	if got := RenderDocument(nil); got != "" {
		t.Errorf("RenderDocument(nil) = %q", got)
	}
	if got := CountTags(doc, "p"); got != 1 {
		t.Errorf("CountTags(p) = %d", got)
	}
	if got := CountTags(doc, "li"); got != 1 {
		t.Errorf("CountTags(li) = %d", got)
	}
	if got := CountTags(doc, "h1"); got != 1 {
		t.Errorf("CountTags(h1) = %d", got)
	}
}
