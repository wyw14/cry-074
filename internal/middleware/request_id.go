package middleware

import (
	"crypto/rand"
	"encoding/base32"
	"strings"
	"unicode"

	"github.com/gin-gonic/gin"
)

const requestIdentityKey = "request_id"

type RequestIdentity struct {
	randomBytes int
}

func NewRequestIdentity() RequestIdentity {
	return RequestIdentity{randomBytes: 10}
}

func (identity RequestIdentity) Middleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		requestID := strings.TrimSpace(c.GetHeader("X-Request-ID"))
		if !isSafeRequestIdentity(requestID) {
			requestID = identity.fresh()
		}
		c.Set(requestIdentityKey, requestID)
		c.Header("X-Request-ID", requestID)
		c.Next()
	}
}

func (identity RequestIdentity) fresh() string {
	buffer := make([]byte, identity.randomBytes)
	if _, err := rand.Read(buffer); err != nil {
		return "local-request"
	}
	return strings.ToLower(base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(buffer))
}

func isSafeRequestIdentity(value string) bool {
	if value == "" || len(value) > 96 {
		return false
	}
	return strings.IndexFunc(value, func(character rune) bool {
		return !(unicode.IsLetter(character) || unicode.IsDigit(character) || strings.ContainsRune("-_.", character))
	}) == -1
}

func CurrentRequestID(c *gin.Context) string {
	value, _ := c.Get(requestIdentityKey)
	requestID, _ := value.(string)
	return requestID
}
