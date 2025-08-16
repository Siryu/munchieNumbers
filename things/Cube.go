package things

import (
	"fmt"
	"image/color"
	"math/rand"

	"github.com/Siryu/munchieNumbers/internal/constants"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

type Cube struct {
	solution int
	problem  string
	image    *ebiten.Image
}

func (c *Cube) Draw(screen *ebiten.Image, drawOptions *ebiten.DrawImageOptions, textSource *text.GoTextFaceSource) {
	// draw cube
	screen.DrawImage(c.image, drawOptions)

	// draw text
	c.drawText(c.image, textSource)
}

func (c *Cube) drawText(screen *ebiten.Image, textSource *text.GoTextFaceSource) {
	half := float64(screen.Bounds().Dx() / 2)

	op := &text.DrawOptions{}
	op.GeoM.Translate(half-25, half-20) // need to calculate the values
	op.ColorScale.ScaleWithColor(color.White)
	text.Draw(screen, c.problem, &text.GoTextFace{
		Source: textSource,
		Size:   20, // need to calculate the value
	}, op)
}

func (c *Cube) Update() {}

func NewCube(highestNumber int, mathType string, screenWidth int, screenHeight int) (cube *Cube) {
	cube = &Cube{}

	switch mathType {
	case constants.MathType.Addition:
		cube.createAdditionCube(highestNumber, screenWidth, screenHeight)
	}
	return
}

func (c *Cube) createAdditionCube(highestNumber int, screenWidth int, screenHeight int) {
	num1 := rand.Intn(highestNumber + 1)
	num2 := rand.Intn(highestNumber + 1)
	stringified := fmt.Sprintf("%d + %d", num1, num2)

	c.solution = num1 + num2
	c.problem = stringified
	c.image = c.createCubeImage(screenWidth, screenHeight)
}

func (c *Cube) createCubeImage(screenWidth int, screenHeight int) (cubeImage *ebiten.Image) {
	cubeWidth := int(float64(screenWidth) / 8.5)
	cubeHeight := int(float64(screenHeight) / 7)
	cubeImage = ebiten.NewImage(cubeWidth, cubeHeight)
	fillColor := color.Black
	cubeImage.Fill(fillColor)

	return
}
