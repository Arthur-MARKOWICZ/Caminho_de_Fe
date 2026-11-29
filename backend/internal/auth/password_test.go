package auth

import (
	"errors"
	"strings"
	"testing"
)

func TestHashPasswordVerifies(t *testing.T) {
	hash, err := HashPassword("uma senha longa")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(hash, "$argon2id$v=19$") {
		t.Errorf("hash = %q; want formato PHC argon2id", hash)
	}
	if !CheckPassword(hash, "uma senha longa") {
		t.Error("senha correta recusada")
	}
	if CheckPassword(hash, "uma senha longA") {
		t.Error("senha errada aceita")
	}
}

func TestHashPasswordUsesRandomSalt(t *testing.T) {
	a, _ := HashPassword("mesma senha 123")
	b, _ := HashPassword("mesma senha 123")
	if a == b {
		t.Error("dois hashes da mesma senha são iguais: salt fixo")
	}
}

func TestHashPasswordRejectsShortPassword(t *testing.T) {
	if _, err := HashPassword("123456789"); !errors.Is(err, ErrPasswordTooShort) {
		t.Errorf("9 caracteres: err = %v; want ErrPasswordTooShort", err)
	}
	// Conta caracteres, não bytes: 10 runas com acentos passam.
	if _, err := HashPassword("açãoçãoção"); err != nil {
		t.Errorf("10 caracteres acentuados: %v", err)
	}
	// Sem regra de composição nem limite artificial de tamanho.
	if _, err := HashPassword(strings.Repeat("a", 200)); err != nil {
		t.Errorf("senha só de letras e longa recusada: %v", err)
	}
}

func TestCheckPasswordRejectsMalformedHash(t *testing.T) {
	for _, h := range []string{"", "texto", "$argon2id$v=19$m=1,t=1,p=1$x", "$bcrypt$x$y$z$w"} {
		if CheckPassword(h, "qualquer coisa") {
			t.Errorf("hash %q aceitou senha", h)
		}
	}
}

func TestCheckPasswordAgainstUnknownAccountNeverMatches(t *testing.T) {
	if CheckDummyPassword("qualquer senha 123") {
		t.Error("hash fixo aceitou senha")
	}
}
