package colorhash_test

import (
	"image/color"
	"testing"

	"github.com/taigrr/colorhash"
)

// Exercise the public factory: option forwarding, concatenation order, and
// per-entry color capture must all survive multiple sets and empty sets.
func TestStringerPalettePublicOptionsAndOrder(t *testing.T) {
	first := examplePalette{
		color.RGBA{R: 17, G: 34, B: 51, A: 255},
		color.RGBA{R: 68, G: 85, B: 102, A: 255},
	}
	last := examplePalette{color.RGBA{R: 119, G: 136, B: 153, A: 255}}
	var empty examplePalette

	cases := []struct {
		name   string
		opts   colorhash.StringerPaletteOptions
		prefix string
		reset  string
	}{
		{name: "smart foreground", prefix: "\x1b[38;2;", reset: "\x1b[39m"},
		{name: "smart ignores background", opts: colorhash.StringerPaletteOptions{BackgroundFillMode: true}, prefix: "\x1b[38;2;", reset: "\x1b[39m"},
		{name: "explicit foreground", opts: colorhash.StringerPaletteOptions{DisableSmartMode: true}, prefix: "\x1b[38;2;", reset: "\x1b[39m"},
		{name: "explicit background", opts: colorhash.StringerPaletteOptions{DisableSmartMode: true, BackgroundFillMode: true}, prefix: "\x1b[48;2;", reset: "\x1b[49m"},
	}
	channels := []string{"17;34;51", "68;85;102", "119;136;153"}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			palette := colorhash.CreateStringerPaletteWithOptions(tc.opts, empty, first, empty, last, empty)
			if len(palette) != len(channels) {
				t.Fatalf("palette length = %d, want %d", len(palette), len(channels))
			}
			// Repeat after every closure has been constructed to catch accidental
			// sharing of the final color between entries.
			for repeat := 0; repeat < 2; repeat++ {
				for index, channel := range channels {
					want := tc.prefix + channel + "muser=42\x1b[0m" + tc.reset
					if got := palette[index]("user=", 42); got != want {
						t.Errorf("entry %d = %q, want %q", index, got, want)
					}
				}
			}
		})
	}
}
