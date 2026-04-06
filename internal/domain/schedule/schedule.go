package schedule

import "time"

type Type string

const (
	TypeDaily          Type = "daily"
	TypeMonthly        Type = "monthly"
	TypeSpecificDates  Type = "specific_dates"
	TypeEvenDays       Type = "even_days"
	TypeOddDays        Type = "odd_days"
)

func (t Type) Valid() bool {
	switch t {
	case TypeDaily, TypeMonthly, TypeSpecificDates, TypeEvenDays, TypeOddDays:
		return true
	default:
		return false
	}
}

type Schedule struct {
	ID              int64
	Title           string
	Description     string
	Status          string
	ScheduleType    Type
	EveryNDays      *int
	DayOfMonth      *int
	IsActive        bool
	StartDate       time.Time
	EndDate         *time.Time
	LastGeneratedAt *time.Time
	CreatedAt       time.Time
	UpdatedAt       time.Time
	SpecificDates   []time.Time
}
