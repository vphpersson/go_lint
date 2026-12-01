//nolint:piilint // The detector's own cases: what it must find has to look like real data, so it cannot use the values set aside for examples.
package pii

import (
	"slices"
	"testing"
)

// The values are synthetic: the personal numbers are dated in the 1800s, the phone numbers sit just outside PTS's series for fiction, the IBAN names no Swedish bank, and the card numbers sit next to published test numbers.

type found struct {
	kind Kind
	text string
}

func TestFind(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		text string
		want []found
	}{
		{name: "a name that only begins like no-reply", text: "noreplyist@company.se", want: []found{{KindEmailAddress, "noreplyist@company.se"}}},
		{name: "email address in prose", text: "contact firstname.lastname@company.se today", want: []found{{KindEmailAddress, "firstname.lastname@company.se"}}},
		{name: "email address in angle brackets", text: "Name <firstname.lastname@company.se>", want: []found{{KindEmailAddress, "firstname.lastname@company.se"}}},
		{name: "mailto link", text: "mailto:firstname.lastname@company.se?subject=hi", want: []found{{KindEmailAddress, "firstname.lastname@company.se"}}},
		{name: "GitHub no-reply address names an account", text: "12345678+someone@users.noreply.github.com", want: []found{{KindEmailAddress, "12345678+someone@users.noreply.github.com"}}},
		{name: "sentence-ending dot is not part of the domain", text: "Write to firstname.lastname@company.se.", want: []found{{KindEmailAddress, "firstname.lastname@company.se"}}},
		{name: "email address in a URL path", text: "https://company.se/users/firstname.lastname@company.se", want: []found{{KindEmailAddress, "firstname.lastname@company.se"}}},
		{name: "subaddress", text: "user+tag@company.se", want: []found{{KindEmailAddress, "user+tag@company.se"}}},
		{name: "business mailbox", text: "Info@Company.SE", want: []found{{KindEmailAddress, "Info@Company.SE"}}},
		{name: "email address followed by a colon and a space", text: "firstname.lastname@company.se: hello", want: []found{{KindEmailAddress, "firstname.lastname@company.se"}}},
		{name: "example domains", text: "name@example.com, a@mail.example.org, a@EXAMPLE.NET"},
		{name: "domains named example that are not reserved", text: "a@example.se b@example.co.uk c@notexample.com d@example.com.evil", want: []found{
			{KindEmailAddress, "a@example.se"},
			{KindEmailAddress, "b@example.co.uk"},
			{KindEmailAddress, "c@notexample.com"},
			{KindEmailAddress, "d@example.com.evil"},
		}},
		{name: "reserved top-level domains", text: "a@host.test a@x.invalid a@printer.local a@svc.internal a@router.home.arpa a@app.localhost a@x.example"},
		{name: "role mailboxes", text: "noreply@company.se no-reply+x@company.se postmaster@company.se git@github.com"},
		{name: "no-reply mailboxes with more to their names", text: "payments-noreply@company.se noreply-dmarc-support@company.se billing.do-not-reply@company.se no_reply.invoices@company.se"},
		{name: "package versions and scopes", text: "react@18.3.1 golang.org/x/tools@v0.53.0 @altshiftab/utils pkg@latest user@localhost"},
		{name: "image at a pixel density", text: "logo@2x.png icon@3x.webp"},
		{name: "templates", text: "%s@%s %s@company.se ${USER}@company.se $USER@company.se {{.User}}@company.se"},
		{name: "SSH addresses", text: "git@github.com:owner/repository.git deploy@host.company.se:22"},
		{name: "SSH protocol extension names", text: "keepalive@openssh.com hostkeys-00@openssh.com"},
		{name: "systemd unit instances", text: "netctl@home.service getty@tty1.service serial-getty@ttyS0.service"},
		{name: "URL user information", text: "postgres://user:password@db.company.se/app ssh://deploy@host.company.se"}, //nolint:gosec // User information to tell from an address, not a credential.
		{name: "image digest", text: "docker.io/library/alpine@sha256:abc"},
		{name: "regular expressions and indexed verbs", text: `[\w.]+@company.com \w+@company.com %[1]s@company.se .+@company.se [a-z]+@company.se`},
		{name: "internationalized local part", text: "andré@company.se björn@company.se", want: []found{{KindEmailAddress, "andré@company.se"}, {KindEmailAddress, "björn@company.se"}}},
		{name: "internationalized local part with a dot", text: "josé.garcia@company.se", want: []found{{KindEmailAddress, "josé.garcia@company.se"}}},
		{name: "quotation marks around an address", text: "“firstname.lastname@company.se”", want: []found{{KindEmailAddress, "firstname.lastname@company.se"}}},
		{name: "domain continued in another script", text: "firstname.lastname@company.seå firstname.lastname@company.se_x"},
		{name: "email address in a URL query", text: "https://company.se?email=firstname.lastname@company.se", want: []found{{KindEmailAddress, "firstname.lastname@company.se"}}},
		{name: "email address in a URL fragment", text: "https://company.se#firstname.lastname@company.se", want: []found{{KindEmailAddress, "firstname.lastname@company.se"}}},
		{name: "email address after a URL in a list", text: "Firstname,https://company.se,firstname.lastname@company.se", want: []found{{KindEmailAddress, "firstname.lastname@company.se"}}},
		{name: "video file name", text: "Title.2013.1080p.x264-Group@SITE.mkv"},
		{name: "service accounts", text: "app@proj.iam.gserviceaccount.com 123-compute@developer.gserviceaccount.com app@proj.iam"},
		{name: "calendars", text: "family@group.calendar.google.com holiday@group.v.calendar.google.com"},
		{name: "Message-ID", text: "<CADq0abc@mail.gmail.com>"},
		{name: "authority registry", text: "registrator@skatteverket.se"},
		{name: "address at a domain ending like a machine domain", text: "a@notgserviceaccount.com", want: []found{{KindEmailAddress, "a@notgserviceaccount.com"}}},

		{name: "twelve-digit personal identity number with separator", text: "18500615-1236", want: []found{{KindPersonalIdentityNumber, "18500615-1236"}}},
		{name: "twelve-digit personal identity number", text: "185006151236", want: []found{{KindPersonalIdentityNumber, "185006151236"}}},
		{name: "ten-digit personal identity number of a centenarian", text: "500615+1236", want: []found{{KindPersonalIdentityNumber, "500615+1236"}}},
		{name: "ten-digit personal identity number with separator", text: "500615-1236", want: []found{{KindPersonalIdentityNumber, "500615-1236"}}},
		{name: "ten-digit personal identity number", text: "5006151236", want: []found{{KindPersonalIdentityNumber, "5006151236"}}},
		{name: "coordination number", text: "18500675-1233", want: []found{{KindCoordinationNumber, "18500675-1233"}}},
		{name: "personal identity number in a parameter", text: "pnr=18500615-1236,", want: []found{{KindPersonalIdentityNumber, "18500615-1236"}}},
		{name: "personal identity number in a path", text: "/users/185006151236", want: []found{{KindPersonalIdentityNumber, "185006151236"}}},
		{name: "29 February of a leap year", text: "18800229-1238", want: []found{{KindPersonalIdentityNumber, "18800229-1238"}}},
		{name: "last serial number before the test range", text: "18500615-9791", want: []found{{KindPersonalIdentityNumber, "18500615-9791"}}},
		{name: "wrong check digit", text: "18500615-1237"},
		{name: "invalid month", text: "18501315-1236"},
		{name: "29 February of a century year that is not a leap year", text: "18000229-1235"},
		{name: "unknown century", text: "17500615-1236"},
		{name: "test serial number", text: "18500615-9809"},
		{name: "unissued serial number", text: "18500615-0006"},
		{name: "specimen passport number", text: "820821-2384 198208212384 P<SWESPECIMEN<<SVEA<<<198208212384<<22"},
		{name: "specimen passport number with another serial number", text: "820821-2392", want: []found{{KindPersonalIdentityNumber, "820821-2392"}}},
		{name: "Go time layouts", text: `t.Format("0601021504") t.Format("200601021504") t.Format("0201061504") t.Format("0102061504")`},
		{name: "inside a word", text: "SE185006151236 185006151236a"},
		{name: "part of a longer number", text: "18500615-1236-1 a716-185006151236 18500615.1236 1185006151236"},

		{name: "mobile number with separator", text: "070-1740604", want: []found{{KindPhoneNumber, "070-1740604"}}},
		{name: "mobile number in one piece", text: "0701740604", want: []found{{KindPhoneNumber, "0701740604"}}},
		{name: "mobile number in groups", text: "call 070-174 06 04 now", want: []found{{KindPhoneNumber, "070-174 06 04"}}},
		{name: "international mobile number in groups", text: "+46 70 174 06 04", want: []found{{KindPhoneNumber, "+46 70 174 06 04"}}},
		{name: "international mobile number", text: "tel:+46701740604", want: []found{{KindPhoneNumber, "+46701740604"}}},
		{name: "international number with trunk prefix", text: "+46 (0)70-174 06 04", want: []found{{KindPhoneNumber, "+46 (0)70-174 06 04"}}},
		{name: "international number with 00", text: "0046701740604", want: []found{{KindPhoneNumber, "0046701740604"}}},
		{name: "Stockholm landline number", text: "08-46500399", want: []found{{KindPhoneNumber, "08-46500399"}}},
		{name: "Stockholm landline number in groups", text: "08-465 003 99", want: []found{{KindPhoneNumber, "08-465 003 99"}}},
		{name: "Gothenburg landline number", text: "031-390 05 99", want: []found{{KindPhoneNumber, "031-390 05 99"}}},
		{name: "international landline number", text: "+46 8 465 003 99", want: []found{{KindPhoneNumber, "+46 8 465 003 99"}}},
		{name: "mobile number followed by another group", text: "070 174 06 04 99", want: []found{{KindPhoneNumber, "070 174 06 04"}}},
		{name: "numbers for fiction", text: "070-1740635 0701740605 +46 70 174 06 99 031-3900642 040-6280473 08-46500456 0980-319247"},
		{name: "number for fiction that reads as a coordination number", text: "0701740607 0701740698"},
		{name: "test personal numbers that read as mobile numbers", text: "0701019804 070215-9807"},
		{name: "mobile number that is not a valid test personal number", text: "0701019805", want: []found{{KindPhoneNumber, "0701019805"}}},
		{name: "international service numbers", text: "+46 20 123 45 67 +46 900 123 45 67 +46 771 567 567 +46 71 174 06 04"},
		{name: "international numbers that break the national rules", text: "+46 70 174 06 +46 40 012 34 56 +46 1 234 56 78 00461234567"},
		{name: "international landline number with 00", text: "0046 31 390 05 99", want: []found{{KindPhoneNumber, "0046 31 390 05 99"}}},
		{name: "service numbers", text: "0771-567 567 020-123 45 67 0900-123 45 67 071-1740604"},
		{name: "dates and times", text: "2026-08-12 05-12-2026 01-02 15:04 08-30"},
		{name: "date that starts like a Stockholm number", text: "08-12-2026"},
		{name: "two-digit area code other than Stockholm's", text: "01-234 56 78"},
		{name: "landline number without dash", text: "081234567"},
		{name: "time ranges", text: "0400-0845 0800-1630 0600-1400"},
		{name: "subscriber number starting with the trunk prefix", text: "040-012 34 56"},
		{name: "longer run of digits", text: "0701740604123 070-17406041"},
		{name: "short international number", text: "+46 70 174"},

		{name: "IBAN", text: "SE6699900000001234567890", want: []found{{KindIBAN, "SE6699900000001234567890"}}},
		{name: "IBAN in groups", text: "IBAN: SE66 9990 0000 0012 3456 7890.", want: []found{{KindIBAN, "SE66 9990 0000 0012 3456 7890"}}},
		{name: "example IBANs", text: "GB82 WEST 1234 5698 7654 32 DE89370400440532013000 SE4550000000058398257466"},
		{name: "IBAN with wrong check digits", text: "SE6799900000001234567890"},
		{name: "IBAN of unknown country", text: "XX6699900000001234567890"},
		{name: "IBAN of wrong length", text: "SE669990000000123456789 SE6699900000001234567890A"},
		{name: "IBAN inside a word", text: "xSE6699900000001234567890"},

		{name: "card number", text: "4111111111111129", want: []found{{KindCardNumber, "4111111111111129"}}},
		{name: "card number in groups", text: "card 4111 1111 1111 1129 expires", want: []found{{KindCardNumber, "4111 1111 1111 1129"}}},
		{name: "card number with dashes", text: "4111-1111-1111-1129", want: []found{{KindCardNumber, "4111-1111-1111-1129"}}},
		{name: "American Express number in groups", text: "3782 822463 10013", want: []found{{KindCardNumber, "3782 822463 10013"}}},
		{name: "Mastercard number", text: "5555555555554451", want: []found{{KindCardNumber, "5555555555554451"}}},
		{name: "Discover number", text: "6011111111111125", want: []found{{KindCardNumber, "6011111111111125"}}},
		{name: "test card numbers", text: "4111 1111 1111 1111 378282246310005 5555-5555-5555-4444"},
		{name: "card number with wrong check digit", text: "4111111111111128"},
		{name: "number of no card network", text: "9111111111111111"},
		{name: "card number with mixed separators", text: "4111 1111-1111 1129"},
		{name: "card number followed by a security code", text: "4111 1111 1111 1129 123", want: []found{{KindCardNumber, "4111 1111 1111 1129"}}},
		{name: "Mastercard number followed by a security code", text: "5555 5555 5555 4451 123", want: []found{{KindCardNumber, "5555 5555 5555 4451"}}},
		{name: "American Express number followed by a year", text: "3782 822463 10013 2027", want: []found{{KindCardNumber, "3782 822463 10013"}}},
		{name: "test card number followed by a security code", text: "4111 1111 1111 1111 123"},
		{name: "Stripe's test card numbers for outcomes", text: "4000000000000002 4000 0025 0000 3155 4000000000009995"},

		{
			name: "several kinds in order",
			text: "Mail firstname.lastname@company.se or call 070-1740604, pnr 18500615-1236.",
			want: []found{
				{KindEmailAddress, "firstname.lastname@company.se"},
				{KindPhoneNumber, "070-1740604"},
				{KindPersonalIdentityNumber, "18500615-1236"},
			},
		},
		{name: "empty text", text: ""},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			var got []found
			for _, match := range Find(testCase.text) {
				got = append(got, found{match.Kind, testCase.text[match.Start:match.End]})
			}
			if !slices.Equal(got, testCase.want) {
				t.Errorf("Find(%q) = %v, want %v", testCase.text, got, testCase.want)
			}
		})
	}
}

