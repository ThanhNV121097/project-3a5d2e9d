package password

import (
	"errors"
	"strings"
	"testing"
)

func TestAHashChecksOnlyItsOwnPassword(t *testing.T) {
	h, err := Hash("correct horse")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(h, "correct horse") || !strings.HasPrefix(h, "$2") {
		t.Fatalf("not a bcrypt hash: %q", h)
	}
	if !Check(h, "correct horse") || Check(h, "correct horsE") {
		t.Fatal("check does not tell the password apart")
	}
}

func TestHashRefusesWhatBcryptWouldCut(t *testing.T) {
	if _, err := Hash("short"); !errors.Is(err, ErrTooShort) {
		t.Errorf("short: %v", err)
	}
	if _, err := Hash(strings.Repeat("a", 73)); !errors.Is(err, ErrTooLong) {
		t.Errorf("long: %v", err)
	}
}
