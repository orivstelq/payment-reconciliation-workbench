package httpapi

import "testing"

func TestJournalSpreadsheetText(t *testing.T) {
	for _, prefix := range []string{"=", "+", "-", "@", "\n", "\t", "\r", "  =", "\ufeff+"} {
		if got := csvField(prefix + "synthetic"); got != "'"+prefix+"synthetic" {
			t.Errorf("unescaped %q", prefix)
		}
	}
	if csvField("receivable") != "receivable" {
		t.Fatal("changed safe code")
	}
}
