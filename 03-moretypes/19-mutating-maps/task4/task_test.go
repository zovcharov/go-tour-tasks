package task4

import "testing"

func TestPoll(t *testing.T) {
	p := NewPoll()
	Vote(p, "alice")
	Vote(p, "bob")
	Vote(p, "alice")

	if p["alice"] != 2 || p["bob"] != 1 {
		t.Errorf("poll = %v", p)
	}
	name, votes := Winner(p)
	if name != "alice" || votes != 2 {
		t.Errorf("Winner = (%q, %d)", name, votes)
	}
	if Candidates(p) != 2 {
		t.Errorf("Candidates = %d", Candidates(p))
	}
}

func TestUnvote(t *testing.T) {
	p := NewPoll()
	Vote(p, "a")
	Vote(p, "a")
	if !Unvote(p, "a") || p["a"] != 1 {
		t.Errorf("после Unvote: %d", p["a"])
	}
	if !Unvote(p, "a") || p["a"] != 0 {
		t.Errorf("после второго Unvote: %d", p["a"])
	}
	if Unvote(p, "a") {
		t.Error("Unvote при нуле = true")
	}
	if p["a"] != 0 {
		t.Errorf("ушло в минус: %d", p["a"])
	}
	if Unvote(p, "ghost") {
		t.Error("Unvote(несуществующий) = true")
	}
}

func TestWinnerEmpty(t *testing.T) {
	name, votes := Winner(NewPoll())
	if name != "" || votes != 0 {
		t.Errorf("Winner(пустая) = (%q, %d)", name, votes)
	}
	name, votes = Winner(nil)
	if name != "" || votes != 0 {
		t.Errorf("Winner(nil) = (%q, %d)", name, votes)
	}
}

func TestCandidates(t *testing.T) {
	p := NewPoll()
	if Candidates(p) != 0 {
		t.Error("Candidates пустой != 0")
	}
	Vote(p, "a")
	Vote(p, "b")
	Unvote(p, "b") // b вернулся к 0
	if Candidates(p) != 1 {
		t.Errorf("Candidates = %d, want 1", Candidates(p))
	}
}
