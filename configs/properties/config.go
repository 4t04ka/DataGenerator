package properties

import (
	"gopkg.in/yaml.v3"
	"os"
)

type ScratchCfg struct {
	Enabled      bool       `yaml:"enabled"`
	CountRange   [2]int     `yaml:"count_range"`
	LengthPx     [2]float64 `yaml:"length_px"`
	WidthPx      [2]float64 `yaml:"width_px"`
	Alpha        [2]float64 `yaml:"alpha"`
	Kind         string     `yaml:"kind"` // light | dark | mixed (используешь снаружи)
	Curvature    [2]float64 `yaml:"curvature"`
	WobbleAmpPx  [2]float64 `yaml:"wobble_amp_px"`
	WobbleFreq   [2]float64 `yaml:"wobble_freq"`
	BlurSigmaPx  [2]float64 `yaml:"blur_sigma_px"`
	Blend        string     `yaml:"blend"` // over | screen | multiply (если будешь внедрять)
	RingProb     float64    `yaml:"ring_prob"`
	ClusterProb  float64    `yaml:"cluster_prob"`
	ClusterCount [2]int     `yaml:"cluster_count"`
	EdgeBias     float64    `yaml:"edge_bias"`
}

type Config struct {
	RoutMaxProc    float64 `yaml:"RoutMaxProc"` // проценты, 0..100
	RoutMinProc    float64 `yaml:"RoutMinProc"`
	MaxLineWidth   float64 `yaml:"MaxLineWidth"`   // px
	NoiseIntensity float64 `yaml:"NoiseIntensity"` // 0..1 (если нужно)
	PointsMax      int     `yaml:"PointsMax"`
	PointsMin      int     `yaml:"PointsMin"`
	MaxInnerRatio  float64 `yaml:"MaxInnerRatio"`
	MinInnerRatio  float64 `yaml:"MinInnerRatio"`

	WarpAmplitudeRatioX [2]float64 `yaml:"warp_amplitude_ratiox"`
	WarpAmplitudeRatioY [2]float64 `yaml:"warp_amplitude_ratioy"`
	WarpLambdaRatio     [2]float64 `yaml:"warp_lambda_ratio"`
	SigmaRatioProc      [2]float64 `yaml:"sigma_ratio_proc"`
	AlphaRatioProc      [2]float64 `yaml:"alpha_ratio_proc"`

	Scratches  ScratchCfg `yaml:"scratches"`
	MotionBlur struct {
		Enabled  bool       `yaml:"enabled"`
		Prob     float64    `yaml:"prob"`      // 0..1 – вероятность применить
		Length   [2]int     `yaml:"length_px"` // [min,max] длина размытия в пикселях (рекомендуемо 6..24)
		Angle    [2]float64 `yaml:"angle_deg"` // диапазон угла в градусах, напр. [-20, 20]
		Centered bool       `yaml:"centered"`  // true = симметрично вокруг пикселя (естественнее)
		Jitter   bool       `yaml:"jitter"`    // небольшой случайный дрожащий шаг, чтобы убрать полосатость
	} `yaml:"motion_blur"`
}

func (target *Config) LoadConfig(path string) error {
	b, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	if err := yaml.Unmarshal(b, target); err != nil {
		return err
	}
	return nil
}
