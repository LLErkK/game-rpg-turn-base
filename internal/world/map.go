package world

import (
	"encoding/json"
	rl "github.com/gen2brain/raylib-go/raylib"
	"os"
)

const (
	TileGrass = 0
	TileWater = 1
	TileRoad  = 2
	TileTree  = 3
	TileWall  = 4
)

// NPC data dalam map
type MapNPC struct {
	ID   string `json:"id"`
	X    int    `json:"x"`
	Y    int    `json:"y"`
	Type string `json:"type,omitempty"`
}

// Warp point untuk pindah map
type MapWarp struct {
	X     int    `json:"x"`
	Y     int    `json:"y"`
	ToMap string `json:"toMap"`
	ToX   int    `json:"toX"`
	ToY   int    `json:"toY"`
}

// MapData untuk JSON
type MapData struct {
	Name      string    `json:"name"`
	Width     int       `json:"width"`
	Height    int       `json:"height"`
	TileSize  int32     `json:"tileSize"`
	Tiles     [][]int   `json:"tiles"`
	Collision [][]bool  `json:"collision"`
	NPCs      []MapNPC  `json:"npcs,omitempty"`
	Warps     []MapWarp `json:"warps,omitempty"`
	SpawnX    int       `json:"spawn_x"`
	SpawnY    int       `json:"spawn_y"`
}

type TileMap struct {
	Name      string
	Width     int
	Height    int
	TileSize  int32
	Tiles     [][]int
	Collision [][]bool
	NPCs      []MapNPC
	Warps     []MapWarp
	SpawnX    int
	SpawnY    int
}

func NewTileMap(width, height int, tileSize int32) *TileMap {
	tiles := make([][]int, height)
	collision := make([][]bool, height)

	for i := range tiles {
		tiles[i] = make([]int, width)
		collision[i] = make([]bool, width)
	}

	return &TileMap{
		Width:     width,
		Height:    height,
		TileSize:  tileSize,
		Tiles:     tiles,
		Collision: collision,
		NPCs:      []MapNPC{},
		Warps:     []MapWarp{},
	}
}

func LoadMapFromJSON(filepath string) (*TileMap, error) {
	// Baca file
	data, err := os.ReadFile(filepath)
	if err != nil {
		return nil, err
	}

	// Parse JSON
	var mapData MapData
	if err := json.Unmarshal(data, &mapData); err != nil {
		return nil, err
	}

	// Buat TileMap dari data
	tm := &TileMap{
		Name:      mapData.Name,
		Width:     mapData.Width,
		Height:    mapData.Height,
		TileSize:  mapData.TileSize,
		Tiles:     mapData.Tiles,
		Collision: mapData.Collision,
		NPCs:      mapData.NPCs,
		Warps:     mapData.Warps,
		SpawnX:    mapData.SpawnX,
		SpawnY:    mapData.SpawnY,
	}

	return tm, nil
}

func (tm *TileMap) Draw() {
	for y := 0; y < tm.Height; y++ {
		for x := 0; x < tm.Width; x++ {
			posX := int32(x) * tm.TileSize
			posY := int32(y) * tm.TileSize

			color := tm.getTileColor(tm.Tiles[y][x])
			rl.DrawRectangle(posX, posY, tm.TileSize, tm.TileSize, color)

			// Grid lines
			rl.DrawRectangleLines(posX, posY, tm.TileSize, tm.TileSize, rl.Gray)
		}
	}

	// Draw warp indicators
	for _, warp := range tm.Warps {
		posX := int32(warp.X) * tm.TileSize
		posY := int32(warp.Y) * tm.TileSize
		rl.DrawRectangle(posX, posY, tm.TileSize, tm.TileSize, rl.NewColor(255, 255, 0, 100))
		rl.DrawText("W", posX+8, posY+8, 20, rl.Yellow)
	}

	// Draw NPC indicators (nanti akan diganti dengan sprite)
	for _, npc := range tm.NPCs {
		posX := int32(npc.X) * tm.TileSize
		posY := int32(npc.Y) * tm.TileSize
		rl.DrawRectangle(posX, posY, tm.TileSize, tm.TileSize, rl.Purple)
		rl.DrawText("N", posX+8, posY+8, 20, rl.White)
	}
}

func (tm *TileMap) getTileColor(tileType int) rl.Color {
	switch tileType {
	case TileGrass:
		return rl.NewColor(34, 139, 34, 255) // Green
	case TileWater:
		return rl.NewColor(30, 144, 255, 255) // Blue
	case TileRoad:
		return rl.NewColor(139, 90, 43, 255) // Brown
	case TileTree:
		return rl.NewColor(0, 100, 0, 255) // Dark Green
	case TileWall:
		return rl.Gray
	default:
		return rl.White
	}
}

func (tm *TileMap) IsWalkable(gridX, gridY int) bool {
	// Cek bounds
	if gridX < 0 || gridX >= tm.Width || gridY < 0 || gridY >= tm.Height {
		return false
	}

	// Cek collision
	return !tm.Collision[gridY][gridX]
}

// GetWarpAt mengecek apakah ada warp point di posisi tertentu
func (tm *TileMap) GetWarpAt(gridX, gridY int) *MapWarp {
	for i := range tm.Warps {
		if tm.Warps[i].X == gridX && tm.Warps[i].Y == gridY {
			return &tm.Warps[i]
		}
	}
	return nil
}

func (tm *TileMap) GetNPCAt(gridX, gridY int) *MapNPC {
	for i := range tm.NPCs {
		if tm.NPCs[i].X == gridX && tm.NPCs[i].Y == gridY {
			return &tm.NPCs[i]
		}
	}
	return nil
}
