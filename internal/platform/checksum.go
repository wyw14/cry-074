package platform

import (
	"crypto/sha256"
	"encoding/hex"
	"io"
)

type SHA256Checksummer struct{}

func (SHA256Checksummer) Bytes(data []byte) string {
	digest := sha256.Sum256(data)
	return hex.EncodeToString(digest[:])
}

func (SHA256Checksummer) Reader(source io.Reader) (string, error) {
	hash := sha256.New()
	if _, err := io.Copy(hash, source); err != nil {
		return "", err
	}
	return hex.EncodeToString(hash.Sum(nil)), nil
}
