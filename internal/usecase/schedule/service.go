package schedule

import (
	"context"
	"fmt"
	"strings"
	"time"

	scheduledomain "example.com/taskservice/internal/domain/schedule"
	taskdomain "example.com/taskservice/internal/domain/task"
)

type Service struct {
	schedules ScheduleRepository
	tasks     TaskWriter
	now       func() time.Time
}

func NewService(schedules ScheduleRepository, tasks TaskWriter) *Service {
	return &Service{
		schedules: schedules,
		tasks:     tasks,
		now:       func() time.Time { return time.Now().UTC() },
	}
}

func (s *Service) CreateSchedule(ctx context.Context, input CreateScheduleInput) (*scheduledomain.Schedule, error) {
	if err := validateCreateSchedule(input); err != nil {
		return nil, err
	}

	now := s.now()
	sch := &scheduledomain.Schedule{
		Title:         strings.TrimSpace(input.Title),
		Description:   strings.TrimSpace(input.Description),
		Status:        string(input.Status),
		ScheduleType:  input.ScheduleType,
		EveryNDays:    input.EveryNDays,
		DayOfMonth:    input.DayOfMonth,
		IsActive:      input.IsActive,
		StartDate:     normalizeDate(input.StartDate),
		EndDate:       normalizeEndDate(input.EndDate),
		SpecificDates: normalizeDates(input.SpecificDates),
		CreatedAt:     now,
		UpdatedAt:     now,
	}

	return s.schedules.Create(ctx, sch)
}

func (s *Service) GetSchedule(ctx context.Context, id int64) (*scheduledomain.Schedule, error) {
	if id <= 0 {
		return nil, fmt.Errorf("%w: id must be positive", ErrInvalidInput)
	}

	return s.schedules.GetByID(ctx, id)
}

func (s *Service) UpdateSchedule(ctx context.Context, id int64, input UpdateScheduleInput) (*scheduledomain.Schedule, error) {
	if id <= 0 {
		return nil, fmt.Errorf("%w: id must be positive", ErrInvalidInput)
	}

	if err := validateUpdateSchedule(input); err != nil {
		return nil, err
	}

	existing, err := s.schedules.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	now := s.now()
	sch := &scheduledomain.Schedule{
		ID:              id,
		Title:           strings.TrimSpace(input.Title),
		Description:     strings.TrimSpace(input.Description),
		Status:          string(input.Status),
		ScheduleType:    input.ScheduleType,
		EveryNDays:      input.EveryNDays,
		DayOfMonth:      input.DayOfMonth,
		IsActive:        input.IsActive,
		StartDate:       normalizeDate(input.StartDate),
		EndDate:         normalizeEndDate(input.EndDate),
		SpecificDates:   normalizeDates(input.SpecificDates),
		LastGeneratedAt: existing.LastGeneratedAt,
		CreatedAt:       existing.CreatedAt,
		UpdatedAt:       now,
	}

	return s.schedules.Update(ctx, sch)
}

func (s *Service) DeleteSchedule(ctx context.Context, id int64) error {
	if id <= 0 {
		return fmt.Errorf("%w: id must be positive", ErrInvalidInput)
	}

	return s.schedules.Delete(ctx, id)
}

func (s *Service) ListSchedules(ctx context.Context) ([]scheduledomain.Schedule, error) {
	return s.schedules.List(ctx)
}

func (s *Service) GenerateTasksForDate(ctx context.Context, date time.Time) ([]taskdomain.Task, error) {
	d := normalizeDate(date)

	rules, err := s.schedules.List(ctx)
	if err != nil {
		return nil, err
	}

	out := make([]taskdomain.Task, 0)
	now := s.now()

	for i := range rules {
		sch := &rules[i]
		if !sch.IsActive {
			continue
		}

		if !scheduleMatches(sch, d) {
			continue
		}

		st := taskdomain.Status(sch.Status)
		if !st.Valid() {
			continue
		}

		exists, err := s.tasks.ExistsForScheduleAndDate(ctx, sch.ID, d)
		if err != nil {
			return nil, err
		}

		if exists {
			continue
		}

		task := &taskdomain.Task{
			Title:       sch.Title,
			Description: sch.Description,
			Status:      st,
			CreatedAt:   now,
			UpdatedAt:   now,
		}

		created, err := s.tasks.CreateWithSchedule(ctx, task, sch.ID, d)
		if err != nil {
			return nil, err
		}

		if err := s.schedules.SetLastGeneratedAt(ctx, sch.ID, now); err != nil {
			return nil, err
		}

		out = append(out, *created)
	}

	return out, nil
}

