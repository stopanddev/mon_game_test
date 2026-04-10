package worlddraw

import (
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"

	"mon_game_test/npcs"
	"mon_game_test/player"
)

// Draw clears the screen, draws NPC overworld sprites at their entity position, then the player.
// TODO: insert tilemap / building layers after Fill when needed.
func Draw(screen *ebiten.Image, bg color.Color, p *player.Player, npcMgr *npcs.NPCManager) {
	screen.Fill(bg)
	for _, n := range npcMgr.NPCs() {
		n.Visual.Draw(screen, n.X, n.Y)
	}
	p.Draw(screen)
}
