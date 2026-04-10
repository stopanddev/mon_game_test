package overworld

import (
	"image"

	"github.com/hajimehoshi/ebiten/v2"
)

const TileSize = 80

// AnimatedEntity holds sprite-sheet animation state (layered base + clothes), facing, and walk frame.
// Direction matches player controls: 0 Down, 1 Left, 2 Right, 3 Up.
type AnimatedEntity struct {
	CurrentFrame int
	Direction    int
	FrameCounter int
	BaseImg      *ebiten.Image
	ClothesImg   *ebiten.Image
}

func (e *AnimatedEntity) StepAnimation(moving bool) {
	if moving {
		e.FrameCounter++
		if e.FrameCounter >= 10 {
			e.FrameCounter = 0
			e.CurrentFrame = (e.CurrentFrame + 1) % 4
		}
	} else {
		e.CurrentFrame = 0
	}
}

// Draw renders base and clothes at (x, y) using the current frame and direction.
func (e *AnimatedEntity) Draw(screen *ebiten.Image, x, y float64) {
	if e.BaseImg == nil || e.ClothesImg == nil {
		return
	}
	sx := e.CurrentFrame * TileSize
	sy := e.Direction * TileSize
	srcRect := image.Rect(sx, sy, sx+TileSize, sy+TileSize)

	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(x, y)

	screen.DrawImage(e.BaseImg.SubImage(srcRect).(*ebiten.Image), op)
	screen.DrawImage(e.ClothesImg.SubImage(srcRect).(*ebiten.Image), op)
}
