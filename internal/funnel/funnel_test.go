package funnel

import (
	"strings"
	"testing"
)

func TestAnalyze(t *testing.T) {
	csv := "u1,visit\nu2,visit\nu1,add_cart\nu2,add_cart\nu1,checkout\nu1,pay\n"
	evs, err := ParseEvents(strings.NewReader(csv))
	if err != nil {
		t.Fatal(err)
	}
	stages := Analyze(evs, []string{"visit", "add_cart", "checkout", "pay"})
	if len(stages) != 4 {
		t.Fatalf("got %d stages, want 4", len(stages))
	}
	// visit=2, add_cart=2, checkout=1, pay=1
	want := []struct {
		users   int
		pctPrev float64
		pctFirst float64
	}{
		{2, 100, 100},
		{2, 100, 100},
		{1, 50, 50},
		{1, 100, 50},
	}
	for i, w := range want {
		if stages[i].Users != w.users {
			t.Fatalf("stage %d users = %d, want %d", i, stages[i].Users, w.users)
		}
		if stages[i].PctPrev != w.pctPrev {
			t.Fatalf("stage %d pctPrev = %v, want %v", i, stages[i].PctPrev, w.pctPrev)
		}
		if stages[i].PctFirst != w.pctFirst {
			t.Fatalf("stage %d pctFirst = %v, want %v", i, stages[i].PctFirst, w.pctFirst)
		}
	}
}

func TestAnalyzeMissingStep(t *testing.T) {
	evs, _ := ParseEvents(strings.NewReader("u1,visit\n"))
	stages := Analyze(evs, []string{"visit", "pay"})
	if stages[1].Users != 0 {
		t.Fatalf("missing step should report 0 users, got %d", stages[1].Users)
	}
}

func TestRetention(t *testing.T) {
	csv := "u1,visit,2026-08-01\nu2,visit,2026-08-01\nu1,visit,2026-08-02\nu3,visit,2026-08-02\n"
	evs, err := ParseEvents(strings.NewReader(csv))
	if err != nil {
		t.Fatal(err)
	}
	rows := Retention(evs)
	if len(rows) != 1 {
		t.Fatalf("got %d retention rows, want 1", len(rows))
	}
	// day1 has u1,u2; day2 has u1,u3 -> 1 of 2 returned = 50%
	r := rows[0]
	if r.Active != 2 || r.Returned != 1 {
		t.Fatalf("row = %+v", r)
	}
	if r.Rate != 50 {
		t.Fatalf("rate = %v, want 50", r.Rate)
	}
}

func TestParseEventsStripsBOM(t *testing.T) {
	csv := "\ufeffuser_id,step\nu1,visit\n"
	evs, err := ParseEvents(strings.NewReader(csv))
	if err != nil {
		t.Fatal(err)
	}
	if len(evs) != 1 {
		t.Fatalf("got %d events, want 1 (header with BOM must be skipped)", len(evs))
	}
	if evs[0].UserID != "u1" || evs[0].Step != "visit" {
		t.Fatalf("event = %+v", evs[0])
	}
}

func TestAnalyzeDistinctUsers(t *testing.T) {
	csv := "u1,visit\nu1,visit\nu2,visit\n"
	evs, err := ParseEvents(strings.NewReader(csv))
	if err != nil {
		t.Fatal(err)
	}
	stages := Analyze(evs, []string{"visit"})
	if stages[0].Users != 2 {
		t.Fatalf("visit users = %d, want 2 distinct (u1 counted once)", stages[0].Users)
	}
}

func TestParseEventsEmptyUserID(t *testing.T) {
	_, err := ParseEvents(strings.NewReader("user_id,step\n,visit\n"))
	if err == nil {
		t.Fatal("expected error for empty user_id, got nil")
	}
	if !strings.Contains(err.Error(), "empty user_id") {
		t.Fatalf("err = %v, want empty user_id", err)
	}
}

func TestRetentionRateUsesActiveDay(t *testing.T) {
	// day1: 3 users; day2: 1 returning user -> rate must be 1/3 of day1, not 1/1 of day2
	csv := "u1,visit,2026-08-01\nu2,visit,2026-08-01\nu3,visit,2026-08-01\nu1,visit,2026-08-02\n"
	evs, err := ParseEvents(strings.NewReader(csv))
	if err != nil {
		t.Fatal(err)
	}
	rows := Retention(evs)
	if len(rows) != 1 {
		t.Fatalf("got %d rows, want 1", len(rows))
	}
	r := rows[0]
	if r.Active != 3 || r.Returned != 1 {
		t.Fatalf("row = %+v, want Active=3 Returned=1", r)
	}
	want := float64(1) / float64(3) * 100
	if r.Rate != want {
		t.Fatalf("rate = %v, want %v", r.Rate, want)
	}
}

func TestAnalyzeResultIndependent(t *testing.T) {
	evsA, err := ParseEvents(strings.NewReader("u1,visit\nu2,visit\nu1,pay\n"))
	if err != nil {
		t.Fatal(err)
	}
	evsB, err := ParseEvents(strings.NewReader("u9,visit\n"))
	if err != nil {
		t.Fatal(err)
	}
	a := Analyze(evsA, []string{"visit", "pay"})
	if a[0].Users != 2 || a[1].Users != 1 {
		t.Fatalf("first result = %+v", a)
	}
	_ = Analyze(evsB, []string{"visit", "pay"})
	if a[0].Users != 2 || a[1].Users != 1 {
		t.Fatalf("first Analyze result mutated after second call: %+v", a)
	}
}
