// Package clean holds test data and other text that resembles personal data, none of which the analyzer reports.
package clean

import "fmt"

// Write to name@example.com, or call 070-1740635, with questions.

/* Values set aside for tests: 18500615-9809, 4111 1111 1111 1111, GB82 WEST 1234 5698 7654 32. */

var emailAddresses = []string{
	"name@example.com",
	"a@mail.example.org",
	"a@example.se",
	"a@host.test",
	"noreply@company.se",
	"postmaster@company.se",
	"git@github.com:owner/repository.git",
	"postgres://user:password@db.company.se/app",
	"react@18.3.1",
	"golang.org/x/tools@v0.53.0",
	"@altshiftab/utils",
	"logo@2x.png",
	"docker.io/library/alpine@sha256:abc",
}

func address(user, domain string) string {
	return fmt.Sprintf("%s@%s", user, domain)
}

func companyAddress(user string) string {
	return user + "@company.se"
}

var personalNumbers = []string{
	"18500615-9809",
	"18500615-1237",
	"18501315-1236",
	"5566778899",
	"0601021504",
	"200601021504",
}

var phoneNumbers = []string{
	"070-1740635",
	"+46 70 174 06 99",
	"031-3900642",
	"040-6280473",
	"08-46500456",
	"0980-319247",
	"0771-567 567",
	"020-123 45 67",
	"081234567",
}

var ibans = []string{
	"GB82 WEST 1234 5698 7654 32",
	"DE89370400440532013000",
	"SE6799900000001234567890",
}

var cardNumbers = []string{
	"4111 1111 1111 1111",
	"4242424242424242",
	"378282246310005",
	"4111111111111128",
}

var other = []string{
	"2026-11-26T08:30:00Z",
	"08-12-2026",
	"550e8400-e29b-41d4-a716-446655440000",
	"1764145800",
	"9223372036854775807",
	"0123456789abcdef",
}
