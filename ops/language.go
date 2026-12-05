package ops

import "golang.org/x/text/language"

// Language is the primary language subtag of a BCP 47 tag (RFC 5646 section 2.2.1) as the dates and the collation
// resolve it, the unit their packages are split by; "und" for a tag that does not parse.
func Language(tag string) string {
	t, _ := language.Parse(tag)
	b, _, _ := t.Raw()
	return b.String()
}
