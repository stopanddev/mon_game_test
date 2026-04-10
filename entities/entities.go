package entities

import (
	"github.com/hajimehoshi/ebiten/v2"
)

type Entity struct {
	ID     int
	X, Y   float64
	Sprite *ebiten.Image
	Tag    string
}

type Registry struct {
	LastID int
}

func (r *Registry) NewEntity(x, y float64) Entity {
	e := Entity{
		ID: r.LastID,
		X:  x,
		Y:  y,
	}
	r.LastID++
	return e
}
