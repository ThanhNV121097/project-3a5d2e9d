package auth

import (
	"net/mail"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/ThanhNV121097/project-3a5d2e9d/backend/internal/apikit"
	"github.com/ThanhNV121097/project-3a5d2e9d/backend/internal/password"
)

const (
	maxEmail    = 120
	maxName     = 60
	minPassword = 8
	maxPassword = 60
	maxNumber   = 20
)

// normalizeEmail is the form an address is stored and compared in.
func normalizeEmail(s string) string { return strings.ToLower(strings.TrimSpace(s)) }

// emailProblem says what is wrong with an already normalised address, or "".
func emailProblem(email string) string {
	n := utf8.RuneCountInString(email)
	switch {
	case n == 0:
		return "REQUIRED"
	case n > maxEmail:
		return "TOO_LONG"
	case !wellFormed(email):
		return "INVALID_FORMAT"
	}
	return ""
}

// wellFormed accepts a bare address with a dotted domain: no display name, no
// spaces, no comments.
func wellFormed(email string) bool {
	addr, err := mail.ParseAddress(email)
	if err != nil || addr.Address != email {
		return false
	}
	at := strings.LastIndex(email, "@")
	if at < 1 {
		return false
	}
	domain := email[at+1:]
	return strings.Contains(domain, ".") && !strings.HasPrefix(domain, ".") &&
		!strings.HasSuffix(domain, ".") && !strings.Contains(domain, "..")
}

// deriveName makes a name from an address's first part: lan.tran@x.com is
// "Lan Tran".
func deriveName(email string) string {
	local := email
	if at := strings.LastIndex(email, "@"); at >= 0 {
		local = email[:at]
	}
	words := strings.FieldsFunc(local, func(r rune) bool {
		return r == '.' || r == '_' || r == '-' || r == '+'
	})
	for i, w := range words {
		first, size := utf8.DecodeRuneInString(w)
		words[i] = string(unicode.ToUpper(first)) + w[size:]
	}
	name := strings.Join(words, " ")
	if name == "" {
		name = local
	}
	if utf8.RuneCountInString(name) > maxName {
		name = string([]rune(name)[:maxName])
	}
	return name
}

// passwordProblem checks a password as typed: 8 to 60 characters, and what
// bcrypt can read (72 bytes), which 60 characters can exceed.
func passwordProblem(plain string) string {
	n := utf8.RuneCountInString(plain)
	switch {
	case n == 0:
		return "REQUIRED"
	case n < minPassword:
		return "TOO_SHORT"
	case n > maxPassword, len(plain) > password.MaxBytes:
		return "TOO_LONG"
	}
	return ""
}

var messages = map[string]string{
	"REQUIRED":       "This is required.",
	"TOO_SHORT":      "This is too short.",
	"TOO_LONG":       "This is too long.",
	"INVALID_FORMAT": "This is not in the right format.",
	"NOT_ALLOWED":    "This value is not allowed.",
}

func detail(field, code string) apikit.Detail {
	return apikit.Detail{Field: field, Code: code, Message: messages[code]}
}

type signUpInput struct {
	Email    string `json:"email"`
	Name     string `json:"name"`
	Password string `json:"password"`
}

// clean normalises the input and reports every problem at once; the name is
// derived from the address when none was typed.
func (in signUpInput) clean() (signUpInput, []apikit.Detail) {
	var problems []apikit.Detail
	in.Email = normalizeEmail(in.Email)
	if p := emailProblem(in.Email); p != "" {
		problems = append(problems, detail("email", p))
	}
	in.Name = strings.TrimSpace(in.Name)
	if utf8.RuneCountInString(in.Name) > maxName {
		problems = append(problems, detail("name", "TOO_LONG"))
	}
	if p := passwordProblem(in.Password); p != "" {
		problems = append(problems, detail("password", p))
	}
	if len(problems) == 0 && in.Name == "" {
		in.Name = deriveName(in.Email)
	}
	return in, problems
}

type signInInput struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// patchInput is the Account page's save: an omitted or null field is left as
// it is. name and email are not here, so sending one is an unknown field.
type patchInput struct {
	BankCode          *string `json:"bank_code"`
	BankAccountNumber *string `json:"bank_account_number"`
	BankAccountHolder *string `json:"bank_account_holder"`
	ReminderChannel   *string `json:"reminder_channel"`
	RemindDayBefore   *bool   `json:"remind_day_before"`
	RemindHourBefore  *bool   `json:"remind_hour_before"`
}

func (in patchInput) empty() bool {
	return in.BankCode == nil && in.BankAccountNumber == nil && in.BankAccountHolder == nil &&
		in.ReminderChannel == nil && in.RemindDayBefore == nil && in.RemindHourBefore == nil
}

// clean trims the text fields and checks each one that was sent.
func (in *patchInput) clean() []apikit.Detail {
	var problems []apikit.Detail
	if in.BankCode != nil {
		if _, ok := BankByCode(*in.BankCode); *in.BankCode != "" && !ok {
			problems = append(problems, detail("bank_code", "NOT_ALLOWED"))
		}
	}
	if in.BankAccountNumber != nil {
		number := strings.TrimSpace(*in.BankAccountNumber)
		*in.BankAccountNumber = number
		switch {
		case !digitsOnly(number):
			problems = append(problems, detail("bank_account_number", "INVALID_FORMAT"))
		case len(number) > maxNumber:
			problems = append(problems, detail("bank_account_number", "TOO_LONG"))
		}
	}
	if in.BankAccountHolder != nil {
		holder := strings.TrimSpace(*in.BankAccountHolder)
		*in.BankAccountHolder = holder
		if utf8.RuneCountInString(holder) > maxName {
			problems = append(problems, detail("bank_account_holder", "TOO_LONG"))
		}
	}
	if in.ReminderChannel != nil && *in.ReminderChannel != "email" && *in.ReminderChannel != "zalo" {
		problems = append(problems, detail("reminder_channel", "NOT_ALLOWED"))
	}
	return problems
}

func digitsOnly(s string) bool {
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}
