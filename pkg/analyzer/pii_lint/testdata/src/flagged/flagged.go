// Package flagged holds personal data, which the analyzer reports. The values are synthetic: the personal numbers are dated in the 1800s, the phone numbers sit just outside PTS's series for fiction, the IBAN names no Swedish bank, and the card numbers sit next to published test numbers.
package flagged

// Maintained by firstname.lastname@company.se. // want `email address in comment; use an address at a reserved domain, such as name@example\.com`

/* Support line: 070-1740604 */ // want `Swedish phone number in comment; use one of PTS's numbers for fiction, such as 070-1740635`

const contact = "firstname.lastname@company.se" // want `email address in string literal; use an address at a reserved domain`

const exampleLookalike = "name@example.se" // want `email address in string literal`

var personalNumbers = []string{
	"18500615-1236", // want `Swedish personal identity number in string literal; use one of Skatteverket's test numbers, whose serial number is 980-999`
	"185006151236",  // want `Swedish personal identity number in string literal`
	"500615+1236",   // want `Swedish personal identity number in string literal`
	"18500675-1233", // want `Swedish coordination number in string literal`
}

var phoneNumbers = []string{
	"070-174 06 04",    // want `Swedish phone number in string literal`
	"+46 8 465 003 99", // want `Swedish phone number in string literal`
}

const iban = "SE66 9990 0000 0012 3456 7890" // want `IBAN in string literal; use a documented example, such as GB82 WEST 1234 5698 7654 32`

const cardNumber = "4111 1111 1111 1129" // want `payment card number in string literal; use a test card number, such as 4111 1111 1111 1111`

const escaped = "pnr:\t18500615-1236" // want `Swedish personal identity number in string literal`

const several = "firstname.lastname@company.se, 070-1740604" // want `email address in string literal` `Swedish phone number in string literal`

const raw = `name: Firstname Lastname
email: firstname.lastname@company.se` // want `email address in string literal`

type user struct {
	Email string `json:"email" example:"firstname.lastname@company.se"` // want `email address in string literal`
}

func greeting() string {
	return "Hello, " + "firstname.lastname@company.se" // want `email address in string literal`
}
