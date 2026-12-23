package annotate

import (
	"bytes"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"

	"golang.org/x/image/font"
	"golang.org/x/image/font/basicfont"
	"golang.org/x/image/math/fixed"
)

var green = color.RGBA{R: 0, G: 190, B: 70, A: 255}

type Box struct {
	X1 float64
	Y1 float64
	X2 float64
	Y2 float64
}

func Frame(jpegBytes []byte, box Box, name string) ([]byte, error) {
	source, err := jpeg.Decode(bytes.NewReader(jpegBytes))
	if err != nil {
		return nil, err
	}
	bounds := source.Bounds()
	canvas := image.NewRGBA(bounds)
	draw.Draw(canvas, bounds, source, bounds.Min, draw.Src)
	stroke(canvas, clamp(box, bounds), 4, green)
	drawBanner(canvas, label(name))

	var out bytes.Buffer
	if err := jpeg.Encode(&out, canvas, &jpeg.Options{Quality: 85}); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

func label(name string) string {
	if name == "" {
		return "Face detected"
	}
	return "Face detected  " + name
}

func drawBanner(canvas *image.RGBA, text string) {
	bounds := canvas.Bounds()
	banner := image.Rect(bounds.Min.X, bounds.Min.Y, bounds.Max.X, bounds.Min.Y+28)
	draw.Draw(canvas, banner, &image.Uniform{C: green}, image.Point{}, draw.Src)
	drawer := font.Drawer{
		Dst:  canvas,
		Src:  image.NewUniform(color.White),
		Face: basicfont.Face7x13,
		Dot:  fixed.P(bounds.Min.X+10, bounds.Min.Y+18),
	}
	drawer.DrawString(text)
}

func stroke(canvas *image.RGBA, box image.Rectangle, width int, color color.Color) {
	if box.Empty() {
		return
	}
	for offset := 0; offset < width; offset++ {
		top := image.Rect(box.Min.X, box.Min.Y+offset, box.Max.X, box.Min.Y+offset+1)
		bottom := image.Rect(box.Min.X, box.Max.Y-offset-1, box.Max.X, box.Max.Y-offset)
		left := image.Rect(box.Min.X+offset, box.Min.Y, box.Min.X+offset+1, box.Max.Y)
		right := image.Rect(box.Max.X-offset-1, box.Min.Y, box.Max.X-offset, box.Max.Y)
		draw.Draw(canvas, top, &image.Uniform{C: color}, image.Point{}, draw.Src)
		draw.Draw(canvas, bottom, &image.Uniform{C: color}, image.Point{}, draw.Src)
		draw.Draw(canvas, left, &image.Uniform{C: color}, image.Point{}, draw.Src)
		draw.Draw(canvas, right, &image.Uniform{C: color}, image.Point{}, draw.Src)
	}
}

func clamp(box Box, bounds image.Rectangle) image.Rectangle {
	rect := image.Rect(int(box.X1), int(box.Y1), int(box.X2), int(box.Y2)).Canon()
	return rect.Intersect(bounds)
}
