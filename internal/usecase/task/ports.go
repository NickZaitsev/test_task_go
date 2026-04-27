package task

import (
	"context"
	"time"

	taskdomain "example.com/taskservice/internal/domain/task"
)

type Repository interface {
	Create(ctx context.Context, task *taskdomain.Task) (*taskdomain.Task, error)
	CreateMany(ctx context.Context, tasks []taskdomain.Task) ([]taskdomain.Task, error)
	GetByID(ctx context.Context, id int64) (*taskdomain.Task, error)
	Update(ctx context.Context, task *taskdomain.Task) (*taskdomain.Task, error)
	Delete(ctx context.Context, id int64) error
	List(ctx context.Context) ([]taskdomain.Task, error)
}

type Usecase interface {
	Create(ctx context.Context, input CreateInput) (*CreateResult, error)
	GetByID(ctx context.Context, id int64) (*taskdomain.Task, error)
	Update(ctx context.Context, id int64, input UpdateInput) (*taskdomain.Task, error)
	Delete(ctx context.Context, id int64) error
	List(ctx context.Context) ([]taskdomain.Task, error)
}

type CreateResult struct {
	Tasks     []taskdomain.Task
	Recurring bool
}

type CreateInput struct {
	Title       string
	Description string
	Status      taskdomain.Status
	DueAt       *time.Time
	Recurrence  *RecurrenceInput
}

type UpdateInput struct {
	Title       string
	Description string
	Status      taskdomain.Status
	DueAt       *time.Time
}

type Frequency string

const (
	FrequencyDay            Frequency = "day"
	FrequencyWeek           Frequency = "week"
	FrequencyMonth          Frequency = "month"
	FrequencyYear           Frequency = "year"
	FrequencySpecificDates  Frequency = "specific_dates"
	FrequencyMonthDayParity Frequency = "month_day_parity"
)

type EndMode string

const (
	EndModeNever      EndMode = "never"
	EndModeOnDate     EndMode = "on_date"
	EndModeAfterCount EndMode = "after_count"
)

type Parity string

const (
	ParityEven Parity = "even"
	ParityOdd  Parity = "odd"
)

type RecurrenceInput struct {
	Frequency Frequency
	Interval  int
	MonthDay  int
	Parity    Parity
	Dates     []time.Time
	Ends      RecurrenceEndInput
}

type RecurrenceEndInput struct {
	Mode  EndMode
	Date  *time.Time
	Count int
}
