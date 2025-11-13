package generator

import (
	"DataGenerator/internal/figures/entities"
	iface "DataGenerator/internal/figures/interface"
)

var Registry = map[string]func() iface.Figure{
	"circle":   func() iface.Figure { return &entities.Circle{} },
	"triangle": func() iface.Figure { return &entities.Triangle{} },
	"square":   func() iface.Figure { return &entities.Square{} },
	"star":     func() iface.Figure { return &entities.Star{} }, // Points/InnerRatio зададим в pipeline
}