func scheduleMatches(sch *scheduledomain.Schedule, d time.Time) bool {
	if !sch.StartDate.IsZero() {
		sd := normalizeDate(sch.StartDate)
		if d.Before(sd) {
			return false
		}
	}

	if sch.EndDate != nil {
		ed := normalizeDate(*sch.EndDate)
		if d.After(ed) {
			return false
		}
	}

	switch sch.ScheduleType {
	case scheduledomain.TypeDaily:
		if sch.EveryNDays == nil || *sch.EveryNDays < 1 {
			return false
		}

		start := normalizeDate(sch.StartDate)
		days := int(d.Sub(start).Hours() / 24)
		if days < 0 {
			return false
		}

		return days%*sch.EveryNDays == 0
	case scheduledomain.TypeMonthly:
		if sch.DayOfMonth == nil {
			return false
		}

		return d.Day() == *sch.DayOfMonth
	case scheduledomain.TypeSpecificDates:
		return containsDate(sch.SpecificDates, d)
	case scheduledomain.TypeEvenDays:
		return d.Day()%2 == 0
	case scheduledomain.TypeOddDays:
		return d.Day()%2 == 1
	default:
		return false
	}
}

func containsDate(dates []time.Time, d time.Time) bool {
	nd := normalizeDate(d)
	for _, x := range dates {
		if normalizeDate(x).Equal(nd) {
			return true
		}
	}

	return false
}

func normalizeDate(t time.Time) time.Time {
	y, m, d := t.In(time.UTC).Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

func normalizeEndDate(v *time.Time) *time.Time {
	if v == nil {
		return nil
	}

	t := normalizeDate(*v)
	return &t
}

func normalizeDates(dates []time.Time) []time.Time {
	if len(dates) == 0 {
		return nil
	}

	out := make([]time.Time, 0, len(dates))
	for _, d := range dates {
		out = append(out, normalizeDate(d))
	}

	return out
}

func validateCreateSchedule(input CreateScheduleInput) error {
	input.Title = strings.TrimSpace(input.Title)
	if input.Title == "" {
		return fmt.Errorf("%w: title is required", ErrInvalidInput)
	}

	if !input.Status.Valid() {
		return fmt.Errorf("%w: invalid status", ErrInvalidInput)
	}

	if !input.ScheduleType.Valid() {
		return fmt.Errorf("%w: invalid schedule_type", ErrInvalidInput)
	}

	if input.EndDate != nil {
		es := normalizeDate(input.StartDate)
		ee := normalizeDate(*input.EndDate)
		if ee.Before(es) {
			return fmt.Errorf("%w: end_date must be on or after start_date", ErrInvalidInput)
		}
	}

	return validateScheduleFields(input.ScheduleType, input.EveryNDays, input.DayOfMonth, input.SpecificDates)
}

func validateUpdateSchedule(input UpdateScheduleInput) error {
	input.Title = strings.TrimSpace(input.Title)
	if input.Title == "" {
		return fmt.Errorf("%w: title is required", ErrInvalidInput)
	}

	if !input.Status.Valid() {
		return fmt.Errorf("%w: invalid status", ErrInvalidInput)
	}

	if !input.ScheduleType.Valid() {
		return fmt.Errorf("%w: invalid schedule_type", ErrInvalidInput)
	}

	if input.EndDate != nil {
		es := normalizeDate(input.StartDate)
		ee := normalizeDate(*input.EndDate)
		if ee.Before(es) {
			return fmt.Errorf("%w: end_date must be on or after start_date", ErrInvalidInput)
		}
	}

	return validateScheduleFields(input.ScheduleType, input.EveryNDays, input.DayOfMonth, input.SpecificDates)
}

func validateScheduleFields(
	t scheduledomain.Type,
	everyN *int,
	dayOfMonth *int,
	specific []time.Time,
) error {
	switch t {
	case scheduledomain.TypeDaily:
		if everyN == nil || *everyN < 1 {
			return fmt.Errorf("%w: every_n_days is required for daily", ErrInvalidInput)
		}
	case scheduledomain.TypeMonthly:
		if dayOfMonth == nil || *dayOfMonth < 1 || *dayOfMonth > 30 {
			return fmt.Errorf("%w: day_of_month must be 1..30 for monthly", ErrInvalidInput)
		}
	case scheduledomain.TypeSpecificDates:
		if len(specific) == 0 {
			return fmt.Errorf("%w: specific_dates is required for specific_dates schedule", ErrInvalidInput)
		}
	case scheduledomain.TypeEvenDays, scheduledomain.TypeOddDays:
		return nil
	default:
		return fmt.Errorf("%w: invalid schedule_type", ErrInvalidInput)
	}

	return nil
}
