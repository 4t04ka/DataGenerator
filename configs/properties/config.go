package properties

import (
	"gopkg.in/yaml.v3"
	"os"
)

type Config struct {
	RoutMaxProc    float64 `yaml:"RoutMaxProc"` // проценты, 0..100
	RoutMinProc    float64 `yaml:"RoutMinProc"`
	MaxLineWidth   float64 `yaml:"MaxLineWidth"`   // px
	NoiseIntensity float64 `yaml:"NoiseIntensity"` // 0..1 (если нужно)
	PointsMax      int     `yaml:"PointsMax"`
	PointsMin      int     `yaml:"PointsMin"`
	MaxInnerRatio  float64 `yaml:"MaxInnerRatio"`
	MinInnerRatio  float64 `yaml:"MinInnerRatio"`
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
