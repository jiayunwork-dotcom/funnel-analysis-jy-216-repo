// Command funnel-analysis builds an ordered conversion funnel and an optional
// next-day retention view from an e-commerce event CSV
// (columns: user_id, step[, day]).
package main

import (
	"flag"
	"fmt"
	"os"
	"strings"

	"funnel-analysis/internal/funnel"
)

func main() {
	in := flag.String("in", "", "event CSV file (columns: user_id, step[, day]) (required)")
	steps := flag.String("steps", "", "ordered funnel steps, comma-separated (required)")
	retention := flag.Bool("retention", false, "also print next-day retention")
	out := flag.String("out", "", "output file; empty writes to stdout")
	flag.Parse()

	if *in == "" {
		fatal("missing required -in (event CSV)")
	}
	if strings.TrimSpace(*steps) == "" {
		fatal("missing required -steps (e.g. -steps visit,add_cart,checkout,pay)")
	}
	stepList := splitCSV(*steps)

	f, err := os.Open(*in)
	if err != nil {
		fatal("open %q: %v", *in, err)
	}
	defer f.Close()

	evs, err := funnel.ParseEvents(f)
	if err != nil {
		fatal("parse %q: %v", *in, err)
	}

	stages := funnel.Analyze(evs, stepList)
	var b strings.Builder
	fmt.Fprintf(&b, "Funnel (%d events, %d steps)\n", len(evs), len(stages))
	fmt.Fprintf(&b, "%-12s %8s %10s %10s\n", "STEP", "USERS", "%PREV", "%FIRST")
	fmt.Fprintf(&b, "%s\n", strings.Repeat("-", 44))
	for _, s := range stages {
		fmt.Fprintf(&b, "%-12s %8d %9.1f%% %9.1f%%\n", s.Step, s.Users, s.PctPrev, s.PctFirst)
	}

	if *retention {
		rows := funnel.Retention(evs)
		fmt.Fprintf(&b, "\nNext-day retention\n")
		fmt.Fprintf(&b, "%-12s %8s %-12s %8s %8s\n", "DAY", "ACTIVE", "NEXT_DAY", "RETURN", "RATE")
		fmt.Fprintf(&b, "%s\n", strings.Repeat("-", 52))
		for _, r := range rows {
			fmt.Fprintf(&b, "%-12s %8d %-12s %8d %7.1f%%\n", r.Day, r.Active, r.NextDay, r.Returned, r.Rate)
		}
	}

	if *out == "" {
		fmt.Print(b.String())
	} else if err := os.WriteFile(*out, []byte(b.String()), 0o644); err != nil {
		fatal("write %q: %v", *out, err)
	}
}

func splitCSV(s string) []string {
	var out []string
	for _, p := range strings.Split(s, ",") {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

func fatal(format string, a ...interface{}) {
	fmt.Fprintf(os.Stderr, "funnel-analysis: "+format+"\n", a...)
	os.Exit(1)
}
