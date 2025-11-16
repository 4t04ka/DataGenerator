// scratches/scratches.go
package scratches

import (
	prop "DataGenerator/configs/properties"
	"image/color"

	"github.com/fogleman/gg"

	"image"
	"image/draw"
	"math"
	"math/rand"
)

// Публичная точка входа: строим маску царапин из уже существующего Config
func RenderScratchesMaskFromConfig(w, h int, rng *rand.Rand, cfg *prop.Config) *image.RGBA {
	mask := image.NewRGBA(image.Rect(0, 0, w, h))
	draw.Draw(mask, mask.Bounds(), &image.Uniform{color.NRGBA{0, 0, 0, 0}}, image.Point{}, draw.Src)

	dc := gg.NewContextForRGBA(mask)

	ni := clamp01(cfg.NoiseIntensity)

	// 1) Более реалистичное количество
	countMin := 2 + int(5*ni)
	countMax := countMin + 4
	n := rng.Intn(countMax-countMin+1) + countMin

	minDim := float64(min(w, h))

	// 2) Длина — короче, но разнообразная
	lenMin := 0.06 * minDim
	lenMax := 0.65 * minDim

	// 3) Толщина — тонкие линии по умолчанию
	widthMin := 1.0
	widthMax := 2.0

	// 4) Прозрачность — минимальная, чтобы были едва видимые
	alphaMin := 0.20
	alphaMax := 0.50

	// лёгкий blur без размывания
	blurSigma := 0.15

	for i := 0; i < n; i++ {
		L := lerp(lenMin, lenMax, rng.Float64())
		wid := lerp(widthMin, widthMax, rng.Float64())
		a := lerp(alphaMin, alphaMax, rng.Float64())

		// более “ломаный” характер
		curv := lerp(0.0, 0.35, rng.Float64())
		wobAmp := lerp(0.4, 1.2, rng.Float64())
		wobFreq := lerp(3.0, 8.0, rng.Float64())

		x0, y0 := randomStart(w, h, 0.3, rng)
		path := randomPolyline(x0, y0, L, curv, wobAmp, wobFreq, rng)

		dc.Push()
		dc.SetRGBA(1, 1, 1, a)
		dc.SetLineCapRound()
		dc.SetLineJoinRound()
		dc.SetLineWidth(wid)
		dc.NewSubPath()
		dc.MoveTo(path[0].X, path[0].Y)
		for k := 1; k < len(path); k++ {
			dc.LineTo(path[k].X, path[k].Y)
		}
		dc.Stroke()
		dc.Pop()
	}

	// 5) добавляем микроцарапины (почти как шум)
	microN := n * 2
	for i := 0; i < microN; i++ {
		x := rng.Float64() * float64(w)
		y := rng.Float64() * float64(h)
		a := lerp(0.05, 0.12, rng.Float64())

		dc.SetRGBA(1, 1, 1, a)
		dc.DrawCircle(x, y, rng.Float64()*0.6+0.2)
		dc.Fill()
	}

	if blurSigma > 0 {
		mask = gaussianBlurRGBA(mask, blurSigma)
	}
	return mask
}

// Применение маски к изображению (простое "over")
func ApplyScratchesOver(dst *image.NRGBA, mask *image.RGBA, light bool) {
	w, h := dst.Bounds().Dx(), dst.Bounds().Dy()

	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			di := dst.PixOffset(x, y)
			mi := mask.PixOffset(x, y)

			a := float64(mask.Pix[mi+3]) / 255
			if a == 0 {
				continue
			}

			R := float64(dst.Pix[di+0]) / 255
			G := float64(dst.Pix[di+1]) / 255
			B := float64(dst.Pix[di+2]) / 255

			// яркие царапины
			if light {
				// screen = 1 - (1-Src)*(1-Dst)
				R = 1 - (1-R)*(1-a)
				G = 1 - (1-G)*(1-a)
				B = 1 - (1-B)*(1-a)
			} else {
				// multiply = D * (1 - a)
				R = R * (1 - a)
				G = G * (1 - a)
				B = B * (1 - a)
			}

			dst.Pix[di+0] = uint8(clamp01(R)*255 + 0.5)
			dst.Pix[di+1] = uint8(clamp01(G)*255 + 0.5)
			dst.Pix[di+2] = uint8(clamp01(B)*255 + 0.5)
		}
	}
}

// ---------- Хелперы ----------

type pt struct{ X, Y float64 }

