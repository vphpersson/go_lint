package clean

import (
	"slices"
	"testing"
)

func parse([]byte) {}

func FuzzClipped(f *testing.F) {
	f.Fuzz(func(t *testing.T, data []byte) {
		data = data[:len(data):len(data)]
		parse(data)
	})
}

func FuzzClippedFromZero(f *testing.F) {
	f.Fuzz(func(t *testing.T, data []byte) {
		data = data[0:len(data):len(data)]
		parse(data)
	})
}

func FuzzSlicesClip(f *testing.F) {
	f.Fuzz(func(t *testing.T, data []byte) {
		data = slices.Clip(data)
		parse(data)
	})
}

func FuzzParenthesized(f *testing.F) {
	f.Fuzz(func(t *testing.T, data []byte) {
		data = (data[:len(data):len(data)])
		parse(data)
	})
}

// Statements that do not touch the input may come before the clip.
func FuzzClippedAfterOtherStatements(f *testing.F) {
	f.Fuzz(func(t *testing.T, data []byte, count int) {
		t.Helper()
		count %= 8
		data = data[:len(data):len(data)]
		parse(data)
	})
}

func FuzzBothClipped(f *testing.F) {
	f.Fuzz(func(t *testing.T, header []byte, body []byte) {
		header = header[:len(header):len(header)]
		body = slices.Clip(body)
		parse(header)
		parse(body)
	})
}

// Strings and numbers have no capacity to hide a read in.
func FuzzOtherInputs(f *testing.F) {
	f.Fuzz(func(t *testing.T, text string, count int, flag bool) {
		_ = text[:count]
		_ = flag
	})
}

func FuzzUnused(f *testing.F) {
	f.Fuzz(func(t *testing.T, _ []byte, data []byte) {
		t.Log("nothing read")
	})
}

func fuzzNamed(t *testing.T, data []byte) {
	data = data[:len(data):len(data)]
	parse(data)
}

func FuzzNamed(f *testing.F) {
	f.Fuzz(fuzzNamed)
}

// A function value from elsewhere cannot be seen into.
var fuzzVariable = func(t *testing.T, data []byte) { parse(data) }

func FuzzVariable(f *testing.F) {
	f.Fuzz(fuzzVariable)
}

// A function literal given to anything but testing.F's Fuzz is no fuzz target.
type runner struct{}

func (runner) Fuzz(function func(*testing.T, []byte)) {}

func NotAFuzzTarget(r runner) {
	r.Fuzz(func(t *testing.T, data []byte) { parse(data) })
	run(func(t *testing.T, data []byte) { parse(data) })
}

func run(func(*testing.T, []byte)) {}

// A local variable of the same name as the input is a different object.
func FuzzShadowed(f *testing.F) {
	f.Fuzz(func(t *testing.T, data []byte) {
		data = data[:len(data):len(data)]
		{
			data := []byte("local")
			parse(data)
		}
		parse(data)
	})
}
