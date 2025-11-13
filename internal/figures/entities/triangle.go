package entities

import (
	"github.com/fogleman/gg"
	"math"
)

type Triangle struct {
	FigureProperties
	VertexAngle float64 // один из углов треугольника
}

func (target *Triangle) Props() *FigureProperties {
	return &target.FigureProperties
}

func (target *Triangle) Draw(dc *gg.Context) {
	dc.Push()
	defer dc.Pop()

	if target.VertexAngle <= 0 || target.VertexAngle >= math.Pi {
		target.VertexAngle = math.Pi / 3
	}

	halfBase := target.ROut * math.Sin(target.VertexAngle/2)
	height := target.ROut * math.Cos(target.VertexAngle/2)

	dc.RotateAbout(target.Angle, target.Pos[0], target.Pos[1])

	x1, y1 := target.Pos[0], target.Pos[1]-height                 // верхняя вершина
	x2, y2 := target.Pos[0]-halfBase, target.Pos[1]+target.ROut/2 // нижняя левая
	x3, y3 := target.Pos[0]+halfBase, target.Pos[1]+target.ROut/2 // нижняя правая

	// Построение пути
	dc.NewSubPath()
	dc.MoveTo(x1, y1)
	dc.LineTo(x2, y2)
	dc.LineTo(x3, y3)
	dc.ClosePath()

	target.SetColorParams(dc)

}

func (target *Triangle) Name() string {
	return "triangle"
}
