package task

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"sort"
	"time"
)

const maxGeneratedOccurrences = 366

func expandRecurrence(start time.Time, recurrence RecurrenceInput) ([]time.Time, error) {
	start = normalizeOccurrenceTime(start)
	recurrence = normalizeRecurrenceInput(recurrence)

	if recurrence.Frequency == "" {
		return nil, fmt.Errorf("%w: recurrence frequency is required", ErrInvalidInput)
	}

	switch recurrence.Frequency {
	case FrequencyDay, FrequencyWeek, FrequencyMonth, FrequencyYear:
		return expandIntervalRecurrence(start, recurrence)
	case FrequencySpecificDates:
		return expandSpecificDates(recurrence)
	case FrequencyMonthDayParity:
		return expandMonthDayParity(start, recurrence)
	default:
		return nil, fmt.Errorf("%w: unsupported recurrence frequency", ErrInvalidInput)
	}
}

func normalizeRecurrenceInput(recurrence RecurrenceInput) RecurrenceInput {
	if recurrence.Interval == 0 {
		recurrence.Interval = 1
	}
	if recurrence.Ends.Mode == "" {
		recurrence.Ends.Mode = EndModeAfterCount
		recurrence.Ends.Count = 10
	}
	return recurrence
}

func expandIntervalRecurrence(start time.Time, recurrence RecurrenceInput) ([]time.Time, error) {
	if recurrence.Interval <= 0 {
		return nil, fmt.Errorf("%w: recurrence interval must be positive", ErrInvalidInput)
	}
	if recurrence.MonthDay < 0 || recurrence.MonthDay > 30 {
		return nil, fmt.Errorf("%w: month_day must be between 1 and 30", ErrInvalidInput)
	}
	if recurrence.Frequency == FrequencyMonth && recurrence.MonthDay == 0 && start.Day() > 30 {
		return nil, fmt.Errorf("%w: monthly recurrence day must be between 1 and 30", ErrInvalidInput)
	}

	limit, err := occurrenceLimit(start, recurrence.Ends)
	if err != nil {
		return nil, err
	}

	dates := make([]time.Time, 0, limit.count)
	current := start
	if recurrence.Frequency == FrequencyMonth && recurrence.MonthDay > 0 {
		current = firstMonthlyDateOnOrAfter(start, recurrence.MonthDay)
	}
	for len(dates) < limit.count {
		if limit.until != nil && current.After(*limit.until) {
			break
		}

		if recurrence.Frequency != FrequencyMonth || recurrence.MonthDay == 0 || current.Day() == recurrence.MonthDay {
			dates = append(dates, current)
		}

		current, err = nextIntervalDate(current, recurrence)
		if err != nil {
			return nil, err
		}
	}

	if len(dates) == 0 {
		return nil, fmt.Errorf("%w: recurrence does not produce any tasks", ErrInvalidInput)
	}

	return dates, nil
}

func expandSpecificDates(recurrence RecurrenceInput) ([]time.Time, error) {
	if len(recurrence.Dates) == 0 {
		return nil, fmt.Errorf("%w: specific_dates recurrence requires dates", ErrInvalidInput)
	}
	if len(recurrence.Dates) > maxGeneratedOccurrences {
		return nil, fmt.Errorf("%w: recurrence produces too many tasks", ErrInvalidInput)
	}

	seen := make(map[string]struct{}, len(recurrence.Dates))
	dates := make([]time.Time, 0, len(recurrence.Dates))
	for _, date := range recurrence.Dates {
		normalized := normalizeOccurrenceTime(date)
		key := normalized.Format(time.RFC3339)
		if _, ok := seen[key]; ok {
			return nil, fmt.Errorf("%w: specific_dates recurrence contains duplicate dates", ErrInvalidInput)
		}
		seen[key] = struct{}{}
		dates = append(dates, normalized)
	}

	sort.Slice(dates, func(i, j int) bool {
		return dates[i].Before(dates[j])
	})

	return dates, nil
}

func expandMonthDayParity(start time.Time, recurrence RecurrenceInput) ([]time.Time, error) {
	if recurrence.Parity != ParityEven && recurrence.Parity != ParityOdd {
		return nil, fmt.Errorf("%w: parity must be even or odd", ErrInvalidInput)
	}

	limit, err := occurrenceLimit(start, recurrence.Ends)
	if err != nil {
		return nil, err
	}

	dates := make([]time.Time, 0, limit.count)
	current := start
	for len(dates) < limit.count {
		if limit.until != nil && current.After(*limit.until) {
			break
		}

		isEven := current.Day()%2 == 0
		if (recurrence.Parity == ParityEven && isEven) || (recurrence.Parity == ParityOdd && !isEven) {
			dates = append(dates, current)
		}

		current = current.AddDate(0, 0, 1)
	}

	if len(dates) == 0 {
		return nil, fmt.Errorf("%w: recurrence does not produce any tasks", ErrInvalidInput)
	}

	return dates, nil
}

