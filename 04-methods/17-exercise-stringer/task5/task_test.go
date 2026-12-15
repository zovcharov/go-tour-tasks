package task5

import "testing"

func TestPointString(t *testing.T) {
	if got := (Point{3, 4}).String(); got != "(3, 4)" {
		t.Errorf("Point.String = %q", got)
	}
	if got := (Point{-1, 0}).String(); got != "(-1, 0)" {
		t.Errorf("Point.String = %q", got)
	}
}

func TestSegmentString(t *testing.T) {
	s := Segment{Point{0, 0}, Point{3, 4}}
	if got := s.String(); got != "(0, 0)-(3, 4)" {
		t.Errorf("Segment.String = %q", got)
	}
}

func TestTriangleString(t *testing.T) {
	tr := Triangle{Point{0, 0}, Point{3, 0}, Point{0, 4}}
	if got := tr.String(); got != "(0, 0)-(3, 0)-(0, 4)" {
		t.Errorf("Triangle.String = %q", got)
	}
}

func TestPolygonString(t *testing.T) {
	p := Polygon{[]Point{{0, 0}, {1, 0}, {1, 1}}}
	if got := p.String(); got != "(0, 0)-(1, 0)-(1, 1)" {
		t.Errorf("Polygon.String = %q", got)
	}
	if got := (Polygon{}).String(); got != "()" {
		t.Errorf("пустой Polygon = %q", got)
	}
	if got := (Polygon{[]Point{{5, 5}}}).String(); got != "(5, 5)" {
		t.Errorf("одна вершина = %q", got)
	}
}
