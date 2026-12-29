package auth

import (
	"strings"
	"testing"
)

var testPepper = []byte("pepper-de-teste-com-mais-de-32-bytes-0000")

func TestHashAndVerifyPassword(t *testing.T) {
	t.Parallel()

	hash, err := HashPassword("SenhaSegura#2026", testPepper)
	if err != nil {
		t.Fatalf("HashPassword() erro: %v", err)
	}
	if !strings.HasPrefix(hash, "$argon2id$v=19$m=19456,t=2,p=1$") {
		t.Errorf("hash fora do formato PHC esperado: %q", hash)
	}

	ok, err := VerifyPassword("SenhaSegura#2026", hash, testPepper)
	if err != nil || !ok {
		t.Fatalf("VerifyPassword() = (%v,%v), esperado (true,nil)", ok, err)
	}

	ok, err = VerifyPassword("senha-errada", hash, testPepper)
	if err != nil || ok {
		t.Errorf("senha errada = (%v,%v), esperado (false,nil)", ok, err)
	}

	ok, err = VerifyPassword("SenhaSegura#2026", hash, []byte("outro-pepper-com-mais-de-32-bytes-1111"))
	if err != nil || ok {
		t.Errorf("pepper diferente = (%v,%v), esperado (false,nil)", ok, err)
	}

	if _, err := HashPassword("x", []byte("curto")); err == nil {
		t.Errorf("HashPassword() com pepper curto deveria falhar")
	}
	if _, err := VerifyPassword("x", hash, []byte("curto")); err == nil {
		t.Errorf("VerifyPassword() com pepper curto deveria falhar")
	}
}

func TestHashPasswordSaltUnico(t *testing.T) {
	t.Parallel()

	h1, err := HashPassword("mesma-senha-forte", testPepper)
	if err != nil {
		t.Fatalf("HashPassword() #1: %v", err)
	}
	h2, err := HashPassword("mesma-senha-forte", testPepper)
	if err != nil {
		t.Fatalf("HashPassword() #2: %v", err)
	}
	if h1 == h2 {
		t.Error("hashes gerados com salts diferentes não deveriam ser iguais")
	}
	for _, h := range []string{h1, h2} {
		ok, err := VerifyPassword("mesma-senha-forte", h, testPepper)
		if err != nil || !ok {
			t.Errorf("VerifyPassword(%q) = (%v,%v)", h[:20], ok, err)
		}
	}
}

func TestVerifyPasswordHashInvalido(t *testing.T) {
	t.Parallel()

	cases := []string{
		"",
		"argon2_dummy_hash_for_dev",
		"$argon2i$v=19$m=65536,t=2,p=2$c2FsdA$aGFzaA",
		"$argon2id$v=18$m=65536,t=2,p=2$c2FsdA$aGFzaA",
		"$argon2id$v=19$m=64,t=2,p=2$c2FsdA$aGFzaA",
		"$argon2id$v=19$m=19456,t=2,p=1$!!!$aGFzaA",
		"$argon2id$v=19$m=19456,t=2,p=1$c2FsdA$!!!",
	}
	for _, encoded := range cases {
		if ok, _ := VerifyPassword("qualquer", encoded, testPepper); ok {
			t.Errorf("hash inválido %q foi aceito", encoded)
		}
	}
}

func TestHashToken(t *testing.T) {
	t.Parallel()

	h1 := HashToken("dma_token-a", testPepper)
	h2 := HashToken("dma_token-a", testPepper)
	h3 := HashToken("dma_token-b", testPepper)
	if len(h1) != 64 || h1 != h2 {
		t.Errorf("HashToken() não é determinístico em 64 hex: %q / %q", h1, h2)
	}
	if h1 == h3 {
		t.Error("tokens diferentes produziram mesmo hash")
	}
	if strings.Contains(h1, "token-a") {
		t.Error("hash não deve conter o token em claro")
	}
}
