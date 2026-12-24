package habits

import (
	"context"
	"net/http"

	"github.com/ThanhNV121097/project-3a5d2e9d/backend/internal/apikit"
)

// Suggestion is the answer of GET /v1/habits/suggestion. Only counts, a band key,
// a venue and a day-part leave the server: no name, answer text or share. Nothing
// is omitempty, so a null is on the wire as null.
type Suggestion struct {
	Day          *int    `json:"day"`
	Part         *string `json:"part"`
	AnswersFree  int     `json:"answers_free"`
	AnswersTotal int     `json:"answers_total"`
	Venue        *string `json:"venue"`
	VenueName    *string `json:"venue_name"`
	Visits       int     `json:"visits"`
	Budget       *string `json:"budget"`
}

// bands is the survey's budget keys from the lowest up; a tie goes to the lower.
var bands = [...]string{"under-40", "40-60", "60-90", "over-90"}

// bandLimit is the most a band's drink may cost in VND. The highest band has
// no limit, and neither has a key the survey does not offer.
func bandLimit(key string) (limit int64, ok bool) {
	switch key {
	case "under-40":
		return 40000, true
	case "40-60":
		return 60000, true
	case "60-90":
		return 90000, true
	}
	return 0, false
}

// chooseBand is the most chosen band; ok is false when no answer chose one.
func chooseBand(counts map[string]int) (key string, ok bool) {
	best := 0
	for _, b := range bands {
		if counts[b] > best {
			key, best, ok = b, counts[b], true
		}
	}
	return key, ok
}

// partName is the part of the day statement R3 numbers 0, 1 and 2.
func partName(i int) string {
	if i < 0 || i >= len(parts) {
		return ""
	}
	return parts[i]
}

// suggestion is GET /v1/habits/suggestion: credential, then the query, then the
// read, as GET /v1/habits does. Fewer than two settled meetups is a plain 404,
// the same body as an unknown route, so the panel is simply absent.
func (h *handler) suggestion(w http.ResponseWriter, r *http.Request) {
	account, ok := h.caller(w, r)
	if !ok {
		return
	}
	person, err := query(r)
	if err != nil {
		fail(w, r, err)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), txTimeout)
	defer cancel()
	out, err := readSuggestion(ctx, h.pool, account, person)
	if err != nil {
		fail(w, r, err)
		return
	}
	apikit.JSON(w, http.StatusOK, out)
}
