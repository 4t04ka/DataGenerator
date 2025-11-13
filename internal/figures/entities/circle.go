package entities

import (
	"github.com/fogleman/gg"
)

type Circle struct {
	FigureProperties
}

func (target *Circle) Props() *FigureProperties {
	return &target.FigureProperties
}

func (target *Circle) Draw(dc *gg.Context) {
	dc.Push()
	defer dc.Pop()

	dc.DrawCircle(target.Pos[0], target.Pos[1], target.ROut)

	target.SetColorParams(dc)
}

func (target *Circle) Name() string {
	return "circle"
}
