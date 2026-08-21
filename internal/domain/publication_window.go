package domain

import "time"

type TimeWindow struct {
	StartsAt time.Time `json:"starts_at"`
	EndsAt   time.Time `json:"ends_at"`
}

func (window TimeWindow) Validate() error {
	missingBoundary := window.StartsAt.IsZero() || window.EndsAt.IsZero()
	if missingBoundary || window.Duration() <= 0 {
		return NewValidationError(
			"INVALID_WINDOW",
			"发布时间窗口无效",
			FieldViolation{Field: "window", Message: "结束时间必须晚于开始时间"},
		)
	}
	return nil
}

func (window TimeWindow) Duration() time.Duration {
	return window.EndsAt.Sub(window.StartsAt)
}

func (window TimeWindow) Contains(moment time.Time) bool {
	return moment.Equal(window.StartsAt) || (moment.After(window.StartsAt) && moment.Before(window.EndsAt))
}

func (window TimeWindow) Overlaps(candidate TimeWindow) bool {
	intersectionStart := laterTime(window.StartsAt, candidate.StartsAt)
	intersectionEnd := earlierTime(window.EndsAt, candidate.EndsAt)
	return intersectionStart.Before(intersectionEnd)
}

func laterTime(left, right time.Time) time.Time {
	if left.After(right) {
		return left
	}
	return right
}

func earlierTime(left, right time.Time) time.Time {
	if left.Before(right) {
		return left
	}
	return right
}