type recurrenceLimit struct {
	count int
	until *time.Time
}

func occurrenceLimit(start time.Time, ends RecurrenceEndInput) (recurrenceLimit, error) {
	switch ends.Mode {
	case EndModeNever:
		return recurrenceLimit{count: maxGeneratedOccurrences}, nil
	case EndModeAfterCount:
		if ends.Count <= 0 {
			return recurrenceLimit{}, fmt.Errorf("%w: recurrence count must be positive", ErrInvalidInput)
		}
		if ends.Count > maxGeneratedOccurrences {
			return recurrenceLimit{}, fmt.Errorf("%w: recurrence count is too large", ErrInvalidInput)
		}
		return recurrenceLimit{count: ends.Count}, nil
	case EndModeOnDate:
		if ends.Date == nil {
			return recurrenceLimit{}, fmt.Errorf("%w: recurrence end date is required", ErrInvalidInput)
		}
		until := normalizeOccurrenceTime(*ends.Date)
		if until.Before(start) {
			return recurrenceLimit{}, fmt.Errorf("%w: recurrence end date must not be before start date", ErrInvalidInput)
		}
		return recurrenceLimit{count: maxGeneratedOccurrences, until: &until}, nil
	default:
		return recurrenceLimit{}, fmt.Errorf("%w: unsupported recurrence end mode", ErrInvalidInput)
	}
}

func nextIntervalDate(current time.Time, recurrence RecurrenceInput) (time.Time, error) {
	switch recurrence.Frequency {
	case FrequencyDay:
		return current.AddDate(0, 0, recurrence.Interval), nil
	case FrequencyWeek:
		return current.AddDate(0, 0, recurrence.Interval*7), nil
	case FrequencyMonth:
		day := recurrence.MonthDay
		if day == 0 {
			day = current.Day()
		}
		return nextMonthlyDate(current, recurrence.Interval, day), nil
	case FrequencyYear:
		return current.AddDate(recurrence.Interval, 0, 0), nil
	default:
		return time.Time{}, fmt.Errorf("%w: unsupported recurrence frequency", ErrInvalidInput)
	}
}

func nextMonthlyDate(current time.Time, interval int, day int) time.Time {
	year, month, _ := current.Date()
	hour, min, sec := current.Clock()
	nsec := current.Nanosecond()
	location := current.Location()

	for offset := interval; ; offset += interval {
		candidateMonth := month + time.Month(offset)
		firstOfMonth := time.Date(year, candidateMonth, 1, hour, min, sec, nsec, location)
		lastDay := time.Date(firstOfMonth.Year(), firstOfMonth.Month()+1, 0, hour, min, sec, nsec, location).Day()
		if day <= lastDay {
			return time.Date(firstOfMonth.Year(), firstOfMonth.Month(), day, hour, min, sec, nsec, location)
		}
	}
}

func firstMonthlyDateOnOrAfter(start time.Time, day int) time.Time {
	year, month, _ := start.Date()
	hour, min, sec := start.Clock()
	nsec := start.Nanosecond()
	location := start.Location()

	for offset := 0; ; offset++ {
		firstOfMonth := time.Date(year, month+time.Month(offset), 1, hour, min, sec, nsec, location)
		lastDay := time.Date(firstOfMonth.Year(), firstOfMonth.Month()+1, 0, hour, min, sec, nsec, location).Day()
		if day > lastDay {
			continue
		}

		candidate := time.Date(firstOfMonth.Year(), firstOfMonth.Month(), day, hour, min, sec, nsec, location)
		if !candidate.Before(start) {
			return candidate
		}
	}
}

func normalizeOccurrenceTime(value time.Time) time.Time {
	return value.UTC().Truncate(time.Second)
}

func newRecurrenceSeriesID(now time.Time) (string, error) {
	random := make([]byte, 8)
	if _, err := rand.Read(random); err != nil {
		return "", err
	}

	return fmt.Sprintf("rec_%d_%s", now.UnixNano(), hex.EncodeToString(random)), nil
}
