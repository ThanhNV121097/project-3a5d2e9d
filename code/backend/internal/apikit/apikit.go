// Package apikit is the part of every backend's contract that is the same in
// every project: the error envelope, which status a failure answers, the
// health check, the request id, and a path that tries to climb out of its
// route. The service design (docs/architecture/services.md) writes all of it
// down; this package is it written once.
//
// Run a1fd7e47's data story (a candle shop) was refused by its tester for
// exactly these, each a contract line the story re-wrote by hand and got
// wrong: a database that refused the connection answered 500 where the
// contract says 503 UNAVAILABLE (run e87d8873 had made the same mistake), the
// health check answered plain text where the contract says {"status":"ok"},
// and /v1/files/..%2Fsecret was answered with Go's 307 redirect rather than
// 404, because http.ServeMux cleans a path by redirecting to it.
//
//	mux := http.NewServeMux()
//	mux.Handle("GET /healthz", apikit.Health(pool.Ping))
//	mux.HandleFunc("GET /v1/products/{id}", s.product)
//	http.ListenAndServe(addr, apikit.RequestID(apikit.PathGuard(mux)))
//
//	func (s *server) product(w http.ResponseWriter, r *http.Request) {
//		p, err := s.store.Product(r.Context(), r.PathValue("id"))
//		if err != nil {
//			apikit.Fail(w, r, err) // no rows 404, refused 503, else 500
//			return
//		}
//		apikit.JSON(w, http.StatusOK, p)
//	}
//
// It depends on no database driver: a driver's error is read through the
// SQLState() method pgx's and lib/pq's errors both have, and through the
// network error underneath a refused connection.
package apikit

import (
	"context"
	"crypto/rand"
	"database/sql"
	"database/sql/driver"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"syscall"
	"time"
)

// The catalogue's codes (the service design's §2.3).
const (
	CodeMalformed   = "MALFORMED_REQUEST"
	CodeValidation  = "VALIDATION_FAILED"
	CodeUnauth      = "UNAUTHENTICATED"
	CodeDenied      = "PERMISSION_DENIED"
	CodeNotFound    = "NOT_FOUND"
	CodeConflict    = "CONFLICT"
	CodeRateLimited = "RATE_LIMITED"
	CodeInternal    = "INTERNAL"
	CodeUnavailable = "UNAVAILABLE"
)

// CodeNotConfigured is a 503 that is not retryable: only the owner's keys change it.
const CodeNotConfigured = "NOT_CONFIGURED"

// Detail is one field's problem inside an error.
type Detail struct {
	Field   string `json:"field,omitempty"`
	Code    string `json:"code"`
	Message string `json:"message,omitempty"`
}

// Error is a failure that already knows its answer. Return one from anywhere
// and Fail writes it as it is.
type Error struct {
	Status  int
	Code    string
	Message string
	Details []Detail
}

func (e *Error) Error() string { return e.Code + ": " + e.Message }

// E makes an Error.
func E(status int, code, message string, details ...Detail) *Error {
	return &Error{Status: status, Code: code, Message: message, Details: details}
}

// NotFound is the 404 every missing or invisible record answers.
func NotFound() *Error { return E(http.StatusNotFound, CodeNotFound, "Not found.") }

// Unauthenticated is the 401 a missing or ended session answers.
func Unauthenticated() *Error {
	return E(http.StatusUnauthorized, CodeUnauth, "Sign in to do this.")
}

// Invalid is the 422 of a value that breaks a rule.
func Invalid(details ...Detail) *Error {
	return E(http.StatusUnprocessableEntity, CodeValidation, "Some values are not valid.", details...)
}

// Fail answers err with the status the contract gives it:
//   - an *Error (anywhere in the chain) as it is;
//   - no rows: 404 NOT_FOUND;
//   - a database that refused the connection, is shutting down, or a pool
//     that is closed: 503 UNAVAILABLE;
//   - a unique key violated: 409 CONFLICT; a CHECK violated: 422;
//   - anything else: 500 INTERNAL, with nothing of err in the answer.
//
// The caller logs err; the answer carries only the request id to find it by.
func Fail(w http.ResponseWriter, r *http.Request, err error) {
	Write(w, r, Classify(err))
}

// Classify is the Error Fail would write for err.
func Classify(err error) *Error {
	var e *Error
	switch {
	case err == nil:
		return E(http.StatusInternalServerError, CodeInternal, "Something went wrong.")
	case errors.As(err, &e):
		return e
	case errors.Is(err, sql.ErrNoRows):
		return NotFound()
	case Unavailable(err):
		return E(http.StatusServiceUnavailable, CodeUnavailable, "The service is unavailable. Try again shortly.")
	}
	switch sqlState(err) {
	case "23505":
		return E(http.StatusConflict, CodeConflict, "That already exists.")
	case "23514":
		return Invalid()
	}
	return E(http.StatusInternalServerError, CodeInternal, "Something went wrong.")
}

// Unavailable reports whether err means the database could not be reached —
// refused, reset, shut down, or a connection the driver gave up on — as
// opposed to a query that reached it and failed, which is INTERNAL.
func Unavailable(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, syscall.ECONNREFUSED) || errors.Is(err, syscall.ECONNRESET) ||
		errors.Is(err, driver.ErrBadConn) || errors.Is(err, sql.ErrConnDone) {
		return true
	}
	var op *net.OpError
	if errors.As(err, &op) && op.Op == "dial" {
		return true
	}
	var dns *net.DNSError
	if errors.As(err, &dns) {
		return true
	}
	state := sqlState(err)
	switch {
	case strings.HasPrefix(state, "08"): // connection exception
		return true
	case state == "57P01", state == "57P02", state == "57P03": // shutting down, crashed, starting
		return true
	case state == "53300": // too many connections
		return true
	}
	// pgxpool and database/sql say a closed pool in words only.
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "closed pool") || strings.Contains(msg, "database is closed")
}

