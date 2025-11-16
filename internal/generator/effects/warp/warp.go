package warp

import (
	"DataGenerator/configs/properties"
	//"github.com/fogleman/gg"
	"image"
	"math"
	"math/rand"
)

func SinusoidalWarp(src image.Image, rng *rand.Rand, cfg *properties.Config) image.Image {
	//загружаем параметры картинки источника
	bounds := src.Bounds()
	width := bounds.Dx()
	height := bounds.Dy()
	withWrap := image.NewNRGBA(bounds)

	//инициализируем параметры
	A := float64(width) * (cfg.WarpAmplitudeRatioX[0] + (cfg.WarpAmplitudeRatioX[1]-cfg.WarpAmplitudeRatioX[0])*rng.Float64())
	B := float64(height) * (cfg.WarpAmplitudeRatioY[0] + (cfg.WarpAmplitudeRatioY[1]-cfg.WarpAmplitudeRatioY[0])*rng.Float64())
	l := float64(width) * (cfg.WarpLambdaRatio[0] + (cfg.WarpLambdaRatio[1]-cfg.WarpLambdaRatio[0])*rng.Float64())

	var dx, dy, sx, sy float64

	for x := 0; x < width; x++ {
		for y := 0; y < height; y++ {

			dx = A * math.Sin(2.0*math.Pi*float64(y)/l)
			dy = B * math.Sin(2.0*math.Pi*float64(x)/l)

			sx = float64(x) + dx
			sy = float64(y) + dy

			//проверка на выход за холст
			if sx < 0 {
				sx = 0
			}
			if sx >= float64(width) {
				sx = float64(width - 1)
			}
			if sy < 0 {
				sy = 0
			}
			if sy >= float64(height) {
				sy = float64(height - 1)
			}

			//устанавливаем в нужных оординатах цвета картинки источника
			srcColor := src.At(int(sx), int(sy))
			withWrap.Set(x, y, srcColor)
		}
	}
	return withWrap
}

func ElasticDeformation(src image.Image, rng *rand.Rand, cfg *properties.Config) image.Image {
	bounds := src.Bounds()
	width := bounds.Dx()
	height := bounds.Dy()

	//создаем поля смещений по x и y
	fieldX := make([][]float64, height)
	for i := 0; i < height; i++ {
		fieldX[i] = make([]float64, width)
		for j := 0; j < width; j++ {
			fieldX[i][j] = -1.0 + rng.Float64()*2
		}
	}
	fieldY := make([][]float64, height)
	for i := 0; i < height; i++ {
		fieldY[i] = make([]float64, width)
		for j := 0; j < width; j++ {
			fieldY[i][j] = -1.0 + rng.Float64()*2
		}
	}

	//указываем размазанность насколько сильным будет усреднение соседей
	sigmaMin := cfg.SigmaRatioProc[0]
	sigmaMax := cfg.SigmaRatioProc[1]
	sigmaRatio := sigmaMin + rng.Float64()*(sigmaMax-sigmaMin)
	sigma := float64(height) * sigmaRatio

	//альфа
	alphaMin := cfg.AlphaRatioProc[0]
	alphaMax := cfg.AlphaRatioProc[1]
	alphaRatio := alphaMin + rng.Float64()*(alphaMax-alphaMin)
	alpha := float64(height) * alphaRatio

	//радиус ядра традиционно
	radius := int(math.Ceil(3 * sigma))
	if radius < 1 {
		radius = 1
	}

	//создание ядра
	sum := 0.0
	kernel := make([]float64, radius*2+1)
	for i := -radius; i < radius+1; i++ {
		x := float64(i)
		g := math.Exp(-(x * x) / (2 * sigma * sigma))
		kernel[i+radius] = g
		sum += g
	}

	//нормируем
	for i := 0; i < 2*radius+1; i++ {
		kernel[i] = kernel[i] / sum
	}

	//размываем поля x и y
	blurFieldX := Blur(fieldX, kernel)
	blurFieldY := Blur(fieldY, kernel)

	//применяем к картинке
	withWrap := image.NewNRGBA(bounds)

	var dx, dy, sx, sy float64

	for x := 0; x < width; x++ {
		for y := 0; y < height; y++ {

			dx = blurFieldX[y][x] * alpha
			dy = blurFieldY[y][x] * alpha

			sx = float64(x) + dx
			sy = float64(y) + dy

			//проверка на выход за холст
			if sx < 0 {
				sx = 0
			}
			if sx >= float64(width) {
				sx = float64(width - 1)
			}
			if sy < 0 {
				sy = 0
			}
			if sy >= float64(height) {
				sy = float64(height - 1)
			}

			//устанавливаем в нужных оординатах цвета картинки источника
			srcColor := src.At(int(sx), int(sy))
			withWrap.Set(x, y, srcColor)
		}
	}
	return withWrap
}

func Blur(srcField [][]float64, kernel []float64) [][]float64 {
	var tmp, blurOut [][]float64
	rad := (len(kernel) / 2)
	width := len(srcField[0])
	height := len(srcField)

	//сначала размытие по x в матрицу tmp
	tmp = copyField(srcField)
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			val := 0.0
			for j := -rad; j <= rad; j++ {
				coord := x + j
				if coord < 0 {
					coord = 0
				}
				if coord >= width {
					coord = width - 1
				}
				val += kernel[j+rad] * srcField[y][coord]
			}
			tmp[y][x] = val
		}
	}

	//теперь размываем по y ту матрицу, которая получилась из размывания x
	blurOut = copyField(srcField)

	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			val := 0.0
			for j := -rad; j <= rad; j++ {
				coord := y + j
				if coord < 0 {
					coord = 0
				}
				if coord >= height {
					coord = height - 1
				}
				val += kernel[j+rad] * tmp[coord][x]
			}
			blurOut[y][x] = val
		}
	}
	return blurOut
}

func copyField(field [][]float64) [][]float64 {
	h := len(field)
	if h == 0 {
		return nil
	}
	w := len(field[0])

	out := make([][]float64, h)
	for y := 0; y < h; y++ {
		out[y] = make([]float64, w)
		copy(out[y], field[y]) // ← копируем строку полностью
	}
	return out
}
