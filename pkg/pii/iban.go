package pii

// ibanLengths gives the length of an IBAN in each country that issues them, after SWIFT's IBAN registry.
var ibanLengths = map[string]int{
	"AD": 24, "AE": 23, "AL": 28, "AT": 20, "AZ": 28, "BA": 20, "BE": 16, "BG": 22, "BH": 22, "BI": 27,
	"BR": 29, "BY": 28, "CH": 21, "CR": 22, "CY": 28, "CZ": 24, "DE": 22, "DJ": 27, "DK": 18, "DO": 28,
	"EE": 20, "EG": 29, "ES": 24, "FI": 18, "FK": 18, "FO": 18, "FR": 27, "GB": 22, "GE": 22, "GI": 23,
	"GL": 18, "GR": 27, "GT": 28, "HN": 28, "HR": 21, "HU": 28, "IE": 22, "IL": 23, "IQ": 23, "IS": 26,
	"IT": 27, "JO": 30, "KW": 30, "KZ": 20, "LB": 28, "LC": 32, "LI": 21, "LT": 20, "LU": 20, "LV": 21,
	"LY": 25, "MC": 27, "MD": 24, "ME": 22, "MK": 19, "MN": 20, "MR": 27, "MT": 31, "MU": 30, "NI": 28,
	"NL": 18, "NO": 15, "OM": 23, "PK": 24, "PL": 28, "PS": 29, "PT": 25, "QA": 29, "RO": 24, "RS": 22,
	"RU": 33, "SA": 24, "SC": 31, "SD": 18, "SE": 24, "SI": 19, "SK": 24, "SM": 27, "SO": 23, "ST": 25,
	"SV": 28, "TL": 23, "TN": 24, "TR": 26, "UA": 29, "VA": 22, "VG": 24, "XK": 20, "YE": 30,
}

// exampleIBANs are the IBANs that documentation and tutorials use as examples, belonging to no one.
var exampleIBANs = map[string]struct{}{
	"GB82WEST12345698765432":   {},
	"DE89370400440532013000":   {},
	"SE4550000000058398257466": {},
}

// findIBANs finds IBANs, written in one piece or in groups of four separated by spaces: SE4550000000058398257466 or SE45 5000 0000 0583 9825 7466. Each must have its country's length and a valid check.
func findIBANs(text string) []*candidate {
	var candidates []*candidate
	for start := 0; start+4 <= len(text); start++ {
		if found := ibanAt(text, start); found != nil {
			candidates = append(candidates, found)
			start = found.match.End - 1
		}
	}
	return candidates
}

func ibanAt(text string, start int) *candidate {
	if start > 0 && isWordByte(text[start-1]) {
		return nil
	}
	if !isUpper(text[start]) || !isUpper(text[start+1]) || !isDigit(text[start+2]) || !isDigit(text[start+3]) {
		return nil
	}

	length, ok := ibanLengths[text[start:start+2]]
	if !ok {
		return nil
	}

	grouped := start+4 < len(text) && text[start+4] == ' '
	iban := make([]byte, 0, length)
	i := start
	for len(iban) < length {
		if grouped && len(iban) > 0 && len(iban)%4 == 0 {
			if i == len(text) || text[i] != ' ' {
				return nil
			}
			i++
		}
		if i == len(text) || !isUpper(text[i]) && !isDigit(text[i]) {
			return nil
		}
		iban = append(iban, text[i])
		i++
	}

	if i < len(text) && isWordByte(text[i]) {
		return nil
	}
	if !ibanCheckValid(iban) {
		return nil
	}
	_, isExample := exampleIBANs[string(iban)]
	return newCandidate(KindIBAN, start, i, isExample)
}

// ibanCheckValid reports whether an IBAN passes its ISO 7064 mod 97-10 check: with the country code and check digits moved to the end and each letter read as a number from 10 to 35, it leaves 1 when divided by 97.
func ibanCheckValid(iban []byte) bool {
	remainder := 0
	for _, b := range append(iban[4:len(iban):len(iban)], iban[:4]...) {
		if isDigit(b) {
			remainder = (remainder*10 + int(b-'0')) % 97
		} else {
			remainder = (remainder*100 + int(b-'A') + 10) % 97
		}
	}
	return remainder == 1
}
