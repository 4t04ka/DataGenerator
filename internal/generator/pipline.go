package generator

//
//import (
//	"DataGenerator/configs/properties"
//	"fmt"
//	"image"
//	"image/color"
//	"image/draw"
//	"image/png"
//	"math/rand"
//	"os"
//	"path/filepath"
//	"slices"
//	"strings"
//
//	"github.com/fogleman/gg"
//
//	"DataGenerator/internal/figures/entities"
//	iface "DataGenerator/internal/figures/interface"
//)
//
//// Run — главный конвейер генерации
//func Run(cfg properties.Config) error {
//	randGen := NewRandomizer(cfg)
//
//	// детерминированный обход (map-порядок в Go не фиксирован)
//	splitKeys := make([]string, 0, len(cfg.Splits))
//	for k := range cfg.Splits {
//		splitKeys = append(splitKeys, k)
//	}
//	slices.Sort(splitKeys)
//
//	classNames := slices.Clone(cfg.Classes)
//	slices.Sort(classNames)
//
//	for _, split := range splitKeys {
//		count := cfg.Splits[split]
//
//		for _, className := range classNames {
//			factory, ok := Registry[className]
//			if !ok {
//				return fmt.Errorf("unknown figure class: %q", className)
//			}
//
//			outDir := filepath.Join(cfg.OutputDir, split, className)
//			if err := os.MkdirAll(outDir, 0o755); err != nil {
//				return err
//			}
//
//			for i := 0; i < count; i++ {
//				// 1) холст + фон
//				dc := gg.NewContext(cfg.CanvasSize, cfg.CanvasSize)
//				bg := cfg.BackgroundColor
//				dc.SetRGB255(bg[0], bg[1], bg[2])
//				dc.Clear()
//
//				// 2) фигура
//				fig := factory() // iface.Figure
//
//				// 3) случайные пропсы
//				props := randGen.SampleProps()
//
//				// если звезда — пробросим конфигурируемые поля
//				if s, ok := fig.(*entities.Star); ok {
//					s.Points = cfg.StarPoints
//					s.InnerRatio = cfg.StarInnerRatio
//				}
//
//				// 4) назначаем пропсы и рисуем
//				setProps(fig, props)
//				fig.Draw(dc)
//
//				// 5) опциональный шум для noisy-сплитов
//				img := dc.Image()
//				if isNoisySplit(split) && cfg.NoiseIntensity > 0 {
//					img = applySimpleNoise(img, cfg.NoiseIntensity, randGen.rng)
//				}
//
//				// 6) сохранение
//				name := fmt.Sprintf("%s_%06d.png", className, i)
//				path := filepath.Join(outDir, name)
//				if err := savePNG(path, img); err != nil {
//					return err
//				}
//			}
//		}
//	}
//	return nil
//}
//
//// setProps — единая точка установки пропсов для фигур
//func setProps(f iface.Figure, p entities.FigureProperties) {
//	// предполагается реализация SetProps(entities.FigureProperties)
//	type withProps interface {
//		SetProps(entities.FigureProperties)
//	}
//	if wp, ok := f.(withProps); ok {
//		wp.SetProps(p)
//		return
//	}
//	// если кто-то её не реализовал — явно падать, чтобы не тихо игнорировать
//	panic("figure does not implement SetProps(FigureProperties)")
//}
//
//func isNoisySplit(name string) bool {
//	return strings.Contains(strings.ToLower(name), "noisy")
//}
//
//// простой шум: «соль/перец» + лёгкое гаусс-подобное смещение каналов
//func applySimpleNoise(src image.Image, intensity float64, rng *rand.Rand) image.Image {
//	b := src.Bounds()
//	dst := image.NewRGBA(b)
//	draw.Draw(dst, b, src, b.Min, draw.Src)
//
//	// соль/перец — 2% * intensity пикселей
//	spN := int(float64(b.Dx()*b.Dy()) * 0.02 * intensity)
//	for i := 0; i < spN; i++ {
//		x := b.Min.X + rng.Intn(b.Dx())
//		y := b.Min.Y + rng.Intn(b.Dy())
//		if rng.Float64() < 0.5 {
//			dst.Set(x, y, color.RGBA{0, 0, 0, 255})
//		} else {
//			dst.Set(x, y, color.RGBA{255, 255, 255, 255})
//		}
//	}
//
//	// лёгкое смещение каналов у 15% * intensity пикселей
//	gN := int(float64(b.Dx()*b.Dy()) * 0.15 * intensity)
//	clamp := func(v int) uint8 {
//		if v < 0 {
//			return 0
//		}
//		if v > 255 {
//			return 255
//		}
//		return uint8(v)
//	}
//	for i := 0; i < gN; i++ {
//		x := b.Min.X + rng.Intn(b.Dx())
//		y := b.Min.Y + rng.Intn(b.Dy())
//		r, g, bl, a := dst.At(x, y).RGBA()
//		off := int(rng.NormFloat64() * 20.0) // σ≈20
//		dst.Set(x, y, color.NRGBA{
//			R: clamp(int(r>>8) + off),
//			G: clamp(int(g>>8) + off),
//			B: clamp(int(bl>>8) + off),
//			A: uint8(a >> 8),
//		})
//	}
//	return dst
//}
//
//func savePNG(path string, img image.Image) error {
//	f, err := os.Create(path)
//	if err != nil {
//		return err
//	}
//	defer f.Close()
//	return png.Encode(f, img) // ← вместо gg.SavePNGWriter
//}
