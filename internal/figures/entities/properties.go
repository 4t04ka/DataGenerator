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
	return [4]float64{rng.Float64(), rng.Float64(), rng.Float64(), rng.Float64()}

}

func (target *FigureProperties) RandomProperties(rng *rand.Rand, cfg *cnf.Config, cfgd *cnfd.DataConfig) {

	size := float64(cfgd.CanvasSize)

	//установка угла поворота фигуры
	target.Angle = rng.Float64() * 2 * math.Pi

	//установка внешенего радиуса фигуры
	target.ROut =
		cfg.RoutMinProc*size/100 + rng.Float64()*(cfg.RoutMaxProc-cfg.RoutMinProc)*size/100

	//установка параметров заливки фигуры
	target.FigureColor.StrokeColor = GenerateColorParams(rng)
	target.FigureColor.FillColor = GenerateColorParams(rng)

	//Установка цвета фона
	target.BackgroundColor.Color = GenerateColorParams(rng)

	//проверка на полную прорачность
	if target.FigureColor.StrokeColor[3] == 0 {
		target.FigureColor.StrokeColor[3] = 0.1
	}

	// установка толщины контура
	target.LineWidth = rng.Float64() * cfg.MaxLineWidth

	//проверка на толщину линии при прозрачной заливке
	if target.FigureColor.FillColor[3] == 0 && target.LineWidth == 0 {
		target.LineWidth = 0.1
	}

	// установка параметров заливки фона и цвета контура
	target.FillEnable = false
	if zn := rng.Float64(); zn >= 0.5 {
		target.FillEnable = true
	}

	target.StrokeEnable = false
	if zn := rng.Float64(); zn >= 0.5 {
		target.StrokeEnable = true
	}

	//установка позиции фигуры
	target.Pos[0] = (size - target.ROut) - rng.Float64()*(size-2*target.ROut)
	target.Pos[1] = (size - target.ROut) - rng.Float64()*(size-2*target.ROut)

	//параметры генерации отдельно для звезды
	target.InnerRatio = cfg.MinInnerRatio + rng.Float64()*(cfg.MaxInnerRatio-cfg.MinInnerRatio)
	target.Points = cfg.PointsMin + rng.Intn(cfg.PointsMax-cfg.PointsMin)

}
