package pii

import "strings"

func isDigit(b byte) bool {
	return '0' <= b && b <= '9'
}

func isUpper(b byte) bool {
	return 'A' <= b && b <= 'Z'
}

func isLetter(b byte) bool {
	return 'a' <= b && b <= 'z' || isUpper(b)
}

func isAlphanumeric(b byte) bool {
	return isLetter(b) || isDigit(b)
}

// isWordByte reports whether a byte belongs to a word, counting the bytes of non-ASCII characters as letters.
func isWordByte(b byte) bool {
	return isAlphanumeric(b) || b == '_' || b >= 0x80
}

func skipDigits(text string, i int) int {
	for i < len(text) && isDigit(text[i]) {
		i++
	}
	return i
}

// numberStartsAt reports whether a number may start at i: not inside a word, and not continuing a number written with dots, dashes or a sign.
func numberStartsAt(text string, i int) bool {
	if i == 0 {
		return true
	}
	previous := text[i-1]
	return !isWordByte(previous) && strings.IndexByte(".-+", previous) < 0
}

// numberEndsAt reports whether a number may end at i: not inside a word, and not followed by more of a number written with dots or dashes.
func numberEndsAt(text string, i int) bool {
	if i == len(text) {
		return true
	}
	next := text[i]
	if isWordByte(next) {
		return false
	}
	return strings.IndexByte(".-", next) < 0 || i+1 == len(text) || !isDigit(text[i+1])
}

// readDigitGroups reads up to limit digits at i, in groups separated by one byte of separators. It stops before a group that would take it past the limit, and returns the groups read and where they end.
func readDigitGroups(text string, i int, separators string, limit int) ([]string, int) {
	var groups []string
	count := 0
	end := i
	for j := i; ; {
		groupEnd := skipDigits(text, j)
		if groupEnd == j || count+groupEnd-j > limit {
			break
		}
		groups = append(groups, text[j:groupEnd])
		count += groupEnd - j
		end = groupEnd

		if groupEnd+1 >= len(text) || strings.IndexByte(separators, text[groupEnd]) < 0 || !isDigit(text[groupEnd+1]) {
			break
		}
		j = groupEnd + 1
	}
	return groups, end
}

// luhn reports whether a string of digits ends in a valid Luhn check digit, as personal identity and card numbers do.
func luhn(digits string) bool {
	sum := 0
	double := false
	for i := len(digits) - 1; i >= 0; i-- {
		digit := int(digits[i] - '0')
		if double {
			digit *= 2
			if digit > 9 {
				digit -= 9
			}
		}
		sum += digit
		double = !double
	}
	return sum%10 == 0
}
