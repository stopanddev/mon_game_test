package player

import (
	"github.com/hajimehoshi/ebiten/v2"

	"mon_game_test/overworld"
)

// TileSize is the overworld sprite sheet cell size (re-exported for callers).
const TileSize = overworld.TileSize

type Player struct {
	x, y float64
	overworld.AnimatedEntity
}

func New(x, y float64, body, clothes *ebiten.Image) *Player {
	return &Player{
		x: x, y: y,
		AnimatedEntity: overworld.AnimatedEntity{
			BaseImg: body, ClothesImg: clothes,
		},
	}
}

func (p *Player) Update() {
	moving := false
	if ebiten.IsKeyPressed(ebiten.KeyS) {
		p.y += 2
		p.Direction = 0
		moving = true
	} else if ebiten.IsKeyPressed(ebiten.KeyW) {
		p.y -= 2
		p.Direction = 3
		moving = true
	} else if ebiten.IsKeyPressed(ebiten.KeyA) {
		p.x -= 2
		p.Direction = 1
		moving = true
	} else if ebiten.IsKeyPressed(ebiten.KeyD) {
		p.x += 2
		p.Direction = 2
		moving = true
	}

	p.StepAnimation(moving)
}

func (p *Player) Draw(screen *ebiten.Image) {
	p.AnimatedEntity.Draw(screen, p.x, p.y)
}
