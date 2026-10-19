package main

import (
	"image/color"
	"log"
	"math/rand"

	"github.com/hajimehoshi/ebiten/v2"
)

type Agent struct {
	X        float64
	Y        float64
	infected bool
}

type Game struct {
	width  int
	height int
	agents []Agent
}

var pixelImage *ebiten.Image

func init() {
	pixelImage = ebiten.NewImage(1, 1)
	pixelImage.Fill(color.White)
}

func (g *Game) Update() error {

	for i := range g.agents {
		n := rand.Intn(4)
		if n == 0 {
			if g.agents[i].Y < 500 {
				g.agents[i].Y += 1
			} else {
				return nil
			}
		}
		if n == 2 {
			if g.agents[i].Y > 0 {
				g.agents[i].Y -= 1
			} else {
				return nil
			}
		}
		if n == 1 {
			if g.agents[i].X < 500 {
				g.agents[i].X += 1
			} else {
				return nil
			}
		}
		if n == 3 {
			if g.agents[i].X > 0 {
				g.agents[i].X -= 1
			} else {
				return nil
			}
		}
	}

	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	op := &ebiten.DrawImageOptions{}

	for _, agent := range g.agents {
		op.GeoM.Reset()
		op.GeoM.Translate(agent.X, agent.Y)

		op.ColorScale.Reset()
		op.ColorScale.ScaleWithColor(color.RGBA{255, 255, 255, 255})

		screen.DrawImage(pixelImage, op)
	}
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return 500, 500
}

func main() {

	game := &Game{
		agents: make([]Agent, 100),
	}
	for i := range game.agents {
		game.agents[i] = Agent{
			X: rand.Float64() * 500,
			Y: rand.Float64() * 500,
		}
	}

	ebiten.SetWindowSize(550, 550)
	ebiten.SetWindowTitle("Agent Pixel Grid")
	if err := ebiten.RunGame(game); err != nil {
		log.Fatal(err)
	}
}
