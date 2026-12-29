package auth

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"golang.org/x/crypto/argon2"
)

const (
	argonMemory      uint32 = 19 * 1024 // 19 MiB (mínimo recomendado OWASP para Argon2id)
	argonIterations  uint32 = 2
	argonParallelism uint8  = 1
	argonSaltLen     uint32 = 16
	argonKeyLen      uint32 = 32
)

// PepperPassword deriva uma chave de 32 bytes com HMAC-SHA256 usando o pepper
// secreto do servidor. O pepper nunca é armazenado junto ao hash no banco.
func pepperPassword(password string, pepper []byte) []byte {
	mac := hmac.New(sha256.New, pepper)
	_, _ = mac.Write([]byte(password))
	return mac.Sum(nil)
}

// HashPassword gera um hash Argon2id no formato PHC com salt aleatório único.
func HashPassword(password string, pepper []byte) (string, error) {
	if len(pepper) < 32 {
		return "", errors.New("pepper deve ter ao menos 32 bytes")
	}
	salt := make([]byte, argonSaltLen)
	if _, err := rand.Read(salt); err != nil {
		return "", fmt.Errorf("gerar salt Argon2id: %w", err)
	}
	secret := pepperPassword(password, pepper)
	key := argon2.IDKey(secret, salt, argonIterations, argonMemory, argonParallelism, argonKeyLen)
	return fmt.Sprintf(
		"$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s",
		argon2.Version,
		argonMemory,
		argonIterations,
		argonParallelism,
		base64.RawStdEncoding.EncodeToString(salt),
		base64.RawStdEncoding.EncodeToString(key),
	), nil
}

type argonParams struct {
	memory      uint32
	iterations  uint32
	parallelism uint8
	saltLen     uint32
	keyLen      uint32
}

func parseArgonPHC(encoded string) (argonParams, []byte, []byte, error) {
	parts := strings.Split(encoded, "$")
	if len(parts) != 6 || parts[1] != "argon2id" {
		return argonParams{}, nil, nil, errors.New("hash Argon2id inválido")
	}
	version, err := strconv.Atoi(strings.TrimPrefix(parts[2], "v="))
	if err != nil || version != argon2.Version {
		return argonParams{}, nil, nil, errors.New("versão Argon2id não suportada")
	}

	var memory, iterations uint32
	var parallelism uint8
	if _, err := fmt.Sscanf(parts[3], "m=%d,t=%d,p=%d", &memory, &iterations, &parallelism); err != nil {
		return argonParams{}, nil, nil, errors.New("parâmetros Argon2id inválidos")
	}
	if memory < 8*1024 || memory > 256*1024 || iterations < 1 || iterations > 10 || parallelism < 1 || parallelism > 16 {
		return argonParams{}, nil, nil, errors.New("parâmetros Argon2id fora dos limites seguros")
	}

	salt, err := base64.RawStdEncoding.DecodeString(parts[4])
	if err != nil || len(salt) < 8 || len(salt) > 64 {
		return argonParams{}, nil, nil, errors.New("salt Argon2id inválido")
	}
	key, err := base64.RawStdEncoding.DecodeString(parts[5])
	if err != nil || len(key) < 16 || len(key) > 64 {
		return argonParams{}, nil, nil, errors.New("chave Argon2id inválida")
	}

	return argonParams{
		memory:      memory,
		iterations:  iterations,
		parallelism: parallelism,
		saltLen:     uint32(len(salt)),
		keyLen:      uint32(len(key)),
	}, salt, key, nil
}

// VerifyPassword compara a senha em tempo constante contra o hash PHC.
// Hashes malformados (inclusive legados/dummy) retornam falso sem panic.
func VerifyPassword(password, encoded string, pepper []byte) (bool, error) {
	if len(pepper) < 32 {
		return false, errors.New("pepper deve ter ao menos 32 bytes")
	}
	params, salt, expected, err := parseArgonPHC(encoded)
	if err != nil {
		return false, err
	}
	secret := pepperPassword(password, pepper)
	computed := argon2.IDKey(secret, salt, params.iterations, params.memory, params.parallelism, params.keyLen)
	if len(computed) != len(expected) {
		return false, nil
	}
	if !hmac.Equal(computed, expected) {
		return false, nil
	}
	return true, nil
}

// HashToken calcula o HMAC-SHA256 do token opaco; apenas esse hash é persistido.
func HashToken(token string, pepper []byte) string {
	mac := hmac.New(sha256.New, pepper)
	_, _ = mac.Write([]byte(token))
	return hex.EncodeToString(mac.Sum(nil))
}