func randomStart(w, h int, edgeBias float64, rng *rand.Rand) (float64, float64) {
	edgeBias = clamp01(edgeBias)
	if rng.Float64() < edgeBias {
		switch rng.Intn(4) {
		case 0:
			return rng.Float64() * float64(w), 0
		case 1:
			return rng.Float64() * float64(w), float64(h - 1)
		case 2:
			return 0, rng.Float64() * float64(h)
		default:
			return float64(w - 1), rng.Float64() * float64(h)
		}
	}
	return rng.Float64() * float64(w), rng.Float64() * float64(h)
}

func randomPolyline(x0, y0, length, curvature, wobbleAmp, wobbleFreq float64, rng *rand.Rand) []pt {
	steps := clampInt(int(length/6), 3, 64)
	theta := rng.Float64() * 2 * math.Pi
	out := make([]pt, 0, steps+1)
	out = append(out, pt{x0, y0})
	seg := length / float64(steps)

	for i := 1; i <= steps; i++ {
		t := float64(i) / float64(steps)
		dir := theta + curvature*(t-0.5)*math.Pi

		x := out[i-1].X + seg*math.Cos(dir)
		y := out[i-1].Y + seg*math.Sin(dir)

		// поперечная «дрожь»
		nx, ny := -math.Sin(dir), math.Cos(dir)
		wob := wobbleAmp * math.Sin(2*math.Pi*wobbleFreq*t+2*math.Pi*rng.Float64())
		x += nx * wob
		y += ny * wob

		out = append(out, pt{x, y})
	}
	return out
}

func gaussianBlurRGBA(src *image.RGBA, sigma float64) *image.RGBA {
	if sigma <= 0 {
		return src
	}
	radius := int(math.Ceil(3 * sigma))
	if radius < 1 {
		return src
	}
	k := make([]float64, 2*radius+1)
	sum := 0.0
	for i := -radius; i <= radius; i++ {
		v := math.Exp(-(float64(i) * float64(i)) / (2 * sigma * sigma))
		k[i+radius] = v
		sum += v
	}
	for i := range k {
		k[i] /= sum
	}

	b := src.Bounds()
	w, h := b.Dx(), b.Dy()

	// X-проход
	tmp := image.NewRGBA(b)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			var rAcc, gAcc, bAcc, aAcc float64
			for j := -radius; j <= radius; j++ {
				xx := x + j
				if xx < 0 {
					xx = 0
				}
				if xx >= w {
					xx = w - 1
				}
				i := src.PixOffset(b.Min.X+xx, b.Min.Y+y)
				wk := k[j+radius]
				rAcc += wk * float64(src.Pix[i+0])
				gAcc += wk * float64(src.Pix[i+1])
				bAcc += wk * float64(src.Pix[i+2])
				aAcc += wk * float64(src.Pix[i+3])
			}
			o := tmp.PixOffset(b.Min.X+x, b.Min.Y+y)
			tmp.Pix[o+0] = uint8(clamp01(rAcc/255.0)*255 + 0.5)
			tmp.Pix[o+1] = uint8(clamp01(gAcc/255.0)*255 + 0.5)
			tmp.Pix[o+2] = uint8(clamp01(bAcc/255.0)*255 + 0.5)
			tmp.Pix[o+3] = uint8(clamp01(aAcc/255.0)*255 + 0.5)
		}
	}

	// Y-проход
	dst := image.NewRGBA(b)
	for x := 0; x < w; x++ {
		for y := 0; y < h; y++ {
			var rAcc, gAcc, bAcc, aAcc float64
			for j := -radius; j <= radius; j++ {
				yy := y + j
				if yy < 0 {
					yy = 0
				}
				if yy >= h {
					yy = h - 1
				}
				i := tmp.PixOffset(b.Min.X+x, b.Min.Y+yy)
				wk := k[j+radius]
				rAcc += wk * float64(tmp.Pix[i+0])
				gAcc += wk * float64(tmp.Pix[i+1])
				bAcc += wk * float64(tmp.Pix[i+2])
				aAcc += wk * float64(tmp.Pix[i+3])
			}
			o := dst.PixOffset(b.Min.X+x, b.Min.Y+y)
			dst.Pix[o+0] = uint8(clamp01(rAcc/255.0)*255 + 0.5)
			dst.Pix[o+1] = uint8(clamp01(gAcc/255.0)*255 + 0.5)
			dst.Pix[o+2] = uint8(clamp01(bAcc/255.0)*255 + 0.5)
			dst.Pix[o+3] = uint8(clamp01(aAcc/255.0)*255 + 0.5)
		}
	}
	return dst
}

func lerp(a, b, t float64) float64 { return a + (b-a)*t }

func clamp01(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func clampInt(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
