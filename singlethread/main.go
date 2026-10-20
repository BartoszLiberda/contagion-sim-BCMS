package main

import (
	"image/color"
	"log"
	"math/rand"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
)

// Agent Structure with Position(X and Y) and weather they are infected or not
type Agent struct {
	X        int
	Y        int
	infected bool
}

// Game Structure with the size of the "World" (width, height) and a slice of agents that are in the game
type Game struct {
	width     int
	height    int
	agents    []Agent
	startTime time.Time
}

var pixelImage *ebiten.Image

func init() {
	pixelImage = ebiten.NewImage(3, 3)
	pixelImage.Fill(color.White)
}

func (g *Game) Update() error {
	// Agent movement logic (move a random direction by 1 on every turn)
	for i := range g.agents {
		n := rand.Intn(4)
		if n == 0 {
			if g.agents[i].Y < 500 {
				g.agents[i].Y += 1
			}
		}
		if n == 2 {
			if g.agents[i].Y > 0 {
				g.agents[i].Y -= 1
			}
		}
		if n == 1 {
			if g.agents[i].X < 500 {
				g.agents[i].X += 1
			}
		}
		if n == 3 {
			if g.agents[i].X > 0 {
				g.agents[i].X -= 1
			}
		}
	}
	// Agent collison & infection logic (If any agents touch by being at the same location, theres currently a 50% chance of and infected agent infecting another)
	for i := range g.agents {
		for j := range g.agents {
			if g.agents[i].X == g.agents[j].X && g.agents[i].Y == g.agents[j].Y {
				infectedChance := rand.Intn(100)
				if g.agents[i].infected && infectedChance > 50 {
					g.agents[j].infected = true
				}
			}
		}
	}

	allInfected := true
	for _, agent := range g.agents {
		if !agent.infected {
			allInfected = false
			break
		}
	}

	if allInfected {
		end := time.Since(g.startTime)
		log.Printf("Time Taken %v\n", end)
		return ebiten.Termination
	}

	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	op := &ebiten.DrawImageOptions{}

	for _, agent := range g.agents {
		op.GeoM.Reset()
		op.GeoM.Translate(float64(agent.X), float64(agent.Y))

		op.ColorScale.Reset()
		// Logic for changing agent color (red for infected, white for not infected)
		if agent.infected {
			op.ColorScale.ScaleWithColor(color.RGBA{255, 0, 0, 255})
		} else {
			op.ColorScale.ScaleWithColor(color.RGBA{255, 255, 255, 255})
		}

		screen.DrawImage(pixelImage, op)
	}
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return 500, 550
}

func main() {

	game := &Game{
		agents:    make([]Agent, 2000),
		startTime: time.Now(),
	}
	for i := range game.agents {
		game.agents[i] = Agent{
			X: rand.Intn(500),
			Y: rand.Intn(500),
		}
	}
	// Currently set 1 agent(10) to be infected at the beginning of the game
	game.agents[10].infected = true

	ebiten.SetWindowSize(600, 600)
	ebiten.SetWindowTitle("Agent Contagion Simulation (Single Thread)")
	if err := ebiten.RunGame(game); err != nil {
		log.Fatal(err)
	}
}
