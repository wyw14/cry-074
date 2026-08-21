package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/wyw14/cry-074/internal/domain"
)

const actorContextKey = "production_actor"

type actorHeaders struct {
	id          string
	displayName string
	role        domain.Role
}

func RequireActor() gin.HandlerFunc {
	return func(c *gin.Context) {
		headers := readActorHeaders(c)
		actor, status, code, message := headers.resolve()
		if status != 0 {
			c.AbortWithStatusJSON(status, gin.H{
				"code": code, "message": message, "field_errors": []any{}, "request_id": CurrentRequestID(c),
			})
			return
		}
		c.Set(actorContextKey, actor)
		c.Next()
	}
}

func readActorHeaders(c *gin.Context) actorHeaders {
	return actorHeaders{
		id:          strings.TrimSpace(c.GetHeader("X-Actor-ID")),
		displayName: strings.TrimSpace(c.GetHeader("X-Actor-Name")),
		role:        domain.Role(strings.ToLower(strings.TrimSpace(c.GetHeader("X-Actor-Role")))),
	}
}

func (headers actorHeaders) resolve() (domain.Actor, int, string, string) {
	if headers.id == "" {
		return domain.Actor{}, http.StatusUnauthorized, "AUTH_REQUIRED", "缺少操作人身份"
	}
	if !headers.role.Valid() {
		return domain.Actor{}, http.StatusForbidden, "ROLE_FORBIDDEN", "操作人角色无效"
	}
	displayName := headers.displayName
	if displayName == "" {
		displayName = headers.id
	}
	return domain.Actor{ID: headers.id, DisplayName: displayName, Role: headers.role}, 0, "", ""
}

func CurrentActor(c *gin.Context) domain.Actor {
	value, _ := c.Get(actorContextKey)
	actor, _ := value.(domain.Actor)
	return actor
}
