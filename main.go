package main

import (
	"bytes"
	"log"

	"github.com/Siryu/munchieNumbers/things"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/examples/resources/fonts"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

// Game implements ebiten.Game interface.
type Game struct {
	gameMap    *things.GameMap
	textSource *text.GoTextFaceSource
}

// Update proceeds the game state.
// Update is called every tick (1/60 [s] by default).
func (g *Game) Update() (err error) {
	return
}

// Draw draws the game screen.
// Draw is called every frame (typically 1/60[s] for 60Hz display).
func (g *Game) Draw(screen *ebiten.Image) {
	g.gameMap.Draw(screen, g.textSource)
	return
}

// Layout takes the outside size (e.g., the window size) and returns the (logical) screen size.
// If you don't have to adjust the screen size with the outside size, just return a fixed size.
func (g *Game) Layout(outsideWidth int, outsideHeight int) (screenWidth int, screenHeight int) {
	return 1024, 768
}

func main() {
	screenWidth := 1024
	screenHeight := 764

	textSource, err := text.NewGoTextFaceSource(bytes.NewReader(fonts.MPlus1pRegular_ttf))
	if err != nil {
		log.Fatal(err)
	}

	game := &Game{
		gameMap:    things.NewGameMap(),
		textSource: textSource,
	}

	game.gameMap.CreateAddition(2, screenWidth, screenHeight)

	// Specify the window size as you like. Here, a doubled size is specified.
	ebiten.SetWindowSize(screenWidth, screenHeight)
	ebiten.SetWindowTitle("Munchie Numbers")

	// Call ebiten.RunGame to start your game loop.
	err = ebiten.RunGame(game)
	if err != nil {
		log.Fatal(err)
	}
}
