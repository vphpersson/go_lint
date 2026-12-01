package pii

import "strconv"

// goTimeLayouts are Go's reference time written as compact layouts in the orders a date is commonly written in: 06-01-02, 02-01-06 and 01-02-06, each followed by 15:04. They are valid dates with valid check digits, and are written as layouts far more often than as anyone's number.
var goTimeLayouts = map[string]struct{}{
	"0601021504": {},
	"0201061504": {},
	"0102061504": {},
}

// specimenNumbers are the numbers of the specimen documents Swedish authorities publish, which a test of reading such a document cannot do without: 820821-2384 is Svea Specimen's, of the Polisen specimen passport, whose machine-readable zone carries it as 198208212384.
var specimenNumbers = map[string]struct{}{
	"8208212384": {},
}

// unissuedSerial is the serial number Skatteverket never issues: they run from 001.
const unissuedSerial = 0

// testSerialStart is where the serial numbers Skatteverket keeps for testing and training begin; they run to 999. Skatteverket takes them into use only for the few birth dates whose other serial numbers have run out, so a number in the range is a test number in practice.
const testSerialStart = 980

// personalNumberStatus is what the digits of a personal number turn out to be.
type personalNumberStatus int

const (
	personalNumberInvalid personalNumberStatus = iota
	// personalNumberExempt is a valid number that names no one: a test number, a specimen's, an unissued one or a time layout.
	personalNumberExempt
	personalNumberValid
)

// findPersonalNumbers finds Swedish personal identity numbers and coordination numbers, written with ten or twelve digits, with or without the separator: 811218-9876, 8112189876, 19811218-9876, 198112189876. The separator is a plus for those aged a hundred or more. A coordination number adds 60 to the day of birth.
func findPersonalNumbers(text string) []*candidate {
	var candidates []*candidate
	for start := 0; start < len(text); {
		if !isDigit(text[start]) {
			start++
			continue
		}

		runEnd := skipDigits(text, start)
		if found := personalNumberAt(text, start, runEnd); found != nil {
			candidates = append(candidates, found)
			start = found.match.End
			continue
		}
		start = runEnd
	}
	return candidates
}

// personalNumberAt reads a personal number starting with the run of digits from start to runEnd.
func personalNumberAt(text string, start, runEnd int) *candidate {
	if !numberStartsAt(text, start) {
		return nil
	}

	digits := text[start:runEnd]
	end := runEnd
	switch len(digits) {
	case 10, 12:
	case 6, 8:
		if runEnd == len(text) {
			return nil
		}
		separator := text[runEnd]
		if separator != '-' && (separator != '+' || len(digits) != 6) {
			return nil
		}
		serialEnd := skipDigits(text, runEnd+1)
		if serialEnd-(runEnd+1) != 4 {
			return nil
		}
		digits += text[runEnd+1 : serialEnd]
		end = serialEnd
	default:
		return nil
	}

	if !numberEndsAt(text, end) {
		return nil
	}

	kind, status := classifyPersonalNumber(digits)
	if status == personalNumberInvalid {
		return nil
	}
	return newCandidate(kind, start, end, status == personalNumberExempt)
}

// classifyPersonalNumber tells a personal identity number from a coordination number, given ten or twelve digits, and says whether they are valid, and if so whether they name anyone.
func classifyPersonalNumber(digits string) (Kind, personalNumberStatus) {
	year := -1
	if len(digits) == 12 {
		century := digits[:2]
		if century != "18" && century != "19" && century != "20" {
			return 0, personalNumberInvalid
		}
		year, _ = strconv.Atoi(digits[:4])
		digits = digits[2:]
	}

	shortYear, _ := strconv.Atoi(digits[0:2])
	month, _ := strconv.Atoi(digits[2:4])
	day, _ := strconv.Atoi(digits[4:6])
	serial, _ := strconv.Atoi(digits[6:9])

	kind := KindPersonalIdentityNumber
	if day > 60 {
		day -= 60
		kind = KindCoordinationNumber
	}

	if month < 1 || month > 12 || day < 1 || day > daysInMonth(year, shortYear, month) || !luhn(digits) {
		return 0, personalNumberInvalid
	}

	_, isTimeLayout := goTimeLayouts[digits]
	_, isSpecimen := specimenNumbers[digits]
	if serial == unissuedSerial || serial >= testSerialStart || isTimeLayout || isSpecimen {
		return kind, personalNumberExempt
	}
	return kind, personalNumberValid
}

// daysInMonth returns the number of days in a month of a year. When the century is not known, year is -1 and February has 29 days in every year that may be a leap year.
func daysInMonth(year, shortYear, month int) int {
	switch month {
	case 2:
		leap := shortYear%4 == 0
		if year >= 0 {
			leap = year%4 == 0 && (year%100 != 0 || year%400 == 0)
		}
		if leap {
			return 29
		}
		return 28
	case 4, 6, 9, 11:
		return 30
	default:
		return 31
	}
}
