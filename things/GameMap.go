package things

import (
	"fmt"
	"image/color"

	"github.com/Siryu/munchieNumbers/internal/constants"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

type GameMap struct {
	layout          [][]*Cube
	cubeSize        int
	backgroundImage *ebiten.Image
	titleBarImage   *ebiten.Image
	mapTitle        string
	solution        int
	titleOffset     float64
}

func NewGameMap() (gameMap *GameMap) {
	backgroundImage := ebiten.NewImage(124*6+4, 113*5+4)
	fillColor := color.NRGBA{0x40, 0x40, 0x80, 0xff}
	backgroundImage.Fill(fillColor)

	titleBarImage := ebiten.NewImage(560, 4)
	// fillColor = color.NRGBA{0xF0, 0x9F, 0x9F, 0xA7}
	fillColor = color.NRGBA{R: 205, G: 105, B: 22, A: 255}
	titleBarImage.Fill(fillColor)

	gameMap = &GameMap{
		backgroundImage: backgroundImage,
		titleBarImage:   titleBarImage,
	}

	return
}

func (g *GameMap) CreateAddition(highestNumber int, screenWidth int, screenHeight int) {
	g.mapTitle = "Sums to %d"
	g.layout = make([][]*Cube, constants.GameMap.Wide)
	g.solution = 4
	g.titleOffset = 110

	for i := range g.layout {
		collection := make([]*Cube, constants.GameMap.High)

		for boxI := range constants.GameMap.High {
			cube := NewCube(highestNumber, constants.MathType.Addition, screenWidth, screenHeight)
			collection[boxI] = cube
		}

		g.layout[i] = collection
	}
}

func (g *GameMap) Draw(screen *ebiten.Image, textSource *text.GoTextFaceSource) {
	screenSizeX := float64(screen.Bounds().Dx())
	screenSizeY := float64(screen.Bounds().Dy())
	cubeSizeX := 124.0 //  screenSizeX / 8.5 // 4 pixels of space
	cubeSizeY := 113.0 // screenSizeY / 7    // 4 pixels of space
	offsetY := screenSizeY/2 - 2.6*cubeSizeY
	offsetX := screenSizeX/2 - 3*cubeSizeX

	g.drawTitle(screen, screenSizeX/2, offsetY-2-70, textSource)
	g.drawBackground(screen, offsetX-4, offsetY-4)

	for indexX, inner := range g.layout {
		xPosition := float64(indexX)*cubeSizeX + offsetX
		for indexY, cube := range inner {
			yPosition := float64(indexY)*cubeSizeY + offsetY
			drawOptions := &ebiten.DrawImageOptions{}
			drawOptions.GeoM.Translate(xPosition, yPosition)
			cube.Draw(screen, drawOptions, textSource)
		}
	}
}

func (g *GameMap) drawBackground(screen *ebiten.Image, positionX float64, positionY float64) {
	drawOptions := &ebiten.DrawImageOptions{}
	drawOptions.GeoM.Translate(positionX, positionY)
	screen.DrawImage(g.backgroundImage, drawOptions)
}

func (g *GameMap) drawTitle(screen *ebiten.Image, positionX float64, positionY float64, textSource *text.GoTextFaceSource) {
	drawOptionsTitleBar := &ebiten.DrawImageOptions{}
	drawOptionsTitleBar.GeoM.Translate(positionX-float64(g.titleBarImage.Bounds().Dx())/2-2, positionY)
	screen.DrawImage(g.titleBarImage, drawOptionsTitleBar)

	drawOptionsTitleBar2 := &ebiten.DrawImageOptions{}
	drawOptionsTitleBar2.GeoM.Translate(positionX-float64(g.titleBarImage.Bounds().Dx())/2-2, positionY+54)
	screen.DrawImage(g.titleBarImage, drawOptionsTitleBar2)

	op := &text.DrawOptions{}
	op.GeoM.Translate(positionX-g.titleOffset, positionY) // need to calculate the values
	op.ColorScale.ScaleWithColor(color.White)
	text.Draw(screen, fmt.Sprintf(g.mapTitle, g.solution), &text.GoTextFace{
		Source: textSource,
		Size:   40, // need to calculate the value
	}, op)
}

func (g *GameMap) Update() {

}
