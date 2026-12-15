package task3

// Meeting — встреча в календаре.
type Meeting struct {
	Title      string
	StartHour  int
	DurationMin int
}

// Schedule возвращает расписание недели.
func Schedule() map[string][]Meeting {
	// TODO: литерал map[string][]Meeting
	return nil
}

// MeetingsOn возвращает встречи дня.
func MeetingsOn(day string) []Meeting {
	// TODO
	return nil
}

// BusyDays возвращает отсортированные дни со встречами.
func BusyDays() []string {
	// TODO: sort.Strings
	return nil
}
