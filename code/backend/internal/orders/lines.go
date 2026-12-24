package orders

import (
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/ThanhNV121097/project-3a5d2e9d/backend/internal/apikit"
)

const (
	maxLines  = 20
	maxCups   = 20
	maxNote   = 50
	maxPerson = 30
)

var (
	sugars = []int64{0, 30, 50, 70, 100}
	ices   = []string{"none", "less", "regular", "hot"}

	// What a visitor's cart may carry besides its fields: the server sets
	// these itself, so they are accepted and ignored (never trusted).
	serverSet = []string{"id", "price", "source", "_source", "created_at", "updated_at"}
	lineKeys  = []string{"item", "size", "sugar", "ice", "note", "qty"}
)

func d(field, code, msg string) apikit.Detail { return apikit.Detail{Field: field, Code: code, Message: msg} }

// line is one cup choice of a cart, checked.
type line struct {
	At    int // where the first of its cups stood in the body, for the field a refusal names
	Item  string
	Size  string
	Sugar int64
	Ice   string
	Note  string
	Qty   int64
}

func (l line) key() string {
	return fmt.Sprintf("%s|%s|%d|%s|%s", l.Item, l.Size, l.Sugar, l.Ice, l.Note)
}

// cart is a checked body: the lines are merged, so a choice appears once.
type cart struct {
	meetup, person string
	lines          []line
}

func malformed(msg string, details ...apikit.Detail) *apikit.Error {
	return apikit.E(http.StatusBadRequest, apikit.CodeMalformed, msg, details...)
}

// checkPerson trims a name and says what is wrong with it.
func checkPerson(raw, field string) (string, []apikit.Detail) {
	name := strings.TrimSpace(raw)
	switch n := utf8.RuneCountInString(name); {
	case n == 0:
		return name, []apikit.Detail{d(field, "REQUIRED", "Give your name.")}
	case n > maxPerson:
		return name, []apikit.Detail{d(field, "TOO_LONG", fmt.Sprintf("At most %d characters.", maxPerson))}
	case strings.ContainsFunc(name, unicode.IsControl):
		return name, []apikit.Detail{d(field, "INVALID_FORMAT", "A name holds no control characters.")}
	}
	return name, nil
}

// text reads a string field; a value of another JSON type is recorded in wrong.
func text(m map[string]any, key, field string, wrong *[]apikit.Detail) (s string, present bool) {
	v, ok := m[key]
	if !ok || v == nil {
		return "", false
	}
	s, isText := v.(string)
	if !isText {
		*wrong = append(*wrong, d(field, "INVALID_TYPE", "Give text."))
		return "", false
	}
	return s, true
}

func whole(m map[string]any, key, field string, wrong *[]apikit.Detail) (n int64, present bool) {
	v, ok := m[key]
	if !ok || v == nil {
		return 0, false
	}
	num, isNum := v.(json.Number)
	if isNum {
		var err error
		if n, err = num.Int64(); err == nil {
			return n, true
		}
	}
	*wrong = append(*wrong, d(field, "INVALID_TYPE", "Give a whole number."))
	return 0, false
}

