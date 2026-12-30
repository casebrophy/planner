package ingestbus

import "testing"

func TestReadableEmail(t *testing.T) {
	t.Parallel()

	raw := "From: a@example.com\r\nTo: b@example.com\r\nSubject: Boiler service\r\nContent-Type: text/plain\r\n\r\nTuesday at nine.\r\n"
	if got, want := readableEmail(raw), "Boiler service\n\nTuesday at nine."; got != want {
		t.Errorf("expected %q, got %q", want, got)
	}

	// Anything without a readable body is kept as it arrived.
	empty := "Subject: Hi\r\n\r\n"
	if got := readableEmail(empty); got != empty {
		t.Errorf("expected the raw message, got %q", got)
	}
}
