package schedule

import (
	"context"
	"time"

	scheduledomain "example.com/taskservice/internal/domain/schedule"
	taskdomain "example.com/taskservice/internal/domain/task"
)

type ScheduleRepository interface {
	Create(ctx context.Context, sch *scheduledomain.Schedule) (*scheduledomain.Schedule, error)
	Update(ctx context.Context, sch *scheduledomain.Schedule) (*scheduledomain.Schedule, error)
	Delete(ctx context.Context, id int64) error
	List(ctx context.Context) ([]scheduledomain.Schedule, error)
	GetByID(ctx context.Context, id int64) (*scheduledomain.Schedule, error)
	SetLastGeneratedAt(ctx context.Context, id int64, at time.Time) error
}

type TaskWriter interface {
	CreateWithSchedule(
		ctx context.Context,
		task *taskdomain.Task,
		scheduleID int64,
		plannedForDate time.Time,
	) (*taskdomain.Task, error)
	ExistsForScheduleAndDate(ctx context.Context, scheduleID int64, plannedForDate time.Time) (bool, error)
}

type Usecase interface {
	CreateSchedule(ctx context.Context, input CreateScheduleInput) (*scheduledomain.Schedule, error)
	GetSchedule(ctx context.Context, id int64) (*scheduledomain.Schedule, error)
	UpdateSchedule(ctx context.Context, id int64, input UpdateScheduleInput) (*scheduledomain.Schedule, error)
	DeleteSchedule(ctx context.Context, id int64) error
	ListSchedules(ctx context.Context) ([]scheduledomain.Schedule, error)
	GenerateTasksForDate(ctx context.Context, date time.Time) ([]taskdomain.Task, error)
}

type CreateScheduleInput struct {
	Title          string
	Description    string
	Status         taskdomain.Status
	ScheduleType   scheduledomain.Type
	EveryNDays     *int
	DayOfMonth     *int
	IsActive       bool
	StartDate      time.Time
	EndDate        *time.Time
	SpecificDates  []time.Time
}

type UpdateScheduleInput struct {
	Title          string
	Description    string
	Status         taskdomain.Status
	ScheduleType   scheduledomain.Type
	EveryNDays     *int
	DayOfMonth     *int
	IsActive       bool
	StartDate      time.Time
	EndDate        *time.Time
	SpecificDates  []time.Time
}
