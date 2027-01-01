package sanitize_test

import (
	"strings"
	"testing"

	"github.com/casebrophy/planner/business/sdk/sanitize"
)

func TestMaskerRoundTrip(t *testing.T) {
	const text = "Call 555-123-4567 or 555-987-6543, then 555-123-4567 again. SSN 123-45-6789, routing number 123456789, account 12345678."

	var m sanitize.Masker
	masked := m.Mask(text)

	for _, value := range []string{"555-123-4567", "555-987-6543", "123-45-6789", "123456789", "12345678"} {
		if strings.Contains(masked, value) {
			t.Errorf("%s was not hidden in %q", value, masked)
		}
	}
	if got := sanitize.Sanitize(masked); len(got.Findings) != 0 {
		t.Errorf("expected nothing left to redact, got %+v", got.Findings)
	}
	if !strings.Contains(masked, "routing number [") {
		t.Errorf("expected the label to be kept, got %q", masked)
	}
	if n := strings.Count(masked, "[PHONE-"); n != 3 {
		t.Errorf("expected 3 phone tokens, got %d in %q", n, masked)
	}
	if got := m.Unmask(masked); got != text {
		t.Errorf("expected the original text back, got %q", got)
	}
}
