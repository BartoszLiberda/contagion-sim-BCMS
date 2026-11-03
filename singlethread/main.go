package main

import (
	"log"
	"math/rand"
	"time"

	"github.com/bartoszliberda/contagion-sim-BCMS/gui"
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
	agents    []Agent
	startTime time.Time
	ticks     int
	ui        *gui.GUI
	uiAgents  []gui.Agent
}

func (g *Game) Update() error {
	g.ticks++

	// Agent movement logic (move a random direction by 1 on every turn)
	worldLimit := gui.WorldSize - gui.AgentSize
	for i := range g.agents {
		switch rand.Intn(4) {
		case 0:
			if g.agents[i].Y < worldLimit {
				g.agents[i].Y += 1
			}
		case 1:
			if g.agents[i].X < worldLimit {
				g.agents[i].X += 1
			}
		case 2:
			if g.agents[i].Y > 0 {
				g.agents[i].Y -= 1
			}
		case 3:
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
	for i, agent := range g.agents {
		g.uiAgents[i] = gui.Agent{X: agent.X, Y: agent.Y, Infected: agent.infected}
	}
	g.ui.Draw(screen, gui.State{
		Agents:    g.uiAgents,
		Ticks:     g.ticks,
		Elapsed:   time.Since(g.startTime),
		ModelName: "SINGLE-THREAD MODEL",
	})
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return g.ui.Layout(outsideWidth, outsideHeight)
}

func main() {
	ui, err := gui.New()
	if err != nil {
		log.Fatal(err)
	}

	game := &Game{
		agents:    make([]Agent, 2000),
		startTime: time.Now(),
		ui:        ui,
		uiAgents:  make([]gui.Agent, 2000),
	}
	for i := range game.agents {
		game.agents[i] = Agent{
			X: rand.Intn(gui.WorldSize - gui.AgentSize + 1),
			Y: rand.Intn(gui.WorldSize - gui.AgentSize + 1),
		}
	}
	// Currently set 1 agent(10) to be infected at the beginning of the game
	game.agents[10].infected = true
	game.agents[12].infected = true
	game.agents[20].infected = true
	game.agents[80].infected = true

	ebiten.SetWindowSize(1280, 800)
	ebiten.SetWindowTitle("Agent Contagion Simulation (Single Thread)")
	if err := ebiten.RunGame(game); err != nil {
		log.Fatal(err)
	}
}
