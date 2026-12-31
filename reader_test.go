package colorhash

import (
	"errors"
	"io"
	"strings"
	"testing"
	"testing/iotest"
)

func TestHashReaderStreaming(t *testing.T) {
	readErr := errors.New("stream interrupted")
	// Exceed io.Copy's buffer and include non-text bytes so truncation and
	// text-oriented transformations cannot silently produce the same hash.
	largeInput := strings.Repeat("color\x00\xff🎨", 10000)
	cases := []struct {
		name    string
		input   string
		reader  func() io.Reader
		wantErr error
	}{
		{
			name:   "one-byte reads",
			input:  "color\x00\xff🎨",
			reader: func() io.Reader { return iotest.OneByteReader(strings.NewReader("color\x00\xff🎨")) },
		},
		{
			name:   "large stream with short reads",
			input:  largeInput,
			reader: func() io.Reader { return iotest.HalfReader(strings.NewReader(largeInput)) },
		},
		{
			name:   "data with EOF",
			input:  "final bytes",
			reader: func() io.Reader { return iotest.DataErrReader(strings.NewReader("final bytes")) },
		},
		{
			name:   "empty stream",
			reader: func() io.Reader { return strings.NewReader("") },
		},
		{
			name:    "immediate error",
			reader:  func() io.Reader { return errorReader{err: readErr} },
			wantErr: readErr,
		},
		{
			name:  "error after successful reads",
			input: largeInput,
			reader: func() io.Reader {
				return io.MultiReader(iotest.HalfReader(strings.NewReader(largeInput)), errorReader{err: readErr})
			},
			wantErr: readErr,
		},
		{
			name:  "final data with error after successful reads",
			input: "prefix-suffix",
			reader: func() io.Reader {
				return io.MultiReader(strings.NewReader("prefix-"), errorReader{data: []byte("suffix"), err: readErr})
			},
			wantErr: readErr,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			want := HashString(tc.input)
			got, err := HashReader(tc.reader())
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("HashReader error = %v, want %v", err, tc.wantErr)
			}
			if got != want {
				t.Errorf("HashReader = %d, want hash of all consumed bytes %d", got, want)
			}
			if got := HashBytes(tc.reader()); got != want {
				t.Errorf("HashBytes = %d, want hash of all consumed bytes %d", got, want)
			}
		})
	}
}
