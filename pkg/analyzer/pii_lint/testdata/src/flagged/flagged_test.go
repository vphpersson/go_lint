package flagged

import "testing"

// A test is where a real number is most often pasted, so test files are checked too.
func TestValidate(t *testing.T) {
	if personalNumbers[0] != "18500615-1236" { // want `Swedish personal identity number in string literal`
		t.Fail()
	}
}
