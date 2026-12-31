package main

import (
	"strings"
	"testing"
)

func TestFailureReason(t *testing.T) {
	got := failureReason(&Result{Body: `{"ok":false,"data":{"disk_free_mb":837,"failing":["disk-near-full"]}}`})
	if got != "disk-near-full (837 MB free)" {
		t.Fatalf("got %q", got)
	}
	got = failureReason(&Result{Errors: []string{`request failed: Get "https://x/ready?token=abc": no such host`}})
	if strings.Contains(got, "abc") || !strings.Contains(got, "no such host") {
		t.Fatalf("got %q", got)
	}
	if failureReason(&Result{Body: "<html>"}) != "" {
		t.Fatal("expected empty reason")
	}
}
