package scene

import (
	"game-raylib-rpg/internal/entity"
	"game-raylib-rpg/internal/world"
	rl "github.com/gen2brain/raylib-go/raylib"
)

type WorldScene struct {
	player  *entity.Player
	tileMap *world.TileMap
}

func NewWorldScene() *WorldScene {
	return &WorldScene{}
}

func (ws *WorldScene) Init() {
	var err error
	ws.tileMap, err = world.LoadMapFromJSON("assets/data/maps/town_start.json")
	if err != nil {
		println("gagal load data map starter dari json :", err.Error())
	} else {
		println("Map berhasil diload: ", ws.tileMap.Name)
	}
	//buat player ada di spawn koordinat
	startGridX := ws.tileMap.SpawnX
	startGridY := ws.tileMap.SpawnY
	ws.player = entity.NewPlayer(startGridX, startGridY, ws.tileMap.TileSize)
}

func (ws *WorldScene) Update() {
	deltaTime := rl.GetFrameTime()

	if !ws.player.IsMoving {
		var direction string
		moved := false

		if rl.IsKeyDown(rl.KeyW) || rl.IsKeyDown(rl.KeyUp) {
			direction = "up"
			moved = true
		} else if rl.IsKeyDown(rl.KeyS) || rl.IsKeyDown(rl.KeyDown) {
			direction = "down"
			moved = true
		} else if rl.IsKeyDown(rl.KeyA) || rl.IsKeyDown(rl.KeyLeft) {
			direction = "left"
			moved = true
		} else if rl.IsKeyDown(rl.KeyD) || rl.IsKeyDown(rl.KeyRight) {
			direction = "right"
			moved = true
		}

		if moved {
			ws.player.TryMove(direction)
			targetX, targetY := ws.player.GetGridBounds()
			if ws.tileMap.IsWalkable(targetX, targetY) {
				ws.player.StartMove()
			} else {
				ws.player.CancelMove()
			}
		}
	}

	ws.player.Update(deltaTime)
}
func (ws *WorldScene) Draw() {
	// Draw map
	ws.tileMap.Draw()

	// Draw player
	ws.player.Draw()

	// Draw instructions
	rl.DrawText("Use WASD or Arrow Keys to move (Press once per tile)", 10, 40, 18, rl.White)
	rl.DrawText("Blue = Player, White = Direction, Yellow = Grid Position", 10, 62, 14, rl.White)
}

func (ws *WorldScene) Cleanup() {
	// Cleanup resources if needed
}