// parseCart checks a body with no database: the add form (meetup, person and
// lines) or the replacement (lines alone). A field the contract does not define
// is a 400; every other problem is a 422 and all of them are returned together.
func parseCart(b map[string]any, add bool) (*cart, error) {
	v, present := b["lines"]
	arr, isList := v.([]any)
	if present && v != nil && !isList {
		return nil, malformed("A field has the wrong type.", d("lines", "INVALID_TYPE", "Give a list."))
	}
	if len(arr) == 0 {
		return nil, apikit.Invalid(d("lines", "REQUIRED", "Send 1 to 20 lines."))
	}

	var unknown, wrong []apikit.Detail
	for k := range b {
		switch {
		case k == "lines", add && (k == "meetup" || k == "person"), add && slices.Contains(serverSet, k):
		default:
			unknown = append(unknown, d(k, "UNKNOWN_FIELD", "This request does not take that field."))
		}
	}
	rows := make([]map[string]any, len(arr))
	for i, e := range arr {
		m, ok := e.(map[string]any)
		if !ok {
			wrong = append(wrong, d(fmt.Sprintf("lines[%d]", i), "INVALID_TYPE", "A line is an object."))
			continue
		}
		rows[i] = m
		for k := range m {
			if !slices.Contains(lineKeys, k) && !(add && slices.Contains(serverSet, k)) {
				unknown = append(unknown, d(fmt.Sprintf("lines[%d].%s", i, k), "UNKNOWN_FIELD", "This request does not take that field."))
			}
		}
	}
	if len(unknown) > 0 {
		sort.Slice(unknown, func(i, j int) bool { return unknown[i].Field < unknown[j].Field })
		return nil, malformed("The request carries a field this API does not take.", unknown...)
	}

	out := &cart{}
	var bad []apikit.Detail
	if add {
		meetup, _ := text(b, "meetup", "meetup", &wrong)
		person, _ := text(b, "person", "person", &wrong)
		if out.meetup = strings.TrimSpace(meetup); out.meetup == "" {
			bad = append(bad, d("meetup", "REQUIRED", "Say which meetup this is for."))
		}
		var more []apikit.Detail
		out.person, more = checkPerson(person, "person")
		bad = append(bad, more...)
	}

	type parsed struct {
		l     line
		field string
	}
	lines := make([]parsed, 0, len(rows))
	for i, m := range rows {
		if m == nil {
			continue
		}
		f := func(name string) string { return fmt.Sprintf("lines[%d].%s", i, name) }
		item, _ := text(m, "item", f("item"), &wrong)
		size, hasSize := text(m, "size", f("size"), &wrong)
		ice, hasIce := text(m, "ice", f("ice"), &wrong)
		note, _ := text(m, "note", f("note"), &wrong)
		sugar, hasSugar := whole(m, "sugar", f("sugar"), &wrong)
		qty, hasQty := whole(m, "qty", f("qty"), &wrong)
		l := line{At: i, Item: strings.TrimSpace(item), Size: size, Sugar: sugar, Ice: ice, Note: strings.TrimSpace(note), Qty: qty}
		if l.Item == "" {
			bad = append(bad, d(f("item"), "REQUIRED", "Pick a drink."))
		}
		switch {
		case !hasSize:
			bad = append(bad, d(f("size"), "REQUIRED", "Pick a size."))
		case size != "M" && size != "L":
			bad = append(bad, d(f("size"), "NOT_ALLOWED", "Pick M or L."))
		}
		switch {
		case !hasSugar:
			bad = append(bad, d(f("sugar"), "REQUIRED", "Pick a sugar level."))
		case !slices.Contains(sugars, sugar):
			bad = append(bad, d(f("sugar"), "NOT_ALLOWED", "Pick 0, 30, 50, 70 or 100."))
		}
		switch {
		case !hasIce:
			bad = append(bad, d(f("ice"), "REQUIRED", "Pick an ice choice."))
		case !slices.Contains(ices, ice):
			bad = append(bad, d(f("ice"), "NOT_ALLOWED", "Pick none, less, regular or hot."))
		}
		switch {
		case utf8.RuneCountInString(l.Note) > maxNote:
			bad = append(bad, d(f("note"), "TOO_LONG", fmt.Sprintf("At most %d characters.", maxNote)))
		case strings.ContainsFunc(l.Note, unicode.IsControl):
			bad = append(bad, d(f("note"), "INVALID_FORMAT", "A note holds no control characters."))
		}
		switch {
		case !hasQty:
			bad = append(bad, d(f("qty"), "REQUIRED", "Say how many cups."))
		case qty < 1 || qty > maxCups:
			bad = append(bad, d(f("qty"), "OUT_OF_RANGE", fmt.Sprintf("Give 1 to %d cups.", maxCups)))
		}
		lines = append(lines, parsed{l, f("qty")})
	}
	if len(wrong) > 0 {
		return nil, malformed("A field has the wrong type.", wrong...)
	}
	if len(arr) > maxLines {
		bad = append(bad, d("lines", "TOO_MANY", fmt.Sprintf("At most %d lines.", maxLines)))
	}
	if len(bad) > 0 {
		return nil, apikit.Invalid(bad...)
	}

	at := map[string]int{}
	for _, p := range lines {
		if i, ok := at[p.l.key()]; ok {
			out.lines[i].Qty += p.l.Qty
			if out.lines[i].Qty > maxCups {
				return nil, apikit.Invalid(d(p.field, "OUT_OF_RANGE", fmt.Sprintf("Give 1 to %d cups.", maxCups)))
			}
			continue
		}
		at[p.l.key()] = len(out.lines)
		out.lines = append(out.lines, p.l)
	}
	return out, nil
}
