package manager

import (
	"strings"
	"testing"
	"time"
)

func TestRestartDueDaily(t *testing.T) {
	day := func(hh, mm int) time.Time { return time.Date(2026, 11, 25, hh, mm, 0, 0, time.Local) }
	yesterday := day(3, 0).Add(-24 * time.Hour)
	const today = "2026-11-25"
	cases := []struct {
		name      string
		now       time.Time
		since     time.Time
		players   int
		onlyEmpty bool
		lastDay   string
		restart   bool
		mark      bool
		wait      bool
	}{
		{"before the time", day(5, 59), yesterday, 0, true, "", false, false, false},
		{"at the time, empty", day(6, 0), yesterday, 0, true, "", true, true, false},
		{"at the time, players: waits", day(6, 0), yesterday, 3, true, "", false, false, true},
		{"5 h 59 later, players: still waits", day(11, 59), yesterday, 3, true, "", false, false, true},
		{"empties while waiting", day(9, 30), yesterday, 0, true, "", true, true, false},
		{"6 h later, players: warned and restarted", day(12, 0), yesterday, 3, true, "", true, true, false},
		{"6 h 30 later, players: restarted", day(12, 30), yesterday, 3, true, "", true, true, false},
		{"not only when empty: at once", day(6, 0), yesterday, 3, false, "", true, true, false},
		{"done today", day(8, 0), yesterday, 0, true, today, false, false, false},
		{"started after the time", day(8, 0), day(7, 0), 0, true, "", false, true, false},
		{"manager not watching then: tomorrow", day(19, 0), yesterday, 3, true, "", false, true, false},
	}
	for _, c := range cases {
		r := restartDue("daily", "06:00", c.onlyEmpty, c.now, c.since, c.players, c.lastDay)
		if (r.reason != "") != c.restart || (r.markDay == today) != c.mark || !r.waitUntil.IsZero() != c.wait {
			t.Errorf("%s: got %+v", c.name, r)
		}
		if c.wait && !r.waitUntil.Equal(day(12, 0)) {
			t.Errorf("%s: waits until %v, want 12:00", c.name, r.waitUntil)
		}
	}
	r := restartDue("daily", "06:00", true, day(12, 0), yesterday, 2, "")
	if !strings.Contains(r.reason, "2 player(s)") || !strings.Contains(r.reason, "6 h") {
		t.Errorf("reason: %q", r.reason)
	}
}

func TestRestartDueAuto(t *testing.T) {
	since := time.Date(2026, 11, 23, 12, 0, 0, 0, time.Local)
	at := func(h time.Duration) time.Time { return since.Add(h * time.Hour) }
	cases := []struct {
		name      string
		now       time.Time
		players   int
		onlyEmpty bool
		restart   bool
		wait      bool
	}{
		{"23 h", at(23), 0, true, false, false},
		{"24 h, empty", at(24), 0, true, true, false},
		{"24 h, players: waits", at(24), 4, true, false, true},
		{"29 h, players: still waits", at(29), 4, true, false, true},
		{"30 h, players: warned and restarted", at(30), 4, true, true, false},
		{"54 h, players: restarted", at(54), 4, true, true, false},
		{"24 h, not only when empty", at(24), 4, false, true, false},
	}
	for _, c := range cases {
		r := restartDue("auto", "06:00", c.onlyEmpty, c.now, since, c.players, "")
		if (r.reason != "") != c.restart || !r.waitUntil.IsZero() != c.wait || r.markDay != "" {
			t.Errorf("%s: got %+v", c.name, r)
		}
		if c.wait && !r.waitUntil.Equal(at(30)) {
			t.Errorf("%s: waits until %v, want 30 h", c.name, r.waitUntil)
		}
	}
	if r := restartDue("never", "06:00", true, at(100), since, 4, ""); r != (restartPlan{}) {
		t.Errorf("never: %+v", r)
	}
}
