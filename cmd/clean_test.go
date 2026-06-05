package cmd

import (
	"strings"
	"testing"

	"tg-cleaner/internal/actions"
)

func TestBuildFilterStringAppendsExtras(t *testing.T) {
	got := buildFilterString("dm", "name", "--deleted")
	want := "--type=dm name --deleted"
	if got != want {
		t.Fatalf("buildFilterString = %q, want %q", got, want)
	}
}

func TestBuildFilterStringSkipsEmptyExtras(t *testing.T) {
	got := buildFilterString("", "", "")
	if got != "" {
		t.Fatalf("buildFilterString = %q, want empty", got)
	}
}

func TestBulkSummaryLineRealRun(t *testing.T) {
	got := bulkSummaryLine(actions.Delete(), actions.Result{OK: 1466}, false)
	if !strings.HasPrefix(got, "Succeeded: 1466") {
		t.Fatalf("real-run summary = %q, want it to start with Succeeded", got)
	}
	if strings.Contains(got, "DRY-RUN") || strings.Contains(got, "Would") {
		t.Fatalf("real-run summary must not mention dry-run: %q", got)
	}
}

func TestBulkSummaryLineDryRunNeverSaysSucceeded(t *testing.T) {
	got := bulkSummaryLine(actions.Delete(), actions.Result{OK: 1466}, true)
	if strings.Contains(got, "Succeeded") {
		t.Fatalf("dry-run summary must not say Succeeded (the bug): %q", got)
	}
	if !strings.Contains(got, "DRY-RUN") {
		t.Fatalf("dry-run summary must flag DRY-RUN: %q", got)
	}
	if !strings.Contains(got, "Would delete: 1466") {
		t.Fatalf("dry-run summary should read as a preview: %q", got)
	}
}
