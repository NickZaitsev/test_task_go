package task

import (
	"errors"
	"testing"
	"time"
)

func TestExpandRecurrenceDailyEverySecondDay(t *testing.T) {
	start := mustParseTime(t, "2026-05-01T09:00:00+03:00")

	got, err := expandRecurrence(start, RecurrenceInput{
		Frequency: FrequencyDay,
		Interval:  2,
		Ends: RecurrenceEndInput{
			Mode:  EndModeAfterCount,
			Count: 3,
		},
	})
	if err != nil {
		t.Fatalf("expandRecurrence returned error: %v", err)
	}

	assertTimes(t, got, []string{
		"2026-05-01T06:00:00Z",
		"2026-05-03T06:00:00Z",
		"2026-05-05T06:00:00Z",
	})
}

func TestExpandRecurrenceWeekly(t *testing.T) {
	start := mustParseTime(t, "2026-05-01T09:00:00Z")

	got, err := expandRecurrence(start, RecurrenceInput{
		Frequency: FrequencyWeek,
		Interval:  1,
		Ends: RecurrenceEndInput{
			Mode:  EndModeAfterCount,
			Count: 3,
		},
	})
	if err != nil {
		t.Fatalf("expandRecurrence returned error: %v", err)
	}

	assertTimes(t, got, []string{
		"2026-05-01T09:00:00Z",
		"2026-05-08T09:00:00Z",
		"2026-05-15T09:00:00Z",
	})
}

func TestExpandRecurrenceMonthlySkipsImpossibleDay(t *testing.T) {
	start := mustParseTime(t, "2026-01-29T09:00:00Z")

	got, err := expandRecurrence(start, RecurrenceInput{
		Frequency: FrequencyMonth,
		Interval:  1,
		MonthDay:  30,
		Ends: RecurrenceEndInput{
			Mode:  EndModeAfterCount,
			Count: 3,
		},
	})
	if err != nil {
		t.Fatalf("expandRecurrence returned error: %v", err)
	}

	assertTimes(t, got, []string{
		"2026-01-30T09:00:00Z",
		"2026-03-30T09:00:00Z",
		"2026-04-30T09:00:00Z",
	})
}

func TestExpandRecurrenceSpecificDatesSortsDates(t *testing.T) {
	got, err := expandRecurrence(time.Time{}, RecurrenceInput{
		Frequency: FrequencySpecificDates,
		Dates: []time.Time{
			mustParseTime(t, "2026-05-10T09:00:00Z"),
			mustParseTime(t, "2026-05-01T09:00:00Z"),
		},
	})
	if err != nil {
		t.Fatalf("expandRecurrence returned error: %v", err)
	}

	assertTimes(t, got, []string{
		"2026-05-01T09:00:00Z",
		"2026-05-10T09:00:00Z",
	})
}

func TestExpandRecurrenceSpecificDatesRejectsDuplicates(t *testing.T) {
	date := mustParseTime(t, "2026-05-10T09:00:00Z")

	_, err := expandRecurrence(time.Time{}, RecurrenceInput{
		Frequency: FrequencySpecificDates,
		Dates:     []time.Time{date, date},
	})
	if !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("expected ErrInvalidInput, got %v", err)
	}
}

func TestExpandRecurrenceMonthDayParity(t *testing.T) {
	start := mustParseTime(t, "2026-05-01T09:00:00Z")

	got, err := expandRecurrence(start, RecurrenceInput{
		Frequency: FrequencyMonthDayParity,
		Parity:    ParityEven,
		Ends: RecurrenceEndInput{
			Mode:  EndModeAfterCount,
			Count: 3,
		},
	})
	if err != nil {
		t.Fatalf("expandRecurrence returned error: %v", err)
	}

	assertTimes(t, got, []string{
		"2026-05-02T09:00:00Z",
		"2026-05-04T09:00:00Z",
		"2026-05-06T09:00:00Z",
	})
}

func TestExpandRecurrenceYearly(t *testing.T) {
	start := mustParseTime(t, "2026-05-01T09:00:00Z")

	got, err := expandRecurrence(start, RecurrenceInput{
		Frequency: FrequencyYear,
		Interval:  1,
		Ends: RecurrenceEndInput{
			Mode:  EndModeAfterCount,
			Count: 2,
		},
	})
	if err != nil {
		t.Fatalf("expandRecurrence returned error: %v", err)
	}

	assertTimes(t, got, []string{
		"2026-05-01T09:00:00Z",
		"2027-05-01T09:00:00Z",
	})
}

func TestExpandRecurrenceRejectsInvalidCount(t *testing.T) {
	_, err := expandRecurrence(mustParseTime(t, "2026-05-01T09:00:00Z"), RecurrenceInput{
		Frequency: FrequencyDay,
		Ends: RecurrenceEndInput{
			Mode:  EndModeAfterCount,
			Count: 0,
		},
	})
	if !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("expected ErrInvalidInput, got %v", err)
	}
}

func mustParseTime(t *testing.T, value string) time.Time {
	t.Helper()

	parsed, err := time.Parse(time.RFC3339, value)
	if err != nil {
		t.Fatalf("parse %q: %v", value, err)
	}

	return parsed
}

func assertTimes(t *testing.T, got []time.Time, want []string) {
	t.Helper()

	if len(got) != len(want) {
		t.Fatalf("got %d dates, want %d: %v", len(got), len(want), got)
	}

	for i := range got {
		wantTime := mustParseTime(t, want[i])
		if !got[i].Equal(wantTime) {
			t.Fatalf("date %d = %s, want %s", i, got[i].Format(time.RFC3339), wantTime.Format(time.RFC3339))
		}
	}
}
