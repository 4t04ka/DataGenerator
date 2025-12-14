package pixelation

import (
	"DataGenerator/configs/properties"
	"image"
	"image/color"
	"math/rand"
)

func Pixel(img image.Image, cfg *properties.Config, rng *rand.Rand) image.Image {
	chunk := [2]int{2, 2}

	colorMatr := make([][]color.RGBA, chunk[0])
	for i := range colorMatr {
		colorMatr[i] = make([]color.RGBA, chunk[1])
	}

	b := img.Bounds()
	w := b.Dx()
	h := b.Dy()
	dst := image.NewNRGBA(b)

	for sy := 0; sy < h; sy += chunk[0] {
		for sx := 0; sx < w; sx += chunk[1] {

			for y := 0; y < chunk[0]; y++ {
				for x := 0; x < chunk[1]; x++ {
					R, G, B, A := img.At(sx+x, sy+y).RGBA()
					colorMatr[y][x] = color.RGBA{uint8(R), uint8(G), uint8(B), uint8(A)}

				}
			}

			avgColor := avgMatrixColor(colorMatr)

			for y := 0; y < chunk[0]; y++ {
				for x := 0; x < chunk[1]; x++ {
					dst.Set(sx+x, sy+y, avgColor)
				}
			}
		}
	}
	return dst
}

func avgMatrixColor(m [][]color.RGBA) color.Color {
	var r, g, b, a int
	for _, row := range m {
		for _, col := range row {
			r += int(col.R)
			g += int(col.G)
			b += int(col.B)
			a += int(col.A)
		}
	}
	return color.RGBA{uint8(r / (len(m) * len(m[0]))), uint8(g / (len(m) * len(m[0]))), uint8(b / (len(m) * len(m[0]))), uint8(a / (len(m) * len(m[0])))}
}
