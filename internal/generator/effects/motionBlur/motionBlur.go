package motionblur

import (
	"image"
	"image/color"
	"image/draw"
	"math"
	"math/rand"
)

// Bilinear sampling (NRGBA in/out).
func sampleBilinear(img image.Image, fx, fy float64) color.NRGBA {
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()

	if fx < 0 {
		fx = 0
	}
	if fy < 0 {
		fy = 0
	}
	if fx > float64(w-1) {
		fx = float64(w - 1)
	}
	if fy > float64(h-1) {
		fy = float64(h - 1)
	}

	x0 := int(math.Floor(fx))
	y0 := int(math.Floor(fy))
	x1 := x0 + 1
	y1 := y0 + 1
	if x1 >= w {
		x1 = w - 1
	}
	if y1 >= h {
		y1 = h - 1
	}

	dx := fx - float64(x0)
	dy := fy - float64(y0)

	c00 := color.NRGBAModel.Convert(img.At(b.Min.X+x0, b.Min.Y+y0)).(color.NRGBA)
	c10 := color.NRGBAModel.Convert(img.At(b.Min.X+x1, b.Min.Y+y0)).(color.NRGBA)
	c01 := color.NRGBAModel.Convert(img.At(b.Min.X+x0, b.Min.Y+y1)).(color.NRGBA)
	c11 := color.NRGBAModel.Convert(img.At(b.Min.X+x1, b.Min.Y+y1)).(color.NRGBA)

	lerp := func(a, b uint8, t float64) uint8 {
		return uint8(float64(a)*(1-t) + float64(b)*t + 0.5)
	}

	r0 := lerp(c00.R, c10.R, dx)
	g0 := lerp(c00.G, c10.G, dx)
	b0 := lerp(c00.B, c10.B, dx)
	a0 := lerp(c00.A, c10.A, dx)

	r1 := lerp(c01.R, c11.R, dx)
	g1 := lerp(c01.G, c11.G, dx)
	b1 := lerp(c01.B, c11.B, dx)
	a1 := lerp(c01.A, c11.A, dx)

	return color.NRGBA{
		R: lerp(r0, r1, dy),
		G: lerp(g0, g1, dy),
		B: lerp(b0, b1, dy),
		A: lerp(a0, a1, dy),
	}
}

// MotionBlur усредняет выборки вдоль линии заданной длины и угла.
// lengthPx — количество пикселей в следе (эффективная длина).
// angleDeg — угол в градусах (0° — вправо, 90° — вниз).
// If lengthPx < 2 → вернёт копию без изменения.
func MotionBlur(src image.Image, lengthPx int, angleDeg float64) *image.NRGBA {
	if lengthPx < 2 {
		// безопасная копия
		b := src.Bounds()
		out := image.NewNRGBA(b)
		draw.Draw(out, b, src, b.Min, draw.Src)
		return out
	}
	b := src.Bounds()
	w, h := b.Dx(), b.Dy()
	dst := image.NewNRGBA(b)

	// направление
	theta := angleDeg * math.Pi / 180.0
	ux := math.Cos(theta) // единичный вектор
	uy := math.Sin(theta)

	// семплируем по t ∈ [-0.5, 0.5] * (lengthPx-1)
	// шаг равномерный, веса — треугольные (больше центр, мягче края)
	n := lengthPx
	if n%2 == 0 {
		n++
	} // нечётное число выборок приятнее смотрится
	if n < 3 {
		n = 3
	}

	// предрасчёт смещений и весов
	offsets := make([][2]float64, n)
	weights := make([]float64, n)
	sumW := 0.0
	half := float64(n-1) / 2

	for i := 0; i < n; i++ {
		t := (float64(i) - half) / half // t ∈ [-1,1]
		d := t * float64(lengthPx-1) / 2.0
		offsets[i][0] = d * ux
		offsets[i][1] = d * uy

		// треугольное окно: w = 1 - |t|
		w := 1.0 - math.Abs(t)
		weights[i] = w
		sumW += w
	}
	invSum := 1.0 / sumW
	for i := range weights {
		weights[i] *= invSum
	}

	// проход по пикселям
	for y := 0; y < h; y++ {
		fy := float64(y)
		for x := 0; x < w; x++ {
			fx := float64(x)

			var rAcc, gAcc, bAcc, aAcc float64
			for i := 0; i < n; i++ {
				s := sampleBilinear(src, fx+offsets[i][0], fy+offsets[i][1])
				wk := weights[i]
				rAcc += wk * float64(s.R)
				gAcc += wk * float64(s.G)
				bAcc += wk * float64(s.B)
				aAcc += wk * float64(s.A)
			}
			di := dst.PixOffset(b.Min.X+x, b.Min.Y+y)
			dst.Pix[di+0] = uint8(rAcc + 0.5)
			dst.Pix[di+1] = uint8(gAcc + 0.5)
			dst.Pix[di+2] = uint8(bAcc + 0.5)
			dst.Pix[di+3] = uint8(aAcc + 0.5)
		}
	}
	return dst
}

// случайные параметры из диапазонов.
func MotionBlurRandom(src image.Image, rng *rand.Rand, lengthMin, lengthMax int, angleMinDeg, angleMaxDeg float64) *image.NRGBA {
	if lengthMax < lengthMin {
		lengthMax = lengthMin
	}
	L := lengthMin + rng.Intn(lengthMax-lengthMin+1)
	ang := angleMinDeg + rng.Float64()*(angleMaxDeg-angleMinDeg)
	return MotionBlur(src, L, ang)
}
