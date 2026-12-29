package auth

import (
	"bytes"
	"errors"
	"strings"
	"testing"
)

func TestGenerateOpaqueToken(t *testing.T) {
	t.Parallel()

	raw, err := generateOpaqueToken(AccessTokenPrefix, bytes.NewReader(bytes.Repeat([]byte{7}, tokenRandomBytes)))
	if err != nil {
		t.Fatalf("generateOpaqueToken() erro: %v", err)
	}
	if !strings.HasPrefix(raw, AccessTokenPrefix) {
		t.Errorf("token %q sem prefixo %q", raw, AccessTokenPrefix)
	}
	if !looksLikeToken(raw, AccessTokenPrefix) {
		t.Errorf("token gerado não reconhecido por looksLikeToken")
	}
	if looksLikeToken(raw, RefreshTokenPrefix) {
		t.Errorf("token de acesso aceito como refresh")
	}

	refresh, err := generateOpaqueToken(RefreshTokenPrefix, nil)
	if err != nil {
		t.Fatalf("generateOpaqueToken(nil) erro: %v", err)
	}
	if !looksLikeToken(refresh, RefreshTokenPrefix) {
		t.Errorf("refresh token inválido: %q", refresh)
	}
}

func TestGenerateOpaqueTokenErroEntropia(t *testing.T) {
	t.Parallel()

	if _, err := generateOpaqueToken(AccessTokenPrefix, errorReader{}); err == nil {
		t.Fatal("erro do gerador aleatório deveria ser propagado")
	}
}

func TestLooksLikeTokenRejeitaFormatosInvalidos(t *testing.T) {
	t.Parallel()

	invalid := []string{
		"",
		"dma_",
		"outro_0123456789012345678901234567890123456789",
		AccessTokenPrefix + "curto",
		AccessTokenPrefix + strings.Repeat("a", maxTokenLength),
	}
	for _, raw := range invalid {
		if looksLikeToken(raw, AccessTokenPrefix) {
			t.Errorf("token inválido aceito: %q", raw)
		}
	}
}

type errorReader struct{}

func (errorReader) Read([]byte) (int, error) { return 0, errors.New("falha simulada") }
