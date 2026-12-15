package task5

// Status — статус сервиса.
type Status int

const (
	StatusOK Status = iota
	StatusDegraded
	StatusDown
)

// String возвращает текстовый статус.
func (s Status) String() string {
	// TODO
	return ""
}

// Service — сервис.
type Service struct {
	Name   string
	Status Status
}

// String возвращает "[OK] api".
func (s Service) String() string {
	// TODO
	return ""
}

// Dashboard — панель мониторинга.
type Dashboard struct {
	Title    string
	Services []Service
}

// String возвращает многострочное представление.
func (d Dashboard) String() string {
	// TODO
	return ""
}
