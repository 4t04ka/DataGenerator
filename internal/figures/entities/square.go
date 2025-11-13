package entities

import (
	"github.com/fogleman/gg"
	"math"
)

type Square struct {
	FigureProperties
}

func (target *Square) Props() *FigureProperties {
	return &target.FigureProperties
}

func (target *Square) Draw(dc *gg.Context) {
	dc.Push()
	defer dc.Pop()

	dc.RotateAbout(target.Angle, target.Pos[0], target.Pos[1])

	a := target.ROut * math.Sqrt2
	dc.DrawRectangle(target.Pos[0]-a/2, target.Pos[1]-a/2, a, a)

	target.SetColorParams(dc)
}

func (target *Square) Name() string {
	return "square"
}
