package generator

//
//import (
//	"DataGenerator/configs/properties"
//	"math"
//	"math/rand"
//	"time"
//
//	"DataGenerator/internal/figures/entities"
//)
//
//type Randomizer struct {
//	rng *rand.Rand
//	cfg properties.Config
//}
//
//func NewRandomizer(cfg properties.Config) *Randomizer {
//	src := rand.NewSource(func() int64 {
//		if cfg.Seed != 0 {
//			return cfg.Seed
//		}
//		return time.Now().UnixNano()
//	}())
//	return &Randomizer{rng: rand.New(src), cfg: cfg}
//}
//
//func (r *Randomizer) randRGBA() [4]float64 {
//	return [4]float64{r.rng.Float64(), r.rng.Float64(), r.rng.Float64(), 1}
//}
//
//func (r *Randomizer) SampleProps() entities.FigureProperties {
//	w := float64(r.cfg.CanvasSize)
//	rMin := r.cfg.SizeRatio[0] * 0.5 * w
//	rMax := r.cfg.SizeRatio[1] * 0.5 * w
//	if rMax < rMin {
//		rMax = rMin
//	}
//	rOut := rMin + r.rng.Float64()*(rMax-rMin)
//
//	margin := r.cfg.MarginPx
//	if margin < 0 {
//		margin = 0
//	}
//	x := rOut + margin + r.rng.Float64()*(w-2*(rOut+margin))
//	y := rOut + margin + r.rng.Float64()*(w-2*(rOut+margin))
//
//	rot := (r.rng.Float64()*2 - 1) * (r.cfg.MaxRotationDeg * math.Pi / 180)
//
//	fill := r.rng.Float64() < r.cfg.FillProbability
//	stroke := !fill || r.rng.Float64() < 0.5
//
//	lwMin, lwMax := r.cfg.LineWidth[0], r.cfg.LineWidth[1]
//	if lwMax < lwMin {
//		lwMax = lwMin
//	}
//	lineWidth := lwMin + r.rng.Float64()*(lwMax-lwMin)
//
//	return entities.FigureProperties{
//		Pos:          [2]float64{x, y},
//		ROut:         rOut,
//		Angle:        rot,
//		FillEnable:   fill,
//		StrokeEnable: stroke,
//		LineWidth:    lineWidth,
//		FigureColor: entities.FigureColor{
//			FillColor:   r.randRGBA(),
//			StrokeColor: r.randRGBA(),
//		},
//	}
//}
