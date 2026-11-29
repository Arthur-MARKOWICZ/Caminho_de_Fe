package auth

import (
	"errors"
	"testing"
)

func TestRegisterAndLogin(t *testing.T) {
	q, _, _ := testStore(t)
	s := NewService(q)
	acc, err := s.Register(ctx, "  Bia@Example.com ", "senha longa 1")
	if err != nil {
		t.Fatal(err)
	}
	if acc.Email != "bia@example.com" || acc.Role != RoleLearner {
		t.Errorf("conta = %+v", acc)
	}
	if _, err := s.Register(ctx, "BIA@example.com", "outra senha 22"); !errors.Is(err, ErrEmailTaken) {
		t.Errorf("duplicado: %v", err)
	}
	if _, err := s.Register(ctx, "x@example.com", "curta"); !errors.Is(err, ErrPasswordTooShort) {
		t.Errorf("curta: %v", err)
	}
	if _, err := s.Register(ctx, "sem-arroba", "senha longa 1"); !errors.Is(err, ErrInvalidEmail) {
		t.Errorf("e-mail ruim: %v", err)
	}
	if got, err := s.Login(ctx, "Bia@example.com", "senha longa 1"); err != nil || got.ID != acc.ID {
		t.Errorf("login = %+v, %v", got, err)
	}
	_, errWrong := s.Login(ctx, "bia@example.com", "senha errada 1")
	_, errUnknown := s.Login(ctx, "ninguem@example.com", "senha errada 1")
	if !errors.Is(errWrong, ErrInvalidCredentials) || errWrong != errUnknown {
		t.Errorf("erros diferentes: %v / %v", errWrong, errUnknown)
	}
	if got, err := s.Account(ctx, acc.ID); err != nil || got.Role != RoleLearner {
		t.Errorf("Account = %+v, %v", got, err)
	}
}
