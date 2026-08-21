package domain

import (
	"errors"
	"fmt"
	"strings"
)

type FailureKind uint8

const (
	FailureUnknown FailureKind = iota
	FailureNotFound
	FailureConflict
	FailureForbidden
	FailureTransition
	FailureValidation
	FailureAssetExpired
	FailureResourceMissing
	FailureRevision
	FailureIdempotency
)

type classifiedFailure struct {
	kind FailureKind
	name string
}

func (f *classifiedFailure) Error() string { return f.name }

func (f *classifiedFailure) Is(target error) bool {
	var other *classifiedFailure
	return errors.As(target, &other) && other.kind == f.kind
}

func failure(kind FailureKind, name string) error {
	return &classifiedFailure{kind: kind, name: name}
}

var (
	ErrNotFound          = failure(FailureNotFound, "resource not found")
	ErrConflict          = failure(FailureConflict, "resource conflict")
	ErrForbidden         = failure(FailureForbidden, "operation forbidden")
	ErrInvalidTransition = failure(FailureTransition, "invalid state transition")
	ErrValidation        = failure(FailureValidation, "validation failed")
	ErrExpiredAsset      = failure(FailureAssetExpired, "asset authorization expired")
	ErrMissingResource   = failure(FailureResourceMissing, "required resource missing")
	ErrRevisionConflict  = failure(FailureRevision, "revision conflict")
	ErrIdempotency       = failure(FailureIdempotency, "idempotency key conflict")
)

type FieldViolation struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

type ValidationError struct {
	Code       string           `json:"code"`
	Message    string           `json:"message"`
	Violations []FieldViolation `json:"violations"`
}

func (e *ValidationError) Error() string {
	parts := make([]string, 0, len(e.Violations))
	for _, item := range e.Violations {
		if item.Field != "" {
			parts = append(parts, item.Field+": "+item.Message)
		}
	}
	if len(parts) == 0 {
		return e.Code + ": " + e.Message
	}
	return fmt.Sprintf("%s: %s (%s)", e.Code, e.Message, strings.Join(parts, "; "))
}

func (e *ValidationError) Is(target error) bool { return errors.Is(ErrValidation, target) }

func (e *ValidationError) Unwrap() error { return ErrValidation }

func NewValidationError(code, message string, violations ...FieldViolation) error {
	clean := make([]FieldViolation, 0, len(violations))
	for _, item := range violations {
		item.Field = strings.TrimSpace(item.Field)
		item.Message = strings.TrimSpace(item.Message)
		if item.Field != "" || item.Message != "" {
			clean = append(clean, item)
		}
	}
	return &ValidationError{Code: strings.TrimSpace(code), Message: strings.TrimSpace(message), Violations: clean}
}

type ConflictError struct {
	Resource string
	Expected int64
	Actual   int64
}

func (e *ConflictError) Error() string {
	if e.Actual == 0 {
		return fmt.Sprintf("%s changed after revision %d", e.Resource, e.Expected)
	}
	return fmt.Sprintf("%s revision moved from %d to %d", e.Resource, e.Expected, e.Actual)
}

func (e *ConflictError) Is(target error) bool {
	return errors.Is(ErrRevisionConflict, target) || errors.Is(ErrConflict, target)
}

func (e *ConflictError) Unwrap() error { return ErrRevisionConflict }
