package controllers

import (
	"strings"
	"testing"
)

func TestTombstoneEmailIsUnpredictable(t *testing.T) {
	const id = "aaaaaaaaaaaaaaaaaaaaaaaa"
	a, err := tombstoneEmail(id)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := tombstoneEmail(id)
	if a == b {
		t.Fatalf("tombstone email is predictable: %q", a)
	}
	if !strings.HasSuffix(a, "@deleted.invalid") || !isReservedEmail(a) {
		t.Fatalf("tombstone %q not in the reserved domain", a)
	}
}

func TestIsReservedEmail(t *testing.T) {
	for _, e := range []string{"x@deleted.invalid", " X@Deleted.Invalid "} {
		if !isReservedEmail(e) {
			t.Errorf("%q should be reserved", e)
		}
	}
	for _, e := range []string{"deleted_x@malanghub.com", "x@notdeleted.invalid.com", "a@gmail.com"} {
		if isReservedEmail(e) {
			t.Errorf("%q should not be reserved", e)
		}
	}
}
