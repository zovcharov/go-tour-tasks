package task1

import "testing"

func TestVertices(t *testing.T) {
	v := Vertices()
	if len(v) != 3 {
		t.Fatalf("len = %d, want 3", len(v))
	}
	if v["origin"] != (Vertex{0, 0}) {
		t.Errorf("origin = %v", v["origin"])
	}
	if v["unitX"] != (Vertex{1, 0}) {
		t.Errorf("unitX = %v", v["unitX"])
	}
	if v["unitY"] != (Vertex{0, 1}) {
		t.Errorf("unitY = %v", v["unitY"])
	}
}
