package _interface

import (
	"DataGenerator/internal/figures/entities"
	"github.com/fogleman/gg"
)

type Figure interface {
	Props() *entities.FigureProperties
	Draw(dc *gg.Context)
	Name() string
}
