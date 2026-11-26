package pii

import (
	"slices"
	"strconv"
)

// testCardNumbers are the card numbers payment providers publish for testing, which no card carries: the per-network numbers that most providers share, and Stripe's numbers for the outcomes a payment test needs, such as a decline, an expired card or a 3-D Secure challenge.
var testCardNumbers = map[string]struct{}{
	// One per network.
	"4111111111111111":    {},
	"4242424242424242":    {},
	"4012888888881881":    {},
	"4222222222222":       {},
	"4000056655665556":    {},
	"5555555555554444":    {},
	"5105105105105100":    {},
	"5200828282828210":    {},
	"2223003122003222":    {},
	"378282246310005":     {},
	"371449635398431":     {},
	"378734493671000":     {},
	"6011111111111117":    {},
	"6011000990139424":    {},
	"6011981111111113":    {},
	"30569309025904":      {},
	"38520000023237":      {},
	"3056930009020004":    {},
	"36227206271667":      {},
	"3530111333300000":    {},
	"3566002020360505":    {},
	"6200000000000005":    {},
	"6200000000000047":    {},
	"6205500000000000004": {},
	// Stripe's outcomes.
	"4000000000000002": {},
	"4000000000009995": {},
	"4000000000009987": {},
	"4000000000009979": {},
	"4000000000000069": {},
	"4000000000000127": {},
	"4000000000000119": {},
	"4000000000006975": {},
	"4000000000000101": {},
	"4000000000000077": {},
	"4000000000000341": {},
	"4000000000000259": {},
	"4000000000005423": {},
	"4100000000000019": {},
	"4000002500003155": {},
	"4000002760003184": {},
	"4000008260003178": {},
	"4000000000003220": {},
	"4000000000003063": {},
	"4000000000003055": {},
}

// findCardNumbers finds payment card numbers of the major networks, written in one piece or in groups separated by spaces or dashes: 4111111111111111, 4111 1111 1111 1111, 3782 822463 10005. Each must have its network's prefix and length and a valid Luhn check digit.
func findCardNumbers(text string) []*candidate {
	var candidates []*candidate
	for start := 0; start < len(text); {
		if !isDigit(text[start]) {
			start++
			continue
		}
		if found := cardNumberAt(text, start); found != nil {
			candidates = append(candidates, found)
			start = found.match.End
			continue
		}
		start = skipDigits(text, start)
	}
	return candidates
}

// cardNumberAt reads a card number at start. A number in groups may be followed by more groups that are not part of it, such as a security code, so the longest run of groups that makes a card number is taken.
func cardNumberAt(text string, start int) *candidate {
	if !numberStartsAt(text, start) {
		return nil
	}

	firstEnd := skipDigits(text, start)
	readings := []cardReading{{digits: text[start:firstEnd], end: firstEnd}}
	if firstEnd-start == 4 && firstEnd+1 < len(text) && (text[firstEnd] == ' ' || text[firstEnd] == '-') {
		readings = readCardGroups(text, start, text[firstEnd])
	}

	for _, reading := range slices.Backward(readings) {
		digits, end := reading.digits, reading.end
		if len(digits) < 13 || len(digits) > 19 || !numberEndsAt(text, end) || !hasCardNetwork(digits) || !luhn(digits) {
			continue
		}
		_, isTest := testCardNumbers[digits]
		return newCandidate(KindCardNumber, start, end, isTest)
	}
	return nil
}

// cardReading is a reading of the digits at the start of a card number, up to where they end.
type cardReading struct {
	digits string
	end    int
}

// readCardGroups reads a card number written in groups of three to six digits separated by one separator, up to nineteen digits, and returns the reading after each group.
func readCardGroups(text string, start int, separator byte) []cardReading {
	var readings []cardReading
	digits := ""
	for i := start; ; {
		groupEnd := skipDigits(text, i)
		size := groupEnd - i
		if size < 3 || size > 6 || len(digits)+size > 19 {
			break
		}
		digits += text[i:groupEnd]
		readings = append(readings, cardReading{digits: digits, end: groupEnd})

		if groupEnd+1 >= len(text) || text[groupEnd] != separator || !isDigit(text[groupEnd+1]) {
			break
		}
		i = groupEnd + 1
	}
	return readings
}

// hasCardNetwork reports whether a number of at least thirteen digits has the prefix and length of a card of Visa, Mastercard, American Express, Discover, JCB, Diners Club or UnionPay.
func hasCardNetwork(digits string) bool {
	length := len(digits)
	prefix2, _ := strconv.Atoi(digits[:2])
	prefix3, _ := strconv.Atoi(digits[:3])
	prefix4, _ := strconv.Atoi(digits[:4])

	switch {
	case digits[0] == '4':
		return length == 13 || length == 16 || length == 19
	case 51 <= prefix2 && prefix2 <= 55, 2221 <= prefix4 && prefix4 <= 2720:
		return length == 16
	case prefix2 == 34, prefix2 == 37:
		return length == 15
	case prefix4 == 6011, 644 <= prefix3 && prefix3 <= 649, prefix2 == 65,
		3528 <= prefix4 && prefix4 <= 3589,
		prefix2 == 62:
		return 16 <= length && length <= 19
	case 300 <= prefix3 && prefix3 <= 305, prefix2 == 36, prefix2 == 38, prefix2 == 39:
		return 14 <= length && length <= 19
	default:
		return false
	}
}
