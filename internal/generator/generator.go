package generator

import (
	cnfd "DataGenerator/configs/dataset"
	cnf "DataGenerator/configs/properties"
	"DataGenerator/internal/figures/interface"
	"fmt"
	"github.com/fogleman/gg"
	"math/rand"
	"os"
	"path/filepath"
)

type NewRandomFigure struct {
	figure _interface.Figure
}

type Generator struct {
	figure _interface.Figure
}

func NewGenerator(className string) (*Generator, error) {
	ctor, ok := Registry[className]
	if !ok || ctor == nil {
		return nil, fmt.Errorf("unknown class %q", className)
	}
	return &Generator{figure: ctor()}, nil
}

func saveImage(dc *gg.Context, outDir, baseName string) error {
	//создаём папку, если её нет
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return err
	}

	//собираем полный путь
	outPath := filepath.Join(outDir, fmt.Sprintf("%s.png", baseName))
	fmt.Printf(outPath)

	return dc.SavePNG(outPath)
}

func (g *Generator) Made(dc *gg.Context, rng *rand.Rand, propConf *cnf.Config, dataConf *cnfd.DataConfig, name, outDir string) error {
	p := g.figure.Props()
	p.RandomProperties(rng, propConf, dataConf)

	// Фон (делаем непрозрачным)
	bg := p.BackgroundColor.Color
	if bg[3] <= 0 {
		bg[3] = 1
	} // фон нельзя делать прозрачным
	dc.SetRGBA(bg[0], bg[1], bg[2], bg[3])
	dc.DrawRectangle(0, 0, float64(dc.Width()), float64(dc.Height()))
	dc.Fill()

	// Гарантии видимости
	if !p.FillEnable && !p.StrokeEnable {
		p.StrokeEnable = true
	}
	if p.StrokeEnable && p.LineWidth < 0.5 {
		p.LineWidth = 0.5
	}
	clamp := func(a float64) float64 {
		if a < 0.25 {
			return 0.25
		}
		if a > 1 {
			return 1
		}
		return a
	}
	if p.FillEnable {
		p.FillColor[3] = clamp(p.FillColor[3])
	}
	if p.StrokeEnable {
		p.StrokeColor[3] = clamp(p.StrokeColor[3])
	}

	g.figure.Draw(dc)

	return saveImage(dc, outDir, name)
}
