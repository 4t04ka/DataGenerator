package generator

//
//import (
//	"DataGenerator/configs/properties"
//	"os"
//
//	"gopkg.in/yaml.v3"
//)
//
//func LoadConfig(path string) (*properties.Config, error) {
//	var c properties.Config
//	b, err := os.ReadFile(path)
//	if err != nil {
//		return &c, err
//	}
//	if err := yaml.Unmarshal(b, &c); err != nil {
//		return &c, err
//	}
//	setDefaults(&c)
//	return &c, nil
//}
//
//func setDefaults(c *properties.Config) {
//	if c.MaxLineWidth < 0 {
//		c.MaxLineWidth = 0
//	}
//	if c.NoiseIntensity < 0 {
//		c.NoiseIntensity = 0
//	}
//	if c.NoiseIntensity > 1 {
//		c.NoiseIntensity = 1
//	}
//}
