package pii

import "strings"

// fictionNumberPrefixes are the series PTS reserves for use in fiction, each a hundred numbers sharing all but the last two digits of the national form: 070-1740605–699 (of which 00–04 are not reserved), 031-3900600–699, 040-6280400–499, 08-46500400–499 and 0980-319200–299.
var fictionNumberPrefixes = []string{"07017406", "03139006", "04062804", "08465004", "09803192"}

// findPhoneNumbers finds Swedish phone numbers. In the international form, +46 or 0046 is followed by the number without its leading zero, in groups separated by spaces or dashes: +46 70 174 06 35, +46 (0)8-465 004 35. In the national form, a mobile number may be written in one piece or in groups, as 0701740635 and 070-174 06 35, while a landline number needs the dash after its area code that sets it apart from other numbers, as 08-465 004 35 and 031-390 06 35.
func findPhoneNumbers(text string) []*candidate {
	var candidates []*candidate
	for start := 0; start < len(text); start++ {
		if found := phoneNumberAt(text, start); found != nil {
			candidates = append(candidates, found)
			start = found.match.End - 1
		}
	}
	return candidates
}

func phoneNumberAt(text string, start int) *candidate {
	if !numberStartsAt(text, start) {
		return nil
	}

	var national string
	var end int
	switch rest := text[start:]; {
	case strings.HasPrefix(rest, "+46"):
		national, end = internationalNumberAt(text, start+len("+46"), false)
	case strings.HasPrefix(rest, "0046"):
		national, end = internationalNumberAt(text, start+len("0046"), true)
	case strings.HasPrefix(rest, "07"):
		national, end = mobileNumberAt(text, start)
	case len(rest) > 1 && rest[0] == '0' && '1' <= rest[1] && rest[1] <= '9':
		national, end = landlineNumberAt(text, start)
	}

	if national == "" || !numberEndsAt(text, end) {
		return nil
	}
	return newCandidate(KindPhoneNumber, start, end, isFictionNumber(national))
}

// internationalNumberAt reads the number that follows the country code, ending at i, and returns it in its national form. It holds the number to the rules of the national form: a mobile number has the mobile prefixes and length, and a landline number written in groups has its area code as the first group. Written in one piece after 0046, which is as much a run of digits as a prefix, only a mobile number is taken.
func internationalNumberAt(text string, i int, afterDoubleZero bool) (string, int) {
	if i < len(text) && (text[i] == ' ' || text[i] == '-') {
		i++
	}
	if strings.HasPrefix(text[i:], "(0)") {
		i += len("(0)")
		if i < len(text) && (text[i] == ' ' || text[i] == '-') {
			i++
		}
	}
	if i == len(text) || text[i] < '1' || text[i] > '9' {
		return "", 0
	}

	groups, end := readDigitGroups(text, i, " -", 9)
	national := "0" + strings.Join(groups, "")
	if len(national) < 8 {
		return "", 0
	}

	if national[1] == '7' {
		if !isMobileNumber(national) {
			return "", 0
		}
		return national, end
	}

	if (afterDoubleZero && len(groups) == 1) || isServiceNumber(national) {
		return "", 0
	}
	if len(groups) > 1 && !isLandlineNumber("0"+groups[0], strings.Join(groups[1:], "")) {
		return "", 0
	}
	return national, end
}

// mobileNumberAt reads a mobile number, 070, 072, 073, 076 or 079 followed by seven digits.
func mobileNumberAt(text string, start int) (string, int) {
	if skipDigits(text, start)-start < 3 {
		return "", 0
	}
	groups, end := readDigitGroups(text, start, " -", 10)
	national := strings.Join(groups, "")
	if !isMobileNumber(national) {
		return "", 0
	}
	return national, end
}

// isMobileNumber reports whether a national number is a mobile number: 070, 072, 073, 076 or 079 followed by seven digits. 071 is for machines, and the other 07 series are for services.
func isMobileNumber(national string) bool {
	return len(national) == 10 && strings.HasPrefix(national, "07") && strings.IndexByte("02369", national[2]) >= 0
}

// landlineNumberAt reads a landline number: an area code of two to four digits, a dash, and a subscriber number in groups separated by spaces.
func landlineNumberAt(text string, start int) (string, int) {
	areaEnd := skipDigits(text, start)
	area := text[start:areaEnd]
	if areaEnd == len(text) || text[areaEnd] != '-' || strings.HasPrefix(area, "07") || isServiceNumber(area) {
		return "", 0
	}

	groups, end := readDigitGroups(text, areaEnd+1, " ", 10-len(area))
	subscriber := strings.Join(groups, "")
	if !isLandlineNumber(area, subscriber) {
		return "", 0
	}
	return area + subscriber, end
}

// isLandlineNumber reports whether an area code and a subscriber number make a landline number, eight to ten digits in all. Stockholm's 08 is the only two-digit area code. A subscriber number has at least five digits and does not start with 0, the trunk prefix, so that a time range such as 0600-1400 is not taken for one.
func isLandlineNumber(area, subscriber string) bool {
	if len(area) < 2 || len(area) > 4 || len(area) == 2 && area != "08" {
		return false
	}
	length := len(area) + len(subscriber)
	return len(subscriber) >= 5 && subscriber[0] != '0' && 8 <= length && length <= 10
}

// isServiceNumber reports whether a number, or an area code, is in the freephone 020 or premium-rate 0900 series, which are not anyone's.
func isServiceNumber(national string) bool {
	return strings.HasPrefix(national, "020") || strings.HasPrefix(national, "0900")
}

// isFictionNumber reports whether a number, in its national form, is one PTS reserves for fiction.
func isFictionNumber(national string) bool {
	if len(national) != 10 {
		return false
	}
	for _, prefix := range fictionNumberPrefixes {
		if strings.HasPrefix(national, prefix) {
			return prefix != "07017406" || national[8:] >= "05"
		}
	}
	return false
}
