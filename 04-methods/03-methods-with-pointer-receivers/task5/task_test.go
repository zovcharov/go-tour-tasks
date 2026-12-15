package task5

import "testing"

func TestBuild(t *testing.T) {
	cases := []struct {
		name string
		q    *Query
		want string
	}{
		{
			"полный",
			NewQuery().Select("id", "name").Where("age > 18").Limit(5),
			"SELECT id, name WHERE age > 18 LIMIT 5",
		},
		{
			"только поля",
			NewQuery().Select("id"),
			"SELECT id",
		},
		{
			"без лимита",
			NewQuery().Select("a", "b").Where("x = 1"),
			"SELECT a, b WHERE x = 1",
		},
		{
			"без where",
			NewQuery().Select("id").Limit(10),
			"SELECT id LIMIT 10",
		},
	}
	for _, c := range cases {
		if got := c.q.Build(); got != c.want {
			t.Errorf("%s: Build() = %q, want %q", c.name, got, c.want)
		}
	}
}

func TestChainingReturnsSame(t *testing.T) {
	q := NewQuery()
	q2 := q.Select("a").Where("x").Limit(1)
	if q != q2 {
		t.Error("методы цепочки должны возвращать тот же объект")
	}
}

func TestMultipleWhere(t *testing.T) {
	q := NewQuery().Select("id").Where("a = 1").Where("b = 2")
	want := "SELECT id WHERE a = 1 AND b = 2"
	if got := q.Build(); got != want {
		t.Errorf("Build() = %q, want %q", got, want)
	}
}
