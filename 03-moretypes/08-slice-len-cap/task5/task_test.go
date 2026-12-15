package task5

import "testing"

func TestGrowthSteps(t *testing.T) {
	cases := []struct {
		startCap, appends int
		want              int
	}{
		{-1, 5, -1},
		{5, -1, -1},
		{10, 0, 0},  // ничего не добавляем
		{10, 5, 0},  // ёмкости хватает
		{10, 10, 0}, // ровно до края
		{0, 1, 1},   // первая аллокация
	}
	for _, c := range cases {
		if got := GrowthSteps(c.startCap, c.appends); got != c.want {
			t.Errorf("GrowthSteps(%d, %d) = %d, want %d",
				c.startCap, c.appends, got, c.want)
		}
	}
}

func TestGrowthStepsPositive(t *testing.T) {
	// при нехватке ёмкости рост должен быть
	if got := GrowthSteps(1, 10); got < 1 {
		t.Errorf("GrowthSteps(1, 10) = %d, ожидался рост", got)
	}
	if got := GrowthSteps(0, 100); got < 3 {
		t.Errorf("GrowthSteps(0, 100) = %d, ожидалось несколько ростов", got)
	}
}
