package cmd

import (
	"errors"
	"testing"
)

func TestDetermineApplyOutcome_Pending(t *testing.T) {
	pending := ApplyResult{Pending: true}
	ok := ApplyResult{}
	bad := ApplyResult{Error: errors.New("boom")}

	cases := []struct {
		name string
		in   []ApplyResult
		want int
	}{
		{"single pending", []ApplyResult{pending}, ExitPendingApproval},
		{"pending and applied", []ApplyResult{pending, ok}, ExitPendingApproval},
		{"pending and failed", []ApplyResult{pending, bad}, ExitPartialApply},
		{"all applied", []ApplyResult{ok, ok}, ExitSuccess},
		{"single failed", []ApplyResult{bad}, ExitError},
	}
	for _, c := range cases {
		if got := ExitCodeForOutcome(DetermineApplyOutcome(c.in)); got != c.want {
			t.Errorf("%s: got %d, want %d", c.name, got, c.want)
		}
	}
	if ExitPendingApproval != 7 {
		t.Errorf("ExitPendingApproval = %d, want 7", ExitPendingApproval)
	}
}

func TestGroupApplyExitCode(t *testing.T) {
	pending := GroupApplyResult{Pending: true}
	ok := GroupApplyResult{}
	bad := GroupApplyResult{Error: errors.New("boom")}

	cases := []struct {
		name string
		in   []GroupApplyResult
		want int
	}{
		{"all applied", []GroupApplyResult{ok, ok}, ExitSuccess},
		{"pending only", []GroupApplyResult{pending}, ExitPendingApproval},
		{"pending and applied", []GroupApplyResult{ok, pending}, ExitPendingApproval},
		{"pending and failed", []GroupApplyResult{pending, bad}, ExitPartialApply},
		{"applied and failed", []GroupApplyResult{ok, bad}, ExitPartialApply},
		{"all failed", []GroupApplyResult{bad, bad}, ExitError},
	}
	for _, c := range cases {
		if got := groupApplyExitCode(c.in); got != c.want {
			t.Errorf("%s: got %d, want %d", c.name, got, c.want)
		}
	}
}

func TestPrintGroupApplySummary_PendingCountedSeparately(t *testing.T) {
	out := captureStdout(t, func() {
		printGroupApplySummary("g", []GroupApplyResult{{Pending: true, Action: "pending-approval"}, {Action: "updated"}})
	})
	if !contains(out, "1 succeeded, 1 pending approval, 0 failed") {
		t.Errorf("unexpected summary:\n%s", out)
	}
}

func contains(s, sub string) bool {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}
