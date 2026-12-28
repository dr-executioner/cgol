package main

import (
	"log"

	"cgol/internal/game"
	"github.com/hajimehoshi/ebiten/v2"
)

func main() {
	ebiten.SetWindowSize(640, 640)
	ebiten.SetWindowTitle("Conway's Game Of Life")

	if err := ebiten.RunGame(game.New(30, 0.2)); err != nil {
		log.Fatal(err)
	}
}
