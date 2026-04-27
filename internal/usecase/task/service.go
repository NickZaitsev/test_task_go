package task

import (
	"context"
	"fmt"
	"strings"
	"time"

	taskdomain "example.com/taskservice/internal/domain/task"
)

type Service struct {
	repo Repository
	now  func() time.Time
}

func NewService(repo Repository) *Service {
	return &Service{
		repo: repo,
		now:  func() time.Time { return time.Now().UTC() },
	}
}

func (s *Service) Create(ctx context.Context, input CreateInput) (*CreateResult, error) {
	normalized, err := validateCreateInput(input)
	if err != nil {
		return nil, err
	}

	now := s.now().UTC()
	dueAt := normalized.DueAt
	if dueAt != nil {
		normalizedDueAt := normalizeOccurrenceTime(*dueAt)
		dueAt = &normalizedDueAt
	}

	model := taskdomain.Task{
		Title:       normalized.Title,
		Description: normalized.Description,
		Status:      normalized.Status,
		DueAt:       dueAt,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	if normalized.Recurrence != nil {
		start := now.Add(time.Hour).Truncate(time.Minute).UTC()
		if dueAt != nil {
			start = *dueAt
		}

		dueDates, err := expandRecurrence(start, *normalized.Recurrence)
		if err != nil {
			return nil, err
		}

		seriesID, err := newRecurrenceSeriesID(now)
		if err != nil {
			return nil, err
		}

		models := make([]taskdomain.Task, 0, len(dueDates))
		for _, dueDate := range dueDates {
			item := model
			item.DueAt = &dueDate
			item.RecurrenceSeriesID = &seriesID
			models = append(models, item)
		}

		created, err := s.repo.CreateMany(ctx, models)
		if err != nil {
			return nil, err
		}

		return &CreateResult{Tasks: created, Recurring: true}, nil
	}

	created, err := s.repo.Create(ctx, &model)
	if err != nil {
		return nil, err
	}

	return &CreateResult{Tasks: []taskdomain.Task{*created}}, nil
}

func (s *Service) GetByID(ctx context.Context, id int64) (*taskdomain.Task, error) {
	if id <= 0 {
		return nil, fmt.Errorf("%w: id must be positive", ErrInvalidInput)
	}

	return s.repo.GetByID(ctx, id)
}

func (s *Service) Update(ctx context.Context, id int64, input UpdateInput) (*taskdomain.Task, error) {
	if id <= 0 {
		return nil, fmt.Errorf("%w: id must be positive", ErrInvalidInput)
	}

	normalized, err := validateUpdateInput(input)
	if err != nil {
		return nil, err
	}

	model := &taskdomain.Task{
		ID:          id,
		Title:       normalized.Title,
		Description: normalized.Description,
		Status:      normalized.Status,
		DueAt:       normalized.DueAt,
		UpdatedAt:   s.now(),
	}

	updated, err := s.repo.Update(ctx, model)
	if err != nil {
		return nil, err
	}

	return updated, nil
}

func (s *Service) Delete(ctx context.Context, id int64) error {
	if id <= 0 {
		return fmt.Errorf("%w: id must be positive", ErrInvalidInput)
	}

	return s.repo.Delete(ctx, id)
}

func (s *Service) List(ctx context.Context) ([]taskdomain.Task, error) {
	return s.repo.List(ctx)
}

func validateCreateInput(input CreateInput) (CreateInput, error) {
	input.Title = strings.TrimSpace(input.Title)
	input.Description = strings.TrimSpace(input.Description)

	if input.Title == "" {
		return CreateInput{}, fmt.Errorf("%w: title is required", ErrInvalidInput)
	}

	if input.Status == "" {
		input.Status = taskdomain.StatusNew
	}

	if !input.Status.Valid() {
		return CreateInput{}, fmt.Errorf("%w: invalid status", ErrInvalidInput)
	}

	return input, nil
}

func validateUpdateInput(input UpdateInput) (UpdateInput, error) {
	input.Title = strings.TrimSpace(input.Title)
	input.Description = strings.TrimSpace(input.Description)

	if input.Title == "" {
		return UpdateInput{}, fmt.Errorf("%w: title is required", ErrInvalidInput)
	}

	if !input.Status.Valid() {
		return UpdateInput{}, fmt.Errorf("%w: invalid status", ErrInvalidInput)
	}

	if input.DueAt != nil {
		normalizedDueAt := normalizeOccurrenceTime(*input.DueAt)
		input.DueAt = &normalizedDueAt
	}

	return input, nil
}
