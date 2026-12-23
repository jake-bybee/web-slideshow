package annotate

import (
	"bytes"
	"image"
	"image/color"
	"image/jpeg"
	"testing"
)

func TestFrameDrawsBannerAndBox(t *testing.T) {
	source := image.NewRGBA(image.Rect(0, 0, 120, 80))
	for y := 0; y < 80; y++ {
		for x := 0; x < 120; x++ {
			source.Set(x, y, color.Black)
		}
	}
	var raw bytes.Buffer
	if err := jpeg.Encode(&raw, source, nil); err != nil {
		t.Fatal(err)
	}

	marked, err := Frame(raw.Bytes(), Box{X1: 20, Y1: 30, X2: 70, Y2: 75}, "Ada")
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := jpeg.Decode(bytes.NewReader(marked))
	if err != nil {
		t.Fatal(err)
	}
	if red, green, blue, _ := decoded.At(4, 4).RGBA(); green <= red || green <= blue {
		t.Fatal("expected a green banner")
	}
	if red, green, blue, _ := decoded.At(20, 30).RGBA(); green <= red || green <= blue {
		t.Fatal("expected a green face box")
	}
}
