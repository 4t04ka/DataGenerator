package dataset

import (
	"gopkg.in/yaml.v3"
	"os"
)

type DataConfig struct {
	CanvasSize       int      `yaml:"canvas_size"`
	OutputDir        string   `yaml:"output_dir"`
	Classes          []string `yaml:"classes"`
	PathForClean     string   `yaml:"path_for_clean"`
	PathForDirty     string   `yaml:"path_for_dirty"`
	PlanForEachClass int      `yaml:"plan_for_each_class"`
	DataType         string   `yaml:"data_type"`
}

func (target *DataConfig) LoadConfig(path string) error {
	b, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	if err := yaml.Unmarshal(b, target); err != nil {
		return err
	}
	return nil
}
