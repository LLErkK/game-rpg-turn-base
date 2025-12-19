package entity

import (
	"fmt"
	rl "github.com/gen2brain/raylib-go/raylib"
)

const (
	MoveSpeed float32 = 6
)

type Player struct {
	GridX, GridY int        //posisi grid
	Position     rl.Vector2 //posisi pixel untuk rendering
	TileSize     int32
	Size         float32
	Color        rl.Color
	Direction    string // "up", "down", "left", "right"
	IsMoving     bool
	MoveProgress float32 // 0.0 to 1.0
	MoveSpeed    float32 // Tiles per second
	TargetGridX  int
	TargetGridY  int
}

func NewPlayer(gridX, gridY int, tileSize int32) *Player {
	return &Player{
		GridX:        gridX,
		GridY:        gridY,
		Position:     rl.Vector2{float32(gridX * int(tileSize)), float32(gridY * int(tileSize))},
		TileSize:     tileSize,
		Size:         float32(tileSize),
		Color:        rl.Blue,
		Direction:    "down",
		IsMoving:     false,
		MoveProgress: 0,
		MoveSpeed:    MoveSpeed, //tiles per second
		TargetGridX:  gridX,
		TargetGridY:  gridY,
	}
}

func (p *Player) Update(deltaTime float32) {
	if p.IsMoving {
		// Sedang bergerak, update interpolasi
		p.MoveProgress += p.MoveSpeed * deltaTime

		if p.MoveProgress >= 1.0 {
			// Gerakan selesai
			p.GridX = p.TargetGridX
			p.GridY = p.TargetGridY
			p.Position.X = float32(p.GridX * int(p.TileSize))
			p.Position.Y = float32(p.GridY * int(p.TileSize))
			p.IsMoving = false
			p.MoveProgress = 0
		} else {
			// Interpolasi smooth dari grid lama ke grid baru
			startX := float32(p.GridX * int(p.TileSize))
			startY := float32(p.GridY * int(p.TileSize))
			targetX := float32(p.TargetGridX * int(p.TileSize))
			targetY := float32(p.TargetGridY * int(p.TileSize))

			p.Position.X = startX + (targetX-startX)*p.MoveProgress
			p.Position.Y = startY + (targetY-startY)*p.MoveProgress
		}
	}
}

func (p *Player) TryMove(direction string) {
	if p.IsMoving {
		return
	}
	p.Direction = direction
	p.TargetGridX = p.GridX
	p.TargetGridY = p.GridY

	switch direction {
	case "up":
		p.TargetGridY--
	case "down":
		p.TargetGridY++
	case "left":
		p.TargetGridX--
	case "right":
		p.TargetGridX++
	}
}

func (p *Player) StartMove() {
	p.IsMoving = true
	p.MoveProgress = 0

}

func (p *Player) CancelMove() {
	p.TargetGridX = p.GridX
	p.TargetGridY = p.GridY
}

// !!!renderingnya
func (p *Player) Draw() {
	// Gambar player sebagai rectangle (nanti bisa diganti sprite)
	rl.DrawRectangleV(p.Position, rl.NewVector2(p.Size, p.Size), p.Color)

	// Indikator arah menghadap
	var dirOffset rl.Vector2
	switch p.Direction {
	case "up":
		dirOffset = rl.NewVector2(p.Size/2-4, 0)
	case "down":
		dirOffset = rl.NewVector2(p.Size/2-4, p.Size-8)
	case "left":
		dirOffset = rl.NewVector2(0, p.Size/2-4)
	case "right":
		dirOffset = rl.NewVector2(p.Size-8, p.Size/2-4)
	}

	rl.DrawRectangleV(
		rl.Vector2Add(p.Position, dirOffset),
		rl.NewVector2(8, 8),
		rl.White,
	)

	// Debug info - tampilkan grid position
	gridText := fmt.Sprintf("Grid: (%d, %d)", p.GridX, p.GridY)
	rl.DrawText(gridText, int32(p.Position.X), int32(p.Position.Y)-20, 12, rl.Yellow)
}

func (p *Player) GetGridBounds() (int, int) {
	return p.TargetGridX, p.TargetGridY
}
