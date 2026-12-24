package user

import (
	"errors"
	"testing"

	"golang.org/x/crypto/bcrypt"
)

type fakeRepository struct {
	user User
	err  error
}

func (f *fakeRepository) Save(u User) (User, error) { return u, nil }
func (f *fakeRepository) FindByEmail(email string) (User, error) {
	return f.user, f.err
}

func hash(t *testing.T, pw string) string {
	t.Helper()
	h, err := bcrypt.GenerateFromPassword([]byte(pw), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	return string(h)
}

func TestLoginFailuresAreIndistinguishable(t *testing.T) {
	svcNotFound := NewService(&fakeRepository{user: User{}})
	_, errNotFound := svcNotFound.Login(LoginInput{Email: "a@example.com", Password: "secret"})

	svcWrongPw := NewService(&fakeRepository{user: User{ID: 1, Email: "a@example.com", PasswordHash: hash(t, "correct")}})
	_, errWrongPw := svcWrongPw.Login(LoginInput{Email: "a@example.com", Password: "wrong"})

	if !errors.Is(errNotFound, ErrInvalidCredentials) {
		t.Fatalf("not-found: got %v, want ErrInvalidCredentials", errNotFound)
	}
	if !errors.Is(errWrongPw, ErrInvalidCredentials) {
		t.Fatalf("wrong-password: got %v, want ErrInvalidCredentials", errWrongPw)
	}
	if errNotFound.Error() != errWrongPw.Error() {
		t.Fatalf("login errors must be identical: %q vs %q", errNotFound, errWrongPw)
	}
}

func TestLoginDBErrorIsNotCredentialError(t *testing.T) {
	dbErr := errors.New("connection refused")
	svc := NewService(&fakeRepository{err: dbErr})
	_, err := svc.Login(LoginInput{Email: "a@example.com", Password: "secret"})
	if errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("DB error must not be reported as credential error: %v", err)
	}
	if !errors.Is(err, dbErr) {
		t.Fatalf("DB error should be wrapped for server-side diagnosis: %v", err)
	}
}

func TestLoginSuccess(t *testing.T) {
	svc := NewService(&fakeRepository{user: User{ID: 7, Email: "a@example.com", PasswordHash: hash(t, "secret")}})
	u, err := svc.Login(LoginInput{Email: "a@example.com", Password: "secret"})
	if err != nil {
		t.Fatal(err)
	}
	if u.ID != 7 {
		t.Fatalf("got ID %d, want 7", u.ID)
	}
}