// TestFindPrecedence checks that of two matches starting together, the one of the finder that comes first is kept.
func TestFindPrecedence(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		text string
		want Kind
	}{
		// 0702151234 reads both as a mobile number and as a personal identity number with a valid check digit.
		{name: "personal number over phone number", text: "0702151234", want: KindPersonalIdentityNumber},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if len(findPhoneNumbers(testCase.text)) != 1 {
				t.Fatalf("%q does not read as a phone number", testCase.text)
			}
			matches := Find(testCase.text)
			if len(matches) != 1 || matches[0].Kind != testCase.want {
				t.Errorf("Find(%q) = %v, want one match of %v", testCase.text, matches, testCase.want)
			}
		})
	}
}

// TestExemptions checks that the values exempted as test data would be found otherwise, so that no exemption is dead weight.
func TestExemptions(t *testing.T) {
	t.Parallel()

	for number := range testCardNumbers {
		t.Run("card "+number, func(t *testing.T) {
			t.Parallel()
			if !hasCardNetwork(number) || !luhn(number) {
				t.Errorf("test card number %s would not be found anyway", number)
			}
		})
	}

	for iban := range exampleIBANs {
		t.Run("IBAN "+iban, func(t *testing.T) {
			t.Parallel()
			if ibanLengths[iban[:2]] != len(iban) || !ibanCheckValid([]byte(iban)) {
				t.Errorf("example IBAN %s would not be found anyway", iban)
			}
		})
	}
}

func TestKind(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		kind Kind
	}{
		{name: "IBAN", kind: KindIBAN},
		{name: "card number", kind: KindCardNumber},
		{name: "personal identity number", kind: KindPersonalIdentityNumber},
		{name: "coordination number", kind: KindCoordinationNumber},
		{name: "email address", kind: KindEmailAddress},
		{name: "phone number", kind: KindPhoneNumber},
	}

	unknown := Kind(-1)
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			if testCase.kind.String() == unknown.String() || testCase.kind.Advice() == unknown.Advice() {
				t.Errorf("kind %d has no description or advice of its own", testCase.kind)
			}
		})
	}
}
