package main

import (
	cnf "DataGenerator/configs"
	mcnf "DataGenerator/configs/dataset"
	pcnf "DataGenerator/configs/properties"
	gen "DataGenerator/internal/generator"
	"fmt"
	"github.com/fogleman/gg"
	"log"
	"math/rand"
	"time"
)

func main() {
	var err error

	//файлы конфигов
	var mainConf mcnf.DataConfig
	var propConf pcnf.Config

	seed := time.Now().UnixNano()
	rng := rand.New(rand.NewSource(seed))

	//чтение конфигов
	err = cnf.ReadConfig(&mainConf, "configs/dataset/dataset.yaml")
	if err != nil {
		fmt.Printf("Error reading config: %v\n", err)
	}
	err = cnf.ReadConfig(&propConf, "configs/properties/config.yaml")
	if err != nil {
	}

	sreenSize := mainConf.CanvasSize

	if mainConf.DataType == "clean" {
		outputDir := fmt.Sprintf("%s/%s", mainConf.OutputDir, mainConf.CleanDir)
		col := mainConf.PlanForEachClass
		classes := mainConf.Classes

		var fileName string
		var generator *gen.Generator

		for _, class := range classes {
			generator, err = gen.NewGenerator(class)
			for i := 0; i < col; i++ {
				dc := gg.NewContext(sreenSize, sreenSize) // новый холст
				fileName = fmt.Sprintf("%s_%02d", class, i+1)
				if err = generator.Made(dc, rng, &propConf, &mainConf, fileName, fmt.Sprintf("%s/%s", outputDir, class)); err != nil {
					log.Fatal(err)
				}
			}
		}

	}

	//dc.DrawCircle(500, 500, 400)
	//dc.SetRGB(0, 0, 0)
	//dc.Fill()
	//dc.SavePNG("out.png")
}
