// Package auth cuida das contas de aprendiz: senha, sessão, cookie, Origin e
// limite de tentativas. Só este pacote lê cookie, header ou a tabela session;
// handlers e Content Runtime recebem um LearnerID do context.
package auth

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
	"sync"
	"unicode/utf8"

	"golang.org/x/crypto/argon2"
)

// MinPasswordLength é o mínimo de caracteres da senha. Não há regra de composição.
const MinPasswordLength = 10

// ErrPasswordTooShort indica senha com menos de MinPasswordLength caracteres.
var ErrPasswordTooShort = errors.New("senha curta demais")

// Parâmetros do Argon2id: ficam codificados no hash, então podem subir depois
// sem invalidar as senhas já guardadas.
const (
	argonMemoryKiB = 19 * 1024
	argonTime      = 2
	argonThreads   = 1
	argonKeyLen    = 32
	argonSaltLen   = 16
)

// HashPassword devolve o hash Argon2id (formato PHC) com salt aleatório.
func HashPassword(password string) (string, error) {
	if utf8.RuneCountInString(password) < MinPasswordLength {
		return "", ErrPasswordTooShort
	}
	salt := make([]byte, argonSaltLen)
	if _, err := rand.Read(salt); err != nil {
		return "", fmt.Errorf("gerar salt: %w", err)
	}
	key := argon2.IDKey([]byte(password), salt, argonTime, argonMemoryKiB, argonThreads, argonKeyLen)
	return fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s",
		argon2.Version, argonMemoryKiB, argonTime, argonThreads,
		base64.RawStdEncoding.EncodeToString(salt), base64.RawStdEncoding.EncodeToString(key)), nil
}

// CheckPassword compara a senha com um hash de HashPassword em tempo constante.
// Um hash malformado nunca confere.
func CheckPassword(encoded, password string) bool {
	parts := strings.Split(encoded, "$")
	// "", "argon2id", "v=19", "m=..,t=..,p=..", salt, key
	if len(parts) != 6 || parts[0] != "" || parts[1] != "argon2id" {
		return false
	}
	var version int
	if _, err := fmt.Sscanf(parts[2], "v=%d", &version); err != nil || version != argon2.Version {
		return false
	}
	var memory, time uint32
	var threads uint8
	if _, err := fmt.Sscanf(parts[3], "m=%d,t=%d,p=%d", &memory, &time, &threads); err != nil || memory == 0 || time == 0 || threads == 0 {
		return false
	}
	salt, err := base64.RawStdEncoding.DecodeString(parts[4])
	if err != nil {
		return false
	}
	want, err := base64.RawStdEncoding.DecodeString(parts[5])
	if err != nil || len(want) == 0 {
		return false
	}
	got := argon2.IDKey([]byte(password), salt, time, memory, threads, uint32(len(want)))
	return subtle.ConstantTimeCompare(got, want) == 1
}

var (
	dummyOnce sync.Once
	dummyHash string
)

// CheckDummyPassword gasta o mesmo tempo de uma conferência real contra um hash
// fixo e sempre devolve false. O login a usa quando o e-mail não existe, para
// não revelar a existência da conta pela diferença de tempo.
func CheckDummyPassword(password string) bool {
	dummyOnce.Do(func() {
		dummyHash, _ = HashPassword("senha-fixa-que-ninguem-usa")
	})
	_ = CheckPassword(dummyHash, password)
	return false
}
