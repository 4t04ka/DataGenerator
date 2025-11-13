package entities

import (
	"github.com/fogleman/gg"
	"math"
)

type Star struct {
	FigureProperties
}

//func NewStar(points int, innerRatio float64) *Star {
//	if points < 3 {
//		points = 3
//	}
//	if innerRatio <= 0 || innerRatio >= 1 {
//		innerRatio = 0.5
//	}
//	return &Star{points: points, innerRatio: innerRatio}
//}

func (target *Star) Props() *FigureProperties {
	return &target.FigureProperties
}

func (s *Star) Name() string { return "star" }

func (target *Star) Draw(dc *gg.Context) {
	dc.Push()
	defer dc.Pop()

	cx, cy := target.Pos[0], target.Pos[1]
	Rout := target.ROut
	Rin := target.ROut * target.InnerRatio

	// Стартовая ориентация «лучом вверх» и общий поворот фигуры
	start := -math.Pi/2 + target.Angle
	step := math.Pi / float64(target.Points) // шаг между внешней и внутренней вершинами

	dc.NewSubPath()
	for i := 0; i < target.Points*2; i++ {
		r := Rout
		if i%2 == 1 {
			r = Rin
		}
		ang := start + float64(i)*step
		x := cx + r*math.Cos(ang)
		y := cy + r*math.Sin(ang)

		if i == 0 {
			dc.MoveTo(x, y)
		} else {
			dc.LineTo(x, y)
		}
	}
	dc.ClosePath()

	target.SetColorParams(dc)

}
