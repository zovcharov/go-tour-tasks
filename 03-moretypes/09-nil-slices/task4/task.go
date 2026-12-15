package task4

// Team — команда с участниками.
type Team struct {
	Name    string
	Members []string
}

// NewTeam создаёт команду; Members остаётся nil.
func NewTeam(name string) Team {
	// TODO
	return Team{}
}

// AddMember добавляет участника.
func AddMember(t *Team, name string) {
	// TODO
}

// MemberCount возвращает число участников.
func MemberCount(t *Team) int {
	// TODO
	return -1
}
