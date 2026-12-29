package auth

import (
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"io"
	"strings"
)

const (
	// AccessTokenPrefix identifica tokens de acesso opacos (Bearer/cookie).
	AccessTokenPrefix = "dma_"
	// RefreshTokenPrefix identifica refresh tokens opacos (rotação obrigatória).
	RefreshTokenPrefix = "dmr_"

	tokenRandomBytes = 32
	maxTokenLength   = 256
)

func generateOpaqueToken(prefix string, r io.Reader) (string, error) {
	if r == nil {
		r = rand.Reader
	}
	buf := make([]byte, tokenRandomBytes)
	if _, err := io.ReadFull(r, buf); err != nil {
		return "", fmt.Errorf("gerar token aleatório: %w", err)
	}
	return prefix + base64.RawURLEncoding.EncodeToString(buf), nil
}

func looksLikeToken(raw, prefix string) bool {
	return len(raw) > len(prefix)+20 && len(raw) <= maxTokenLength && strings.HasPrefix(raw, prefix)
}
