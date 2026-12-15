package task4

import "testing"

func TestNewTeam(t *testing.T) {
	team := NewTeam("gophers")
	if team.Name != "gophers" {
		t.Errorf("Name = %q", team.Name)
	}
	if team.Members != nil {
		t.Errorf("Members = %v, want nil", team.Members)
	}
	if len(team.Members) != 0 {
		t.Errorf("len(Members) = %d", len(team.Members))
	}
}

func TestAddMember(t *testing.T) {
	team := NewTeam("t")
	AddMember(&team, "ann")
	AddMember(&team, "bob")
	if len(team.Members) != 2 {
		t.Fatalf("len = %d, want 2", len(team.Members))
	}
	if team.Members[0] != "ann" || team.Members[1] != "bob" {
		t.Errorf("Members = %v", team.Members)
	}
}

func TestMemberCount(t *testing.T) {
	team := NewTeam("t")
	if got := MemberCount(&team); got != 0 {
		t.Errorf("MemberCount пустой = %d", got)
	}
	AddMember(&team, "x")
	if got := MemberCount(&team); got != 1 {
		t.Errorf("MemberCount = %d, want 1", got)
	}
	if got := MemberCount(nil); got != 0 {
		t.Errorf("MemberCount(nil) = %d, want 0", got)
	}
}
