package errs

import "testing"

func TestAppError(t *testing.T) {
	err := Wrap(CodeInvalid, "invalid payload", assertErr{})
	if err.Code != CodeInvalid {
		t.Fatalf("expected code %s", CodeInvalid)
	}
	if !Is(err, CodeInvalid) {
		t.Fatal("expected Is to be true")
	}
	if Is(err, CodeNotFound) {
		t.Fatal("unexpected match")
	}
}

type assertErr struct{}

func (assertErr) Error() string { return "boom" }
