package handlers

import (
	"time"

	taskdomain "example.com/taskservice/internal/domain/task"
)

type createTaskDTO struct {
	Title       string             `json:"title"`
	Description string             `json:"description"`
	Status      taskdomain.Status  `json:"status"`
	DueAt       *time.Time         `json:"due_at"`
	Recurrence  *taskRecurrenceDTO `json:"recurrence"`
}

type updateTaskDTO struct {
	Title       string            `json:"title"`
	Description string            `json:"description"`
	Status      taskdomain.Status `json:"status"`
	DueAt       *time.Time        `json:"due_at"`
}

type taskDTO struct {
	ID                 int64             `json:"id"`
	Title              string            `json:"title"`
	Description        string            `json:"description"`
	Status             taskdomain.Status `json:"status"`
	DueAt              *time.Time        `json:"due_at"`
	RecurrenceSeriesID *string           `json:"recurrence_series_id"`
	CreatedAt          time.Time         `json:"created_at"`
	UpdatedAt          time.Time         `json:"updated_at"`
}

func newTaskDTO(task *taskdomain.Task) taskDTO {
	return taskDTO{
		ID:                 task.ID,
		Title:              task.Title,
		Description:        task.Description,
		Status:             task.Status,
		DueAt:              task.DueAt,
		RecurrenceSeriesID: task.RecurrenceSeriesID,
		CreatedAt:          task.CreatedAt,
		UpdatedAt:          task.UpdatedAt,
	}
}

type createTasksDTO struct {
	Items []taskDTO `json:"items"`
	Count int       `json:"count"`
}

type taskRecurrenceDTO struct {
	Frequency string               `json:"frequency"`
	Interval  int                  `json:"interval"`
	MonthDay  int                  `json:"month_day"`
	Parity    string               `json:"parity"`
	Dates     []time.Time          `json:"dates"`
	Ends      taskRecurrenceEndDTO `json:"ends"`
}

type taskRecurrenceEndDTO struct {
	Mode  string     `json:"mode"`
	Date  *time.Time `json:"date"`
	Count int        `json:"count"`
}
