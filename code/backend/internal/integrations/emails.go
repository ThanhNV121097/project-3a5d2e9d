package integrations

import (
	"net/mail"
	"strings"

	"github.com/ThanhNV121097/project-3a5d2e9d/backend/internal/apikit"
)

const (
	maxEmails   = 20
	maxEmailLen = 254
)

// cleanEmails trims, validates and lower-cases the guest addresses. Every problem is reported once, together:
// INVALID_FORMAT (an entry that is not a bare address), NOT_UNIQUE (the same address twice, in any case) and
// TOO_MANY (more than 20). A duplicate is an error, not a merge.
func cleanEmails(raw []string) ([]string, error) {
	var invalid, dup bool
	firstBad := ""
	seen := make(map[string]bool, len(raw))
	out := make([]string, 0, len(raw))
	for _, e := range raw {
		e = strings.TrimSpace(e)
		if !validEmail(e) {
			if !invalid {
				firstBad = e
			}
			invalid = true
			continue
		}
		low := strings.ToLower(e)
		if seen[low] {
			dup = true
			continue
		}
		seen[low] = true
		out = append(out, low)
	}
	var bad []apikit.Detail
	if invalid {
		msg := "An address is not valid."
		if firstBad != "" && len(firstBad) <= 60 {
			msg = firstBad + " is not a valid address."
		}
		bad = append(bad, apikit.Detail{Field: "emails", Code: "INVALID_FORMAT", Message: msg})
	}
	if dup {
		bad = append(bad, apikit.Detail{Field: "emails", Code: "NOT_UNIQUE", Message: "The same address is listed twice."})
	}
	if len(raw) > maxEmails {
		bad = append(bad, apikit.Detail{Field: "emails", Code: "TOO_MANY", Message: "At most 20 guests."})
	}
	if len(bad) > 0 {
		return nil, apikit.Invalid(bad...)
	}
	return out, nil
}

// validEmail accepts a bare address (no display name, no angle brackets) with a dot in its domain.
func validEmail(e string) bool {
	if e == "" || len(e) > maxEmailLen {
		return false
	}
	a, err := mail.ParseAddress(e)
	if err != nil || a.Name != "" || a.Address != e {
		return false
	}
	at := strings.LastIndex(e, "@")
	if at < 1 {
		return false
	}
	domain := e[at+1:]
	return strings.Contains(domain, ".") && !strings.HasPrefix(domain, ".") && !strings.HasSuffix(domain, ".")
}
