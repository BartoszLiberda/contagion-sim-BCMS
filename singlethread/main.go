package main

import (
	"image/png"
	"log"
	"math/rand"
	"os"
	"time"

	"github.com/bartoszliberda/contagion-sim-BCMS/gui"
	"github.com/hajimehoshi/ebiten/v2"
)

const agentCount = 2500

// Agent Structure with Position(X and Y) and weather they are infected or not
type Agent struct {
	X        int
	Y        int
	infected bool
}

// Game Structure with the size of the "World" (width, height) and a slice of agents that are in the game
type Game struct {
	agents         []Agent
	infectedAgents []Agent
	startTime      time.Time
	ticks          int
	ui             *gui.GUI
	uiAgents       []gui.Agent
}

func (g *Game) Update() error {
	g.ticks++

	// Agent movement logic (move a random direction by 1 on every turn)
	worldLimit := gui.WorldSize - gui.AgentSize
	moveAgents(g.agents, worldLimit)
	moveAgents(g.infectedAgents, worldLimit)

	// Agent collision & infection logic
	for i := range g.infectedAgents {
		for j := 0; j < len(g.agents); {
			if g.infectedAgents[i].X == g.agents[j].X && g.infectedAgents[i].Y == g.agents[j].Y {
				infectedChance := rand.Intn(100)
				if infectedChance > 50 {
					infectedAgent := g.agents[j]
					infectedAgent.infected = true
					g.infectedAgents = append(g.infectedAgents, infectedAgent)

					g.agents[j] = g.agents[len(g.agents)-1]
					g.agents = g.agents[:len(g.agents)-1]
					continue
				}
			}
			j++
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

func moveAgents(agents []Agent, worldLimit int) {
	for i := range agents {
		switch rand.Intn(4) {
		case 0:
			if agents[i].Y < worldLimit {
				agents[i].Y += 1
			}
		case 1:
			if agents[i].X < worldLimit {
				agents[i].X += 1
			}
		case 2:
			if agents[i].Y > 0 {
				agents[i].Y -= 1
			}
		case 3:
			if agents[i].X > 0 {
				agents[i].X -= 1
			}
		}
	}
}

func (g *Game) Draw(screen *ebiten.Image) {
	g.uiAgents = g.uiAgents[:0]
	for _, agent := range g.agents {
		g.uiAgents = append(g.uiAgents, gui.Agent{X: agent.X, Y: agent.Y, Infected: agent.infected})
	}
	for _, agent := range g.infectedAgents {
		g.uiAgents = append(g.uiAgents, gui.Agent{X: agent.X, Y: agent.Y, Infected: agent.infected})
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

func LoadGrid(path string) [][]int {
	//open map file
	file, fail := os.Open(path)
	if fail != nil {
		//if failed to open
		panic(fail)
	}
	img, err := png.Decode(file)
	if err != nil {
		//if fail to decode
		if err := file.Close(); err != nil {
			panic(err)
		}
		panic(err)
	}
	//close when done so we don't hog memory
	if err := file.Close(); err != nil {
		panic(err)
	}
	//get bounds of mask
	bounds := img.Bounds()
	W, H := bounds.Dx(), bounds.Dy()
	size := gui.WorldSize
	mapgrid := make([][]int, size)
	const grey = 128
	for i := 0; i < size; i++ {
		mapgrid[i] = make([]int, size)
		Y := bounds.Min.Y + (i * H / size)
		for j := 0; j < size; j++ {
			X := bounds.Min.X + (j * W / size)
			red, green, blue, _ := img.At(X, Y).RGBA()
			//if its above or below grey, see if closer to
			// white or black, if white we store a 1
			if red > grey && green > grey && blue > grey {
				mapgrid[i][j] = 1
			}
		}
	}
	return mapgrid
}

func main() {
	GridMap := "assets/Map Mask.png"
	ui, err := gui.New(GridMap)
	if err != nil {
		log.Fatal(err)
	}
	//var walkable, e = LoadGrid("assets/Map Mask.png")
	game := &Game{
		agents:         make([]Agent, 0, agentCount),
		infectedAgents: make([]Agent, 0, 4),
		startTime:      time.Now(),
		ui:             ui,
		uiAgents:       make([]gui.Agent, 0, agentCount),
	}
	for i := 0; i < agentCount; i++ {
		agent := Agent{
			X: rand.Intn(gui.WorldSize - gui.AgentSize + 1),
			Y: rand.Intn(gui.WorldSize - gui.AgentSize + 1),
		}
		switch i {
		case 10, 12, 20, 80:
			agent.infected = true
			game.infectedAgents = append(game.infectedAgents, agent)
		default:
			game.agents = append(game.agents, agent)
		}
	}

	ebiten.SetWindowSize(1280, 800)
	ebiten.SetWindowTitle("Agent Contagion Simulation (Single Thread)")
	if err := ebiten.RunGame(game); err != nil {
		log.Fatal(err)
	}
}