func sqlState(err error) string {
	var s interface{ SQLState() string }
	if errors.As(err, &s) {
		return s.SQLState()
	}
	return ""
}

type envelope struct {
	Error body `json:"error"`
}

type body struct {
	Code      string   `json:"code"`
	Message   string   `json:"message"`
	Details   []Detail `json:"details,omitempty"`
	RequestID string   `json:"request_id,omitempty"`
}

// Write answers e in the envelope, with the request's id.
func Write(w http.ResponseWriter, r *http.Request, e *Error) {
	if e == nil {
		e = Classify(nil)
	}
	id := w.Header().Get(RequestIDHeader)
	if id == "" && r != nil {
		id = r.Header.Get(RequestIDHeader)
	}
	JSON(w, e.Status, envelope{Error: body{Code: e.Code, Message: e.Message, Details: e.Details, RequestID: id}})
}

// JSON writes v as the answer's body with status.
func JSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// MaxBody is the largest JSON body Decode reads.
const MaxBody = 1 << 20

// Decode reads one JSON object from r's body into v and refuses a body that is
// not one, is too large, or carries a field v does not define — 400
// MALFORMED_REQUEST with the field named as UNKNOWN_FIELD. A field the
// contract does not define is refused, never accepted and ignored.
func Decode(w http.ResponseWriter, r *http.Request, v any) *Error {
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, MaxBody))
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		var tooBig *http.MaxBytesError
		var typ *json.UnmarshalTypeError
		switch {
		case errors.As(err, &tooBig):
			return E(http.StatusBadRequest, CodeMalformed, "The request body is too large.")
		case errors.As(err, &typ):
			return E(http.StatusBadRequest, CodeMalformed, "A field has the wrong type.",
				Detail{Field: typ.Field, Code: "INVALID_TYPE"})
		case strings.HasPrefix(err.Error(), "json: unknown field "):
			field := strings.Trim(strings.TrimPrefix(err.Error(), "json: unknown field "), `"`)
			return E(http.StatusBadRequest, CodeMalformed, "The request carries a field this API does not take.",
				Detail{Field: field, Code: "UNKNOWN_FIELD"})
		case errors.Is(err, io.EOF):
			return E(http.StatusBadRequest, CodeMalformed, "The request body is empty.")
		}
		return E(http.StatusBadRequest, CodeMalformed, "The request body is not valid JSON.")
	}
	if dec.More() {
		return E(http.StatusBadRequest, CodeMalformed, "The request body holds more than one JSON value.")
	}
	return nil
}

// HealthTimeout is how long Health waits for the database.
const HealthTimeout = 2 * time.Second

// Health answers 200 {"status":"ok"} when ping succeeds within HealthTimeout,
// else 503 UNAVAILABLE. Pass the pool's Ping (pgxpool.Pool.Ping,
// sql.DB.PingContext), or nil for a backend with no database.
func Health(ping func(context.Context) error) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if ping != nil {
			ctx, cancel := context.WithTimeout(r.Context(), HealthTimeout)
			defer cancel()
			if err := ping(ctx); err != nil {
				Write(w, r, E(http.StatusServiceUnavailable, CodeUnavailable, "The database is not reachable."))
				return
			}
		}
		JSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
}

// RequestIDHeader carries the request id.
const RequestIDHeader = "X-Request-Id"

// RequestID keeps the caller's X-Request-Id when it is a short plain token,
// makes one otherwise, and puts it on the answer and on the request, so every
// error and log line can name it.
func RequestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := r.Header.Get(RequestIDHeader)
		if !plainToken(id) {
			var b [12]byte
			_, _ = rand.Read(b[:])
			id = hex.EncodeToString(b[:])
			r.Header.Set(RequestIDHeader, id)
		}
		w.Header().Set(RequestIDHeader, id)
		next.ServeHTTP(w, r)
	})
}

func plainToken(s string) bool {
	if s == "" || len(s) > 64 {
		return false
	}
	for _, c := range s {
		if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '-' || c == '_') {
			return false
		}
	}
	return true
}

// PathGuard answers 404 NOT_FOUND to a path that tries to leave its route — a
// "." or ".." segment written plainly or percent-encoded, an encoded slash or
// backslash, an empty segment — before http.ServeMux sees it. ServeMux "cleans"
// such a path by REDIRECTING to the cleaned one (301 or 307), so
// /v1/files/..%2Fsecret answered a redirect where the contract says 404, and a
// redirect is an invitation to follow it.
func PathGuard(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if climbs(r.URL) {
			Write(w, r, NotFound())
			return
		}
		next.ServeHTTP(w, r)
	})
}

func climbs(u *url.URL) bool {
	raw := u.EscapedPath()
	lower := strings.ToLower(raw)
	if strings.Contains(lower, "%2f") || strings.Contains(lower, "%5c") || strings.Contains(raw, `\`) {
		return true
	}
	if strings.Contains(raw, "//") {
		return true
	}
	for _, seg := range strings.Split(strings.TrimPrefix(raw, "/"), "/") {
		dec, err := url.PathUnescape(seg)
		if err != nil {
			return true
		}
		if dec == "." || dec == ".." {
			return true
		}
	}
	return false
}
