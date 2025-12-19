package engine

import (
	"fmt"
	"game-raylib-rpg/internal/scene"
	rl "github.com/gen2brain/raylib-go/raylib"
)

type Game struct {
	title         string
	width, height int32
	currentScene  scene.Scene
	running       bool
}

func NewGame(title string, width, height int32) *Game {
	return &Game{
		title:   title,
		width:   width,
		height:  height,
		running: false,
	}
}

func (g *Game) Run() error {
	rl.InitWindow(g.width, g.height, g.title)
	defer rl.CloseWindow()

	rl.SetTargetFPS(60)
	g.running = true

	g.currentScene = scene.NewWorldScene()
	g.currentScene.Init()

	for !rl.WindowShouldClose() && g.running {
		g.update()
		g.draw()
	}
	return nil
}
func (g *Game) update() {
	if g.currentScene != nil {
		g.currentScene.Update()
	}
}

func (g *Game) draw() {
	rl.BeginDrawing()
	rl.ClearBackground(rl.Black)

	if g.currentScene != nil {
		g.currentScene.Draw()
	}

	// FPS counter
	rl.DrawText(fmt.Sprintf("FPS: %d", rl.GetFPS()), 10, 10, 20, rl.Green)

	rl.EndDrawing()
}
func (g *Game) ChangeScene(newScene scene.Scene) {
	if g.currentScene != nil {
		g.currentScene.Cleanup()
	}
	g.currentScene = newScene
	g.currentScene.Init()
}
