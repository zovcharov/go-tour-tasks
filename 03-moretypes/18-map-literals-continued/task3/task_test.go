package task3

import (
	"reflect"
	"sort"
	"testing"
)

func TestSchedule(t *testing.T) {
	s := Schedule()
	if len(s) != 3 {
		t.Fatalf("len = %d, want 3", len(s))
	}
	mon := s["mon"]
	if len(mon) != 2 || mon[0].Title != "Standup" || mon[0].StartHour != 10 || mon[0].DurationMin != 15 {
		t.Errorf("mon = %+v", mon)
	}
	if mon[1].Title != "Review" || mon[1].StartHour != 16 || mon[1].DurationMin != 60 {
		t.Errorf("mon[1] = %+v", mon[1])
	}
	if len(s["wed"]) != 1 || len(s["fri"]) != 1 {
		t.Errorf("wed/fri = %+v", s)
	}
}

func TestMeetingsOn(t *testing.T) {
	wed := MeetingsOn("wed")
	if len(wed) != 1 || wed[0].Title != "1:1" {
		t.Errorf("wed = %+v", wed)
	}
	if got := MeetingsOn("tue"); got != nil {
		t.Errorf("tue = %v, want nil", got)
	}
}

func TestBusyDays(t *testing.T) {
	got := BusyDays()
	sort.Strings(got)
	want := []string{"fri", "mon", "wed"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("BusyDays = %v, want %v", got, want)
	}
}
