package colorhash

import (
	"image/color"
	"testing"
)

func TestBackgroundLuminanceThreshold(t *testing.T) {
	// Gray pins the strict threshold; saturated channels distinguish the
	// weighted luminance calculation from an unweighted channel average.
	tests := []struct {
		name  string
		input color.Color
		white bool
	}{
		{"below", color.Gray{Y: 149}, true},
		{"at", color.Gray{Y: 150}, true},
		{"above", color.Gray{Y: 151}, false},
		{"red", color.RGBA{R: 255, A: 255}, true},
		{"green below", color.RGBA{G: 255, A: 255}, true},
		{"green above", color.RGBA{R: 2, G: 255, A: 255}, false},
		{"blue", color.RGBA{B: 255, A: 255}, true},
		{"yellow", color.RGBA{R: 255, G: 255, A: 255}, false},
		{"cyan", color.RGBA{G: 255, B: 255, A: 255}, false},
		{"magenta", color.RGBA{R: 255, B: 255, A: 255}, true},
		// The low byte must be discarded, not rounded, before computing luma.
		{"16-bit threshold", color.Gray16{Y: 0x96ff}, true},
		{"16-bit above", color.Gray16{Y: 0x9700}, false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) { assertBackgroundRGB(t, test.input, test.white) })
	}
}

func TestBackgroundColorRepresentations(t *testing.T) {
	tests := []struct {
		name  string
		input color.Color
		white bool
	}{
		{"rgba dark", color.RGBA{R: 40, G: 80, B: 120, A: 255}, true},
		{"nrgba dark", color.NRGBA{R: 40, G: 80, B: 120, A: 255}, true},
		{"rgba64 dark", color.RGBA64{R: 0x2828, G: 0x5050, B: 0x7878, A: 0xffff}, true},
		{"nrgba64 dark", color.NRGBA64{R: 0x2828, G: 0x5050, B: 0x7878, A: 0xffff}, true},
		{"rgba bright", color.RGBA{R: 180, G: 220, B: 240, A: 255}, false},
		{"nrgba bright", color.NRGBA{R: 180, G: 220, B: 240, A: 255}, false},
		{"rgba64 bright", color.RGBA64{R: 0xb4b4, G: 0xdcdc, B: 0xf0f0, A: 0xffff}, false},
		{"nrgba64 bright", color.NRGBA64{R: 0xb4b4, G: 0xdcdc, B: 0xf0f0, A: 0xffff}, false},
		// Color.RGBA reports alpha-premultiplied channels. A translucent white
		// therefore has the same luma as the corresponding opaque gray.
		{"translucent white dark", color.NRGBA{R: 255, G: 255, B: 255, A: 128}, true},
		{"translucent white bright", color.NRGBA{R: 255, G: 255, B: 255, A: 200}, false},
		{"transparent white", color.NRGBA{R: 255, G: 255, B: 255}, true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) { assertBackgroundRGB(t, test.input, test.white) })
	}
}

func assertBackgroundRGB(t *testing.T, input color.Color, white bool) {
	t.Helper()
	var want uint32
	if white {
		want = 0xffff
	}
	red, green, blue, _ := GetBackgroundColor(input).RGBA()
	if red != want || green != want || blue != want {
		t.Fatalf("GetBackgroundColor(%#v) RGB = (%d, %d, %d), want (%d, %d, %d)", input, red, green, blue, want, want, want)
	}
}
