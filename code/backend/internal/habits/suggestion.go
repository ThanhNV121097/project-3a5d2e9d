package habits

import (
	"context"
	"net/http"

	"github.com/ThanhNV121097/project-3a5d2e9d/backend/internal/apikit"
)

// Suggestion is the answer of GET /v1/habits/suggestion. Only counts, a band
// key, a venue and a cell leave the server: no name, answer text or share.
// Nothing is omitempty: a null is part of the answer.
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

// bands are the survey's budget keys from the lowest up; a tie goes to the
// lower one. The limit is the band's upper end in VND, 0 for no limit.
var bands = []struct {
	key   string
	limit int64
}{{"under-40", 40000}, {"40-60", 60000}, {"60-90", 90000}, {"over-90", 0}}

// bandLimit is the most a drink may cost for a band. ok is false when the band
// has no limit (the highest) or is not a band.
func bandLimit(key string) (limit int64, ok bool) {
	for _, b := range bands {
		if b.key == key {
			return b.limit, b.limit > 0
		}
	}
	return 0, false
}

// chooseBand is the most chosen band, the lower one on a tie; ok is false when
// no band was chosen at all.
func chooseBand(counts map[string]int) (key string, ok bool) {
	best := 0
	for _, b := range bands {
		if n := counts[b.key]; n > best {
			key, best, ok = b.key, n, true
		}
	}
	return key, ok
}

// partName is the grid's part of the day for the SQL's 0, 1 and 2.
func partName(i int) string { return parts[i] }

// suggestion is GET /v1/habits/suggestion: read-only, and 404 while the caller
// has fewer than two settled meetups so that no panel is drawn.
func (h *handler) suggestion(w http.ResponseWriter, r *http.Request) {
	account, person, ok := h.caller(w, r)
	if !ok {
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), txTimeout)
	defer cancel()
	s, err := readSuggestion(ctx, h.pool, account, person)
	if err != nil {
		fail(w, r, err)
		return
	}
	apikit.JSON(w, http.StatusOK, s)
}
