// Package funnel analyzes e-commerce user-behavior event logs: it builds an
// ordered conversion funnel (distinct users reaching each step) and a simple
// next-day retention view from day-keyed events.
package funnel

import (
	"encoding/csv"
	"fmt"
	"io"
	"sort"
	"strings"
)

// Event is one user action. Day is an optional sortable day key (e.g.
// "2026-08-16") used only for retention analysis.
type Event struct {
	UserID string
	Step   string
	Day    string
}

// ParseEvents reads a CSV with columns: user_id, step[, day].
func ParseEvents(r io.Reader) ([]Event, error) {
	cr := csv.NewReader(r)
	cr.FieldsPerRecord = -1
	cr.TrimLeadingSpace = true
	recs, err := cr.ReadAll()
	if err != nil {
		return nil, err
	}
	evs := make([]Event, 0, len(recs))
	for ri, rec := range recs {
		if len(rec) > 0 && strings.EqualFold(rec[0], "user_id") {
			continue // skip CSV header
		}
		switch len(rec) {
		case 0:
			continue
		default:
			if strings.TrimSpace(rec[0]) == "" {
				return nil, fmt.Errorf("empty user_id on row %d", ri+1)
			}
			switch len(rec) {
			case 1:
				evs = append(evs, Event{UserID: rec[0]})
			case 2:
				evs = append(evs, Event{UserID: rec[0], Step: rec[1]})
			default:
				evs = append(evs, Event{UserID: rec[0], Step: rec[1], Day: rec[2]})
			}
		}
	}
	return evs, nil
}

// Stage is one step of the funnel.
type Stage struct {
	Step     string
	Users    int
	PctPrev  float64 // conversion from the previous step
	PctFirst float64 // conversion from the first step
}

// Analyze returns funnel stages in the order given by steps. Steps absent from
// the data are reported with zero users; the requested order is always kept.
func Analyze(evs []Event, steps []string) []Stage {
	stepUsers := make(map[string]map[string]bool)
	for _, e := range evs {
		if e.Step == "" {
			continue
		}
		if stepUsers[e.Step] == nil {
			stepUsers[e.Step] = make(map[string]bool)
		}
		stepUsers[e.Step][e.UserID] = true
	}

	stages := make([]Stage, 0, len(steps))
	firstUsers := 0
	for i, s := range steps {
		n := len(stepUsers[s])
		st := Stage{Step: s, Users: n, PctPrev: 100, PctFirst: 100}
		if i == 0 {
			firstUsers = n
		}
		if firstUsers > 0 {
			st.PctFirst = float64(n) / float64(firstUsers) * 100
		}
		if i > 0 {
			prev := len(stepUsers[steps[i-1]])
			if prev > 0 {
				st.PctPrev = float64(n) / float64(prev) * 100
			}
		}
		stages = append(stages, st)
	}
	return stages
}

// RetRow is one day's retention measurement.
type RetRow struct {
	Day      string
	Active   int
	NextDay  string
	Returned int
	Rate     float64 // percent of Day's users who also appear on NextDay
}

// Retention computes, for each day, the fraction of its active users who
// return on the next distinct day in sorted order. Days must be sortable
// strings (e.g. ISO dates) so "next day" is the lexicographically following
// unique day key.
func Retention(evs []Event) []RetRow {
	dayUsers := make(map[string]map[string]bool)
	for _, e := range evs {
		if e.Day == "" {
			continue
		}
		if dayUsers[e.Day] == nil {
			dayUsers[e.Day] = make(map[string]bool)
		}
		dayUsers[e.Day][e.UserID] = true
	}
	days := make([]string, 0, len(dayUsers))
	for d := range dayUsers {
		days = append(days, d)
	}
	sort.Strings(days)

	rows := make([]RetRow, 0, len(days))
	for i, d := range days {
		if i+1 >= len(days) {
			break
		}
		next := days[i+1]
		cur := dayUsers[d]
		nxt := dayUsers[next]
		ret := 0
		for u := range cur {
			if nxt[u] {
				ret++
			}
		}
		rate := 0.0
		if len(cur) > 0 {
			rate = float64(ret) / float64(len(cur)) * 100
		}
		rows = append(rows, RetRow{Day: d, Active: len(cur), NextDay: next, Returned: ret, Rate: rate})
	}
	return rows
}
