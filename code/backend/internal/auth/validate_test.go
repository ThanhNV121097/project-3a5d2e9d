package auth

import (
	"strings"
	"testing"
)

func TestDeriveName(t *testing.T) {
	cases := map[string]string{
		"lan.tran@example.com":     "Lan Tran",
		"lan_tran-nguyen@x.com":    "Lan Tran Nguyen",
		"lan+tag@x.com":            "Lan Tag",
		"...@x.com":                "...",
		"đức@x.com":                "Đức",
		"minh@x.com":               "Minh",
		strings.Repeat("a", 90) + "@x.com": strings.Repeat("A", 1) + strings.Repeat("a", 59),
	}
	for in, want := range cases {
		if got := deriveName(in); got != want {
			t.Errorf("deriveName(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestEmailProblem(t *testing.T) {
	local := strings.Repeat("a", 120-len("@example.com"))
	cases := []struct {
		email string
		want  string
	}{
		{"lan@example.com", ""},
		{local + "@example.com", ""},
		{"a" + local + "@example.com", "TOO_LONG"},
		{"", "REQUIRED"},
		{"lan", "INVALID_FORMAT"},
		{"lan@example", "INVALID_FORMAT"},
		{"lan@.com", "INVALID_FORMAT"},
		{"lan tran@example.com", "INVALID_FORMAT"},
		{"<lan@example.com>", "INVALID_FORMAT"},
		{"@example.com", "INVALID_FORMAT"},
	}
	for _, c := range cases {
		if got := emailProblem(c.email); got != c.want {
			t.Errorf("emailProblem(%.30q) = %q, want %q", c.email, got, c.want)
		}
	}
}

func TestPasswordProblem(t *testing.T) {
	cases := []struct {
		plain string
		want  string
	}{
		{"", "REQUIRED"},
		{strings.Repeat("a", 7), "TOO_SHORT"},
		{strings.Repeat("a", 8), ""},
		{strings.Repeat("a", 60), ""},
		{strings.Repeat("a", 61), "TOO_LONG"},
		{strings.Repeat("ệ", 30), "TOO_LONG"}, // 30 characters, 90 bytes: more than bcrypt reads
		{strings.Repeat("ệ", 24), ""},          // 24 characters, 72 bytes
	}
	for _, c := range cases {
		if got := passwordProblem(c.plain); got != c.want {
			t.Errorf("passwordProblem(%d chars) = %q, want %q", len([]rune(c.plain)), got, c.want)
		}
	}
}

func TestSignUpCleanNormalisesAndDerivesName(t *testing.T) {
	in, problems := signUpInput{Email: "  LAN.Tran@Example.com ", Password: "12345678"}.clean()
	if len(problems) != 0 {
		t.Fatalf("problems: %v", problems)
	}
	if in.Email != "lan.tran@example.com" || in.Name != "Lan Tran" {
		t.Fatalf("got %q %q", in.Email, in.Name)
	}
	_, problems = signUpInput{Email: "x", Name: strings.Repeat("n", 61), Password: "1"}.clean()
	if len(problems) != 3 {
		t.Fatalf("want a problem for each of email, name and password, got %v", problems)
	}
}

func TestPatchClean(t *testing.T) {
	str := func(s string) *string { return &s }
	cases := []struct {
		name  string
		in    patchInput
		field string
		code  string
	}{
		{"letters in the number", patchInput{BankAccountNumber: str("12ab")}, "bank_account_number", "INVALID_FORMAT"},
		{"21 digits", patchInput{BankAccountNumber: str(strings.Repeat("1", 21))}, "bank_account_number", "TOO_LONG"},
		{"long holder", patchInput{BankAccountHolder: str(strings.Repeat("h", 61))}, "bank_account_holder", "TOO_LONG"},
		{"unknown bank", patchInput{BankCode: str("XYZ")}, "bank_code", "NOT_ALLOWED"},
		{"unknown channel", patchInput{ReminderChannel: str("sms")}, "reminder_channel", "NOT_ALLOWED"},
	}
	for _, c := range cases {
		p := c.in.clean()
		if len(p) != 1 || p[0].Field != c.field || p[0].Code != c.code {
			t.Errorf("%s: got %v", c.name, p)
		}
	}
	ok := patchInput{BankCode: str("VCB"), BankAccountNumber: str(strings.Repeat("1", 20)), BankAccountHolder: str(strings.Repeat("h", 60)), ReminderChannel: str("zalo")}
	if p := ok.clean(); len(p) != 0 {
		t.Errorf("boundary values refused: %v", p)
	}
}
