package sanitize

import (
	"fmt"
	"strings"
)

// Masker hides what Sanitize redacts, and can put it back. Use it for text that leaves
// the server and comes back as something the user keeps.
type Masker struct {
	values []masked
}

type masked struct {
	token string
	value string
}

// Mask replaces each sensitive value with a numbered token. The same value always gets
// the same token.
func (m *Masker) Mask(text string) string {
	for _, r := range rules {
		text = r.re.ReplaceAllStringFunc(text, func(match string) string {
			// Keep the label of rules that only redact the digits after it.
			value := match
			if r.token == "" {
				value = reLabelDigits.FindString(match)
			}
			return strings.Replace(match, value, m.tokenFor(r.kind, value), 1)
		})
	}
	return text
}

// Unmask puts the original values back.
func (m *Masker) Unmask(text string) string {
	for _, v := range m.values {
		text = strings.ReplaceAll(text, v.token, v.value)
	}
	return text
}

func (m *Masker) tokenFor(kind string, value string) string {
	for _, v := range m.values {
		if v.value == value {
			return v.token
		}
	}
	token := fmt.Sprintf("[%s-%d]", kind, len(m.values)+1)
	m.values = append(m.values, masked{token: token, value: value})
	return token
}
