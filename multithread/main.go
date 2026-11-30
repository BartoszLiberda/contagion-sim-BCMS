package main

import (
	"fmt"
	"log"
	"math/rand"
	"os"
	"runtime"
	"strconv"
	"sync"
	"time"

	"github.com/bartoszliberda/contagion-sim-BCMS/gui"
	"github.com/bartoszliberda/contagion-sim-BCMS/pathing"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

// Agent Structure with Position(X and Y) and whether they are infected or not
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
	walkableArea   [][]int
	ui             *gui.GUI
	uiAgents       []gui.Agent
	mapVisible     bool
}

func (g *Game) Update() error {
	g.ticks++

	if inpututil.IsKeyJustPressed(ebiten.KeyX) {
		g.mapVisible = !g.mapVisible
	}

	worldLimit := gui.WorldSize - gui.AgentSize
	moveAgents(g.agents, worldLimit, g.walkableArea)
	moveAgents(g.infectedAgents, worldLimit, g.walkableArea)

	for i := range g.infectedAgents {
		for j := 0; j < len(g.agents); {
			if g.infectedAgents[i].X == g.agents[j].X && g.infectedAgents[i].Y == g.agents[j].Y {
				if rand.Intn(100) > 50 {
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
		elapsedSeconds := time.Since(g.startTime).Seconds()
		fmt.Println(elapsedSeconds, ",", g.ticks)
		return ebiten.Termination
	}
	return nil
}

// moveAgents moves each agent one grid position using the available CPU workers.
func moveAgents(agents []Agent, worldLimit int, walkableArea [][]int) {
	// Limit the worker count to the CPU capacity and the number of agents to move.
	workerCount := min(runtime.GOMAXPROCS(0), len(agents))
	if workerCount == 0 {
		return
	}

	// Wait for every worker goroutine to finish before moving to the next update step.
	var workers sync.WaitGroup
	workers.Add(workerCount)

	// Split the agent slice into roughly equal, non-overlapping ranges.
	baseCount := len(agents) / workerCount
	extraAgents := len(agents) % workerCount
	start := 0

	for worker := 0; worker < workerCount; worker++ {
		agentCount := baseCount
		if worker < extraAgents {
			agentCount++
		}
		end := start + agentCount

		// Give each worker its own random number generator to avoid concurrent RNG access.
		rng := rand.New(rand.NewSource(rand.Int63()))

		go func(start, end int, rng *rand.Rand) {
			defer workers.Done()
			for i := start; i < end; i++ {
				newX := agents[i].X
				newY := agents[i].Y

				// Randomly choose one of the four cardinal movement directions.
				switch rng.Intn(4) {
				case 0:
					if newY < worldLimit {
						newY++
					}
				case 1:
					if newX < worldLimit {
						newX++
					}
				case 2:
					if newY > 0 {
						newY--
					}
				case 3:
					if newX > 0 {
						newX--
					}
				}

				// Apply the move only if the destination is on a walkable map section.
				if pathing.IsAllowedWalk(walkableArea, newX, newY) {
					agents[i].X = newX
					agents[i].Y = newY
				}
			}
		}(start, end, rng)

		start = end
	}

	// Wait until all ranges have been processed.
	workers.Wait()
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
		Agents:     g.uiAgents,
		Ticks:      g.ticks,
		Elapsed:    time.Since(g.startTime),
		ModelName:  "MULTI-THREAD MODEL",
		MapVisible: g.mapVisible,
	})
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return g.ui.Layout(outsideWidth, outsideHeight)
}

func main() {
	if len(os.Args) < 2 {
		log.Fatal("usage: multithread <agent-count>")
	}

	agentCount, err := strconv.Atoi(os.Args[1])
	if err != nil || agentCount < 1 {
		log.Fatal("agent-count must be a positive integer")
	}

	gridMap := "assets/Map Mask.png"
	mapTexture := "assets/Map.png"
	walkableSections := pathing.LoadGrid(gridMap)
	ui, err := gui.New(mapTexture)
	if err != nil {
		log.Fatal(err)
	}

	game := &Game{
		agents:         make([]Agent, 0, agentCount),
		infectedAgents: make([]Agent, 0, 4),
		startTime:      time.Now(),
		walkableArea:   walkableSections,
		ui:             ui,
		uiAgents:       make([]gui.Agent, 0, agentCount),
		mapVisible:     true,
	}
	for i := range agentCount {
		var x int
		var y int
		for {
			x = rand.Intn(gui.WorldSize - gui.AgentSize + 1)
			y = rand.Intn(gui.WorldSize - gui.AgentSize + 1)
			if pathing.IsAllowedWalk(walkableSections, x, y) {
				break
			}
		}
		agent := Agent{X: x, Y: y}
		switch i {
		case 10, 12, 20, 80:
			agent.infected = true
			game.infectedAgents = append(game.infectedAgents, agent)
		default:
			game.agents = append(game.agents, agent)
		}
	}

	ebiten.SetWindowSize(1280, 800)
	ebiten.SetWindowTitle("Agent Contagion Simulation (Multi Thread)")
	if err := ebiten.RunGame(game); err != nil {
		log.Fatal(err)
	}
}
