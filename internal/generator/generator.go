package generator

import (
	cnfd "DataGenerator/configs/dataset"
	cnf "DataGenerator/configs/properties"
	"DataGenerator/internal/figures/interface"
	"DataGenerator/internal/generator/effects/scratches"
	"DataGenerator/internal/generator/effects/warp"
	"fmt"
	"github.com/fogleman/gg"
	"image"
	"image/draw"
	"image/png"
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

func saveImage(img image.Image, outDir, baseName string) error {
	//создаём папку, если её нет
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return err
	}

	//собираем полный путь
	outPath := filepath.Join(outDir, fmt.Sprintf("%s.png", baseName))

	f, err := os.Create(outPath)
	if err != nil {
		return err
	}
	defer f.Close()

	// кодируем PNG
	return png.Encode(f, img)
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

	base := dc.Image() // image.Image

	if dataConf.DataType == "dirty" {

		img := base

		// 1) Накладываем царапины на базовое изображение
		b := img.Bounds()
		scr := image.NewNRGBA(b)
		draw.Draw(scr, b, img, b.Min, draw.Src)

		mask := scratches.RenderScratchesMaskFromConfig(b.Dx(), b.Dy(), rng, propConf)
		light := rng.Float64() < 0.7
		scratches.ApplyScratchesOver(scr, mask, light)

		// 2) Теперь искажаем уже поврежденную картинку
		img = warp.SinusoidalWarp(scr, rng, propConf)
		img = warp.ElasticDeformation(img, rng, propConf)

		return saveImage(img, outDir, name)
	}
	return saveImage(base, outDir, name)

}
