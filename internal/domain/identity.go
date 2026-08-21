package domain

import (
	"crypto/rand"
	"encoding/base64"
	"strings"
	"time"
)

func NewID(namespace string) string {
	prefix := NormalizeCode(namespace)
	random := make([]byte, 12)
	if _, err := rand.Read(random); err != nil {
		return prefix + "-local-" + time.Now().UTC().Format("20060102T150405.000000000")
	}
	encoded := base64.RawURLEncoding.EncodeToString(random)
	return prefix + "-" + strings.ToLower(encoded)
}

func NormalizeCode(value string) string {
	words := strings.Fields(strings.TrimSpace(value))
	return strings.ToLower(strings.Join(words, "-"))
}
