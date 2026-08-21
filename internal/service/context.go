package service

import "github.com/wyw14/cry-074/internal/domain"

type Operation struct {
	Actor     domain.Actor
	RequestID string
}

func (o Operation) Validate() error {
	if o.Actor.ID == "" || o.RequestID == "" {
		return domain.NewValidationError("MISSING_OPERATION_CONTEXT", "操作人和 request_id 不能为空")
	}
	return nil
}
