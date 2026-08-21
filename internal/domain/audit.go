package domain

import (
	"encoding/json"
	"time"
)

type AuditEvent struct {
	ID         string          `json:"id"`
	ActorID    string          `json:"actor_id"`
	Action     string          `json:"action"`
	Resource   string          `json:"resource"`
	ResourceID string          `json:"resource_id"`
	RequestID  string          `json:"request_id"`
	Before     json.RawMessage `json:"before,omitempty"`
	After      json.RawMessage `json:"after,omitempty"`
	Metadata   map[string]any  `json:"metadata,omitempty"`
	CreatedAt  time.Time       `json:"created_at"`
}

func NewAuditEvent(actor Actor, action, resource, resourceID, requestID string, before, after any, at time.Time) (AuditEvent, error) {
	var beforeJSON, afterJSON []byte
	var err error
	if before != nil {
		beforeJSON, err = json.Marshal(before)
		if err != nil {
			return AuditEvent{}, err
		}
	}
	if after != nil {
		afterJSON, err = json.Marshal(after)
		if err != nil {
			return AuditEvent{}, err
		}
	}
	return AuditEvent{
		ID:         NewID("audit"),
		ActorID:    actor.ID,
		Action:     action,
		Resource:   resource,
		ResourceID: resourceID,
		RequestID:  requestID,
		Before:     beforeJSON,
		After:      afterJSON,
		CreatedAt:  at,
	}, nil
}
