package main

import (
	"game-raylib-rpg/internal/engine"
	"log"
)

func main() {
	game := engine.NewGame("RPG KING", 800, 600)
	if err := game.Run(); err != nil {
		log.Fatal(err)
	}
}
