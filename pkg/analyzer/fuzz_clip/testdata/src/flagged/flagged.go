package flagged

import "testing"

func parse([]byte) {}

func FuzzUnclipped(f *testing.F) {
	f.Fuzz(func(t *testing.T, data []byte) {
		parse(data) // want `fuzz input "data" is used before its capacity is clipped`
	})
}

func FuzzUsedBeforeTheClip(f *testing.F) {
	f.Fuzz(func(t *testing.T, data []byte) {
		if len(data) == 0 { // want `fuzz input "data" is used before its capacity is clipped`
			return
		}
		data = data[:len(data):len(data)]
		parse(data)
	})
}

func FuzzOneOfTwoClipped(f *testing.F) {
	f.Fuzz(func(t *testing.T, header []byte, body []byte) {
		header = header[:len(header):len(header)]
		parse(header)
		parse(body) // want `fuzz input "body" is used before its capacity is clipped`
	})
}

func FuzzClippedOnlyInABranch(f *testing.F) {
	f.Fuzz(func(t *testing.T, data []byte, clip bool) {
		if clip {
			data = data[:len(data):len(data)] // want `fuzz input "data" is used before its capacity is clipped`
		}
		parse(data)
	})
}

// A slice with two indices keeps the capacity it had.
func FuzzTwoIndices(f *testing.F) {
	f.Fuzz(func(t *testing.T, data []byte) {
		data = data[:len(data)] // want `fuzz input "data" is used before its capacity is clipped`
		parse(data)
	})
}

func FuzzClippedToAnotherLength(f *testing.F) {
	f.Fuzz(func(t *testing.T, data []byte, other []byte) {
		other = other[:len(other):len(other)]
		data = data[:len(data):len(other)] // want `fuzz input "data" is used before its capacity is clipped`
		parse(data)
	})
}

func FuzzStartedPastTheBeginning(f *testing.F) {
	f.Fuzz(func(t *testing.T, data []byte) {
		data = data[1:len(data):len(data)] // want `fuzz input "data" is used before its capacity is clipped`
		parse(data)
	})
}

func fuzzNamed(t *testing.T, data []byte) {
	parse(data) // want `fuzz input "data" is used before its capacity is clipped`
}

func FuzzNamed(f *testing.F) {
	f.Fuzz(fuzzNamed)
}

type target struct{}

func (target) fuzz(t *testing.T, data []byte) {
	parse(data) // want `fuzz input "data" is used before its capacity is clipped`
}

func FuzzMethod(f *testing.F) {
	f.Fuzz(target{}.fuzz)
}

func FuzzCapturedBeforeTheClip(f *testing.F) {
	f.Fuzz(func(t *testing.T, data []byte) {
		defer func() { parse(data) }() // want `fuzz input "data" is used before its capacity is clipped`
		data = data[:len(data):len(data)]
	})
}
