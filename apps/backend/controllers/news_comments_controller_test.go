package controllers

import (
	"strings"
	"testing"
)

func TestCleanComment(t *testing.T) {
	if _, err := cleanComment("   "); err == nil {
		t.Error("blank comment accepted")
	}
	if got, err := cleanComment("  halo  "); err != nil || got != "halo" {
		t.Errorf("trim: got %q, %v", got, err)
	}
	if _, err := cleanComment(strings.Repeat("é", maxCommentRunes)); err != nil {
		t.Errorf("max length rejected: %v", err)
	}
	if _, err := cleanComment(strings.Repeat("a", maxCommentRunes+1)); err == nil {
		t.Error("overlong comment accepted")
	}
}
