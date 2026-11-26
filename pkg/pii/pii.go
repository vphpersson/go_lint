// Package pii finds personal data in text: email addresses, Swedish personal identity and coordination numbers, Swedish phone numbers, IBANs and payment card numbers. It reports only what is checksummed or tightly structured, and leaves out the values set aside for examples and testing, so that what it finds is worth looking at.
package pii

import (
	"cmp"
	"slices"
)

// Kind is a kind of personal data.
type Kind int

const (
	KindIBAN Kind = iota
	KindCardNumber
	KindPersonalIdentityNumber
	KindCoordinationNumber
	KindEmailAddress
	KindPhoneNumber
)

func (k Kind) String() string {
	switch k {
	case KindIBAN:
		return "IBAN"
	case KindCardNumber:
		return "payment card number"
	case KindPersonalIdentityNumber:
		return "Swedish personal identity number"
	case KindCoordinationNumber:
		return "Swedish coordination number"
	case KindEmailAddress:
		return "email address"
	case KindPhoneNumber:
		return "Swedish phone number"
	default:
		return "personal data"
	}
}

// Advice says what to use in place of a value of the kind.
func (k Kind) Advice() string {
	switch k {
	case KindIBAN:
		return "use a documented example, such as GB82 WEST 1234 5698 7654 32"
	case KindCardNumber:
		return "use a test card number, such as 4111 1111 1111 1111"
	case KindPersonalIdentityNumber, KindCoordinationNumber:
		return "use one of Skatteverket's test numbers, whose serial number is 980-999"
	case KindEmailAddress:
		return "use an address at a reserved domain, such as name@example.com"
	case KindPhoneNumber:
		return "use one of PTS's numbers for fiction, such as 070-1740635"
	default:
		return "use made-up data"
	}
}

// Match is one piece of personal data found in a text.
type Match struct {
	Kind Kind
	// Start and End delimit the match in the text, as byte offsets.
	Start int
	End   int
}

// candidate is a match a finder proposes. An exempt candidate is a value set aside for testing or examples: it is not reported, and neither is anything that overlaps it, so that a test number of one kind is not reported as another kind it also reads as.
type candidate struct {
	match  *Match
	exempt bool
}

func newCandidate(kind Kind, start, end int, exempt bool) *candidate {
	return &candidate{match: &Match{Kind: kind, Start: start, End: end}, exempt: exempt}
}

// finders find each kind of personal data, in order of precedence: of two matches that start together, the one found first is kept. The checksummed kinds come before the merely structured, so that a number that is both a valid personal identity number and a mobile number is taken for the former.
var finders = []func(string) []*candidate{
	findIBANs,
	findCardNumbers,
	findPersonalNumbers,
	findEmailAddresses,
	findPhoneNumbers,
}

// Find returns the personal data in a text, in order. Where matches overlap, the one that starts first is kept, and none is kept that overlaps a value set aside for testing.
func Find(text string) []*Match {
	var candidates []*candidate
	var exempt []*Match
	for _, find := range finders {
		for _, found := range find(text) {
			if found.exempt {
				exempt = append(exempt, found.match)
				continue
			}
			candidates = append(candidates, found)
		}
	}

	slices.SortStableFunc(candidates, func(a, b *candidate) int {
		return cmp.Compare(a.match.Start, b.match.Start)
	})

	var matches []*Match
	end := 0
	for _, found := range candidates {
		if found.match.Start < end || slices.ContainsFunc(exempt, found.match.overlaps) {
			continue
		}
		matches = append(matches, found.match)
		end = found.match.End
	}

	return matches
}

func (m *Match) overlaps(other *Match) bool {
	return m.Start < other.End && other.Start < m.End
}
