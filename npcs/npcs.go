package npcs

import (
	"math/rand/v2"

	"github.com/hajimehoshi/ebiten/v2"

	"mon_game_test/entities"
	"mon_game_test/overworld"
)

type NPC struct {
	entities.Entity
	Visual overworld.AnimatedEntity
	// random walk
	ticksLeft int
	moveDir   int

	Dialogue []string
	IsMoving bool
}

type NPCManager struct {
	npcs []*NPC
}

func NewNPCManager() *NPCManager {
	return &NPCManager{npcs: make([]*NPC, 0)}
}

// NPCs returns the managed slice for read-only use (e.g. drawing); do not mutate it.
func (m *NPCManager) NPCs() []*NPC {
	return m.npcs
}

// AddNPC allocates an entity ID, builds an NPC with the same layered sprites as the player, and appends it.
func (m *NPCManager) AddNPC(reg *entities.Registry, x, y float64, dialogue []string, base, clothes *ebiten.Image) *NPC {
	if dialogue == nil {
		dialogue = []string{"I am a NPC"}
	}
	n := &NPC{
		Entity: reg.NewEntity(x, y),
		Visual: overworld.AnimatedEntity{
			BaseImg: base, ClothesImg: clothes,
		},
		Dialogue:  dialogue,
		ticksLeft: rand.IntN(60) + 30,
		moveDir:   rand.IntN(4),
	}
	m.npcs = append(m.npcs, n)
	return n
}

func (n *NPC) Update() {
	n.ticksLeft--
	if n.ticksLeft <= 0 {
		n.moveDir = rand.IntN(4)
		n.ticksLeft = rand.IntN(90) + 30
	}

	n.Visual.Direction = n.moveDir
	switch n.moveDir {
	case 0:
		n.Y += 2
	case 1:
		n.X -= 2
	case 2:
		n.X += 2
	case 3:
		n.Y -= 2
	}

	n.IsMoving = true
	n.Visual.StepAnimation(true)
}

func (m *NPCManager) Update() {
	for _, n := range m.npcs {
		n.Update()
	}
}

func (m *NPCManager) Remove(id int) {
	for i, n := range m.npcs {
		if n.ID == id {
			m.npcs = append(m.npcs[:i], m.npcs[i+1:]...)
			return
		}
	}
}

func (m *NPCManager) Get(id int) (*NPC, bool) {
	for _, n := range m.npcs {
		if n.ID == id {
			return n, true
		}
	}
	return nil, false
}
