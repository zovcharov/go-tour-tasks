package task5

import (
	"math"
	"testing"
)

func TestGrades(t *testing.T) {
	g := Grades()
	if len(g["ann"]) != 3 || len(g["bob"]) != 2 || len(g["cat"]) != 1 {
		t.Errorf("Grades = %v", g)
	}
}

func TestAverageGrade(t *testing.T) {
	g := Grades()
	avg, ok := AverageGrade(g, "ann")
	if !ok || math.Abs(avg-14.0/3.0) > 1e-9 {
		t.Errorf("AverageGrade(ann) = (%v, %v)", avg, ok)
	}
	avg, ok = AverageGrade(g, "cat")
	if !ok || avg != 5 {
		t.Errorf("AverageGrade(cat) = (%v, %v)", avg, ok)
	}
	if _, ok := AverageGrade(g, "nobody"); ok {
		t.Error("AverageGrade(nobody) = true")
	}
	if _, ok := AverageGrade(map[string][]int{"x": {}}, "x"); ok {
		t.Error("AverageGrade(пустые оценки) = true")
	}
}

func TestBestStudent(t *testing.T) {
	if got := BestStudent(Grades()); got != "cat" {
		t.Errorf("BestStudent = %q, want cat", got)
	}
	if got := BestStudent(nil); got != "" {
		t.Errorf("BestStudent(nil) = %q, want \"\"", got)
	}
	g := map[string][]int{"a": {1}, "b": {2, 2}, "c": {3}}
	if got := BestStudent(g); got != "c" {
		t.Errorf("BestStudent = %q, want c", got)
	}
}
