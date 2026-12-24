package habits

import (
	"time"

	"github.com/ThanhNV121097/project-3a5d2e9d/backend/internal/bizclock"
)

// Nothing here is omitempty: a 0 and an empty list are part of the answer.

type figures struct {
	Meetups   int   `json:"meetups"`
	TimesPaid int   `json:"times_paid"`
	YouOwe    int64 `json:"you_owe"`
	OwedToYou int64 `json:"owed_to_you"`
}

type cell struct {
	Day   int    `json:"day"`
	Part  string `json:"part"`
	Count int    `json:"count"`
}

type drink struct {
	Name string `json:"name"`
	Cups int    `json:"cups"`
}

type venue struct {
	Venue  string `json:"venue"`
	Name   string `json:"name"`
	Visits int    `json:"visits"`
}

type owed struct {
	Meetup string `json:"meetup"`
	Title  string `json:"title"`
	Payer  string `json:"payer"`
	Amount int64  `json:"amount"`
}

type owedBy struct {
	Meetup string `json:"meetup"`
	Title  string `json:"title"`
	Person string `json:"person"`
	Amount int64  `json:"amount"`
}

type past struct {
	Meetup        string `json:"meetup"`
	Date          string `json:"date"`
	Title         string `json:"title"`
	Venue         string `json:"venue"`
	VenueName     string `json:"venue_name"`
	PeopleCount   int    `json:"people_count"`
	BillTotal     int64  `json:"bill_total"`
	StillOweCount int    `json:"still_owe_count"`
}

// Stats is the answer of GET /v1/habits.
type Stats struct {
	Person     string   `json:"person"`
	Figures    figures  `json:"figures"`
	FreeGrid   []cell   `json:"free_grid"`
	TopDrinks  []drink  `json:"top_drinks"`
	TopVenues  []venue  `json:"top_venues"`
	YouOwe     []owed   `json:"you_owe"`
	OwedToYou  []owedBy `json:"owed_to_you"`
	History    []past   `json:"history"`
}

var parts = [3]string{"MORNING", "AFTERNOON", "EVENING"}

// fillGrid is the 21 cells, Monday to Sunday by part of the day, each with its
// count or 0. counts is keyed by day*3+part.
func fillGrid(counts map[int]int) []cell {
	out := make([]cell, 0, 21)
	for day := 0; day < 7; day++ {
		for part, name := range parts {
			out = append(out, cell{Day: day, Part: name, Count: counts[day*3+part]})
		}
	}
	return out
}

// moment writes an instant with the business's offset, never Z.
func moment(t time.Time) string { return t.In(bizclock.Zone()).Format(time.RFC3339) }
