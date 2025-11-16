package entities

import (
	cnfd "DataGenerator/configs/dataset"
	cnf "DataGenerator/configs/properties"
	//_ "DataGenerator/internal/generator"
	"github.com/fogleman/gg"
	"math"
	"math/rand"
	_ "time"
)

type FigureColor struct {
	FillColor   [4]float64
	StrokeColor [4]float64
}

type BackgroundColor struct {
	Color [4]float64
}

type FigureProperties struct {
	Pos          [2]float64
	Angle        float64
	ROut         float64
	StrokeEnable bool
	FillEnable   bool
	LineWidth    float64
	FigureColor
	BackgroundColor

	InnerRatio float64
	Points     int
}

// установка параметров фигур при определенных флагах
func (target *FigureProperties) SetColorParams(dc *gg.Context) {
	switch {
	case target.FillEnable && target.StrokeEnable:
		dc.SetRGBA(target.FillColor[0], target.FillColor[1], target.FillColor[2], target.FillColor[3])
		dc.FillPreserve()
		dc.SetLineWidth(target.LineWidth)
		dc.SetRGBA(target.StrokeColor[0], target.StrokeColor[1], target.StrokeColor[2], target.StrokeColor[3])
		dc.Stroke()
	case target.FillEnable:
		dc.SetRGBA(target.FillColor[0], target.FillColor[1], target.FillColor[2], target.FillColor[3])
		dc.Fill()
	case target.StrokeEnable:
		dc.SetLineWidth(target.LineWidth)
		dc.SetRGBA(target.StrokeColor[0], target.StrokeColor[1], target.StrokeColor[2], target.StrokeColor[3])
		dc.Stroke()
	}
}

func GenerateColorParams(rng *rand.Rand) [4]float64 {
	return [4]float64{rng.Float64(), rng.Float64(), rng.Float64(), 1}

}

func randColorWithContrast(base [4]float64, rng *rand.Rand) [4]float64 {
	const minLumDiff = 0.35
	const minRgbDist = 0.70

	luminance := func(c [4]float64) float64 {
		return 0.2126*c[0] + 0.7152*c[1] + 0.0722*c[2]
	}
	baseLum := luminance(base)

	for i := 0; i < 256; i++ {
		c := [4]float64{rng.Float64(), rng.Float64(), rng.Float64(), 1}
		lum := luminance(c)
		if math.Abs(lum-baseLum) < minLumDiff {
			continue
		}
		dr, dg, db := c[0]-base[0], c[1]-base[1], c[2]-base[2]
		if math.Sqrt(dr*dr+dg*dg+db*db) < minRgbDist {
			continue
		}
		return c
	}
	// fallback — если вдруг не нашли
	return [4]float64{1 - base[0], 1 - base[1], 1 - base[2], 1}
}

func (target *FigureProperties) RandomProperties(rng *rand.Rand, cfg *cnf.Config, cfgd *cnfd.DataConfig) {

	size := float64(cfgd.CanvasSize)

	//установка угла поворота фигуры
	target.Angle = rng.Float64() * 2 * math.Pi

	//установка внешенего радиуса фигуры
	target.ROut =
		cfg.RoutMinProc*size/100 + rng.Float64()*(cfg.RoutMaxProc-cfg.RoutMinProc)*size/100

	// установка толщины контура
	target.LineWidth = rng.Float64() * cfg.MaxLineWidth

	// установка параметров заливки фона и цвета контура
	target.FillEnable = false
	if zn := rng.Float64(); zn >= 0.5 {
		target.FillEnable = true
	}

	target.StrokeEnable = false
	if zn := rng.Float64(); zn >= 0.5 {
		target.StrokeEnable = true
	}

	//Установка цвета фона
	target.BackgroundColor.Color = GenerateColorParams(rng)

	//установка параметров заливки фигуры
	target.FigureColor.FillColor = randColorWithContrast(target.BackgroundColor.Color, rng)
	target.FigureColor.StrokeColor = randColorWithContrast(target.FigureColor.FillColor, rng)

	//установка цветом при отсутствии контура
	if !target.StrokeEnable {
		target.FillEnable = true
		target.FigureColor.FillColor = randColorWithContrast(target.BackgroundColor.Color, rng)
	} else {
		target.FigureColor.StrokeColor = randColorWithContrast(target.BackgroundColor.Color, rng)

	}

	// минимальная видимая толщина, если контур включен
	if target.StrokeEnable && target.LineWidth < 1.0 {
		target.LineWidth = 2.0
	}

	//установка позиции фигуры
	target.Pos[0] = (size - target.ROut) - rng.Float64()*(size-2*target.ROut)
	target.Pos[1] = (size - target.ROut) - rng.Float64()*(size-2*target.ROut)

	//параметры генерации отдельно для звезды
	target.InnerRatio = cfg.MinInnerRatio + rng.Float64()*(cfg.MaxInnerRatio-cfg.MinInnerRatio)
	target.Points = cfg.PointsMin + rng.Intn(cfg.PointsMax-cfg.PointsMin)

}
