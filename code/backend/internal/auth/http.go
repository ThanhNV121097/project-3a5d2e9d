package auth

import (
	"errors"
	"log/slog"
	"math"
	"mime"
	"net/http"
	"strconv"
	"time"

	"github.com/ThanhNV121097/project-3a5d2e9d/backend/internal/apikit"
)

// bodyCap is the largest JSON body these routes read (services §2.8).
const bodyCap = 64 << 10

// noStore keeps a session answer out of every cache.
func noStore(w http.ResponseWriter) {
	w.Header().Set("Cache-Control", "no-store")
}

// readJSON checks the Content-Type of a write and decodes its body strictly: a
// field the contract does not define is refused, never ignored.
func readJSON(w http.ResponseWriter, r *http.Request, v any) *apikit.Error {
	mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || mediaType != "application/json" {
		return apikit.E(http.StatusBadRequest, apikit.CodeMalformed, "The request must be application/json.")
	}
	r.Body = http.MaxBytesReader(w, r.Body, bodyCap)
	return apikit.Decode(w, r, v)
}

func tooMany(w http.ResponseWriter, r *http.Request, wait time.Duration) {
	secs := int(math.Ceil(wait.Seconds()))
	if secs < 1 {
		secs = 1
	}
	w.Header().Set("Retry-After", strconv.Itoa(secs))
	apikit.Write(w, r, apikit.E(http.StatusTooManyRequests, apikit.CodeRateLimited, "Too many attempts. Try again later."))
}

func requestID(r *http.Request) string { return r.Header.Get(apikit.RequestIDHeader) }

// event logs what happened to an account, never what was typed.
func event(r *http.Request, name string, attrs ...any) {
	slog.Info(name, append([]any{"request_id", requestID(r)}, attrs...)...)
}

// fail answers err as the contract says, and logs the ones the client is told
// nothing about.
func fail(w http.ResponseWriter, r *http.Request, err error) {
	var known *apikit.Error
	if !errors.As(err, &known) {
		slog.Error("auth request failed", "request_id", requestID(r), "err", err)
	}
	apikit.Fail(w, r, err)
}
