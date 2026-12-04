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

// Agent represents a single individual with grid coordinates and infection status.
type Agent struct {
	X        int
	Y        int
	infected bool
}

// Game holds the complete simulation state and implements Ebiten's Game interface.
type Game struct {
	agents         []Agent
	infectedAgents []Agent
	newlyInfected  []bool // Reusable flag buffer for parallel infection checks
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

	// 1. Move healthy and infected agents in parallel across CPU workers
	moveAgents(g.agents, worldLimit, g.walkableArea)
	moveAgents(g.infectedAgents, worldLimit, g.walkableArea)

	// 2. Check collisions in parallel and apply state updates safely
	g.checkInfections()

	// 3. Terminate once all healthy agents have been infected
	if len(g.agents) == 0 {
		elapsedSeconds := time.Since(g.startTime).Seconds()
		fmt.Println(elapsedSeconds, ",", g.ticks)
		return ebiten.Termination
	}

	return nil
}

// moveAgents moves each agent one grid position in parallel using disjoint slice ranges.
func moveAgents(agents []Agent, worldLimit int, walkableArea [][]int) {
	workerCount := min(runtime.GOMAXPROCS(0), len(agents))
	if workerCount == 0 {
		return
	}

	var workers sync.WaitGroup
	workers.Add(workerCount)

	baseCount := len(agents) / workerCount
	extraAgents := len(agents) % workerCount
	start := 0

	for worker := 0; worker < workerCount; worker++ {
		agentCount := baseCount
		if worker < extraAgents {
			agentCount++
		}
		end := start + agentCount

		// Thread-local RNG eliminates lock contention on global rand
		rng := rand.New(rand.NewSource(rand.Int63()))

		go func(start, end int, rng *rand.Rand) {
			defer workers.Done()
			for i := start; i < end; i++ {
				newX := agents[i].X
				newY := agents[i].Y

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

				if pathing.IsAllowedWalk(walkableArea, newX, newY) {
					agents[i].X = newX
					agents[i].Y = newY
				}
			}
		}(start, end, rng)

		start = end
	}

	workers.Wait()
}

func (g *Game) checkInfections() {
	n := len(g.agents)
	if n == 0 || len(g.infectedAgents) == 0 {
		return
	}

	var infectedGrid [gui.WorldSize][gui.WorldSize]bool
	for _, inf := range g.infectedAgents {
		infectedGrid[inf.X][inf.Y] = true
	}

	g.newlyInfected = g.newlyInfected[:n]
	clear(g.newlyInfected)

	workerCount := min(runtime.GOMAXPROCS(0), n)
	var workers sync.WaitGroup
	workers.Add(workerCount)

	baseCount := n / workerCount
	extraAgents := n % workerCount
	start := 0

	//Parallel collision checks
	for worker := 0; worker < workerCount; worker++ {
		count := baseCount
		if worker < extraAgents {
			count++
		}
		end := start + count
		rng := rand.New(rand.NewSource(rand.Int63()))

		go func(start, end int, rng *rand.Rand) {
			defer workers.Done()
			for j := start; j < end; j++ {
				a := g.agents[j]
				if infectedGrid[a.X][a.Y] && rng.Intn(100) > 50 {
					g.newlyInfected[j] = true
				}
			}
		}(start, end, rng)

		start = end
	}

	workers.Wait()

	//scan to safely swap-remove newly infected agents on one thread
	for j := n - 1; j >= 0; j-- {
		if g.newlyInfected[j] {
			infectedAgent := g.agents[j]
			infectedAgent.infected = true
			g.infectedAgents = append(g.infectedAgents, infectedAgent)

			g.agents[j] = g.agents[len(g.agents)-1]
			g.agents = g.agents[:len(g.agents)-1]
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
		Agents:     g.uiAgents,
		Ticks:      g.ticks,
		Elapsed:    time.Since(g.startTime),
		ModelName:  "FULL MULTI-THREAD MODEL",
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

	// Local RNG for fast initial spawning
	spawnRng := rand.New(rand.NewSource(time.Now().UnixNano()))

	game := &Game{
		agents:         make([]Agent, 0, agentCount),
		infectedAgents: make([]Agent, 0, agentCount), // Pre-allocated to full capacity
		newlyInfected:  make([]bool, agentCount),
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
			x = spawnRng.Intn(gui.WorldSize - gui.AgentSize + 1)
			y = spawnRng.Intn(gui.WorldSize - gui.AgentSize + 1)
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
	ebiten.SetWindowTitle("Agent Contagion Simulation (Full Multi Thread)")
	ebiten.SetTPS(ebiten.SyncWithFPS)
	ebiten.SetVsyncEnabled(false)
	if err := ebiten.RunGame(game); err != nil {
		log.Fatal(err)
	}
}
