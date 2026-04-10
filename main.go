package main

import (
	"image/color"
	_ "image/png"
	"log"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"

	"mon_game_test/entities"
	"mon_game_test/npcs"
	"mon_game_test/player"
	"mon_game_test/worlddraw"
)

const (
	screenWidth  = 640
	screenHeight = 480
)

var worldBG = color.RGBA{30, 30, 30, 255}

type Game struct {
	player *player.Player
	npcMgr *npcs.NPCManager
}

func (g *Game) Update() error {
	g.player.Update()
	g.npcMgr.Update()
	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	worlddraw.Draw(screen, worldBG, g.player, g.npcMgr)
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return screenWidth, screenHeight
}

func main() {
	body, _, err := ebitenutil.NewImageFromFile("Graphics/Characters/player/base/overworld/0/walk_0.png")
	if err != nil {
		log.Fatal("Failed to load body:", err)
	}

	clothes, _, err := ebitenutil.NewImageFromFile("Graphics/Characters/player/clothes/activegreenM/clothes_bike_activegreenM.png")
	if err != nil {
		log.Fatal("Failed to load clothes:", err)
	}

	reg := &entities.Registry{}
	mgr := npcs.NewNPCManager()
	_ = mgr.AddNPC(reg, 200, 160, nil, body, clothes)

	g := &Game{
		player: player.New(100, 100, body, clothes),
		npcMgr: mgr,
	}

	ebiten.SetWindowSize(640, 480)
	if err := ebiten.RunGame(g); err != nil {
		log.Fatal(err)
	}
}
