package main

import (
	"flag"
	"fmt"
	"log"
	"path/filepath"
	"runtime"
	"time"

	"github.com/bartoszliberda/contagion-sim-BCMS/gui"
	"github.com/bartoszliberda/contagion-sim-BCMS/internal/simulation"
	"github.com/hajimehoshi/ebiten/v2"
)

type Game struct {
	world     *simulation.World
	serial    bool
	startTime time.Time
	ui        *gui.GUI
	uiAgents  []gui.Agent
}

func (g *Game) Update() error {
	var done bool
	if g.serial {
		done = g.world.StepSerial()
	} else {
		done = g.world.Step()
	}
	if done {
		log.Printf("Time Taken %v; ticks=%d", time.Since(g.startTime), g.world.Ticks)
		return ebiten.Termination
	}
	return nil
}

// All rendering stays in Ebitengine callbacks after worker completion.
func (g *Game) Draw(screen *ebiten.Image) {
	g.uiAgents = g.uiAgents[:0]
	for _, agents := range [][]simulation.Agent{g.world.Agents, g.world.InfectedAgents} {
		for _, agent := range agents {
			g.uiAgents = append(g.uiAgents, gui.Agent{X: agent.X, Y: agent.Y, Infected: agent.Infected})
		}
	}
	modelName := "MULTI-THREAD MODEL"
	if g.serial {
		modelName = "SINGLE-THREAD MODEL"
	}
	g.ui.Draw(screen, gui.State{
		Agents: g.uiAgents, Ticks: g.world.Ticks,
		Elapsed: time.Since(g.startTime), ModelName: modelName,
	})
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return g.ui.Layout(outsideWidth, outsideHeight)
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	agentCount := flag.Int("agents", 2500, "Population; one dedicated goroutine per agent")
	serial := flag.Bool("serial", false, "Run sequentially without agent goroutines")
	seed := flag.Int64("seed", time.Now().UnixNano(), "Random seed for repeatable runs")
	assets := flag.String("assets", "assets", "Directory containing Map.png and Map Mask.png")
	flag.Parse()
	if *agentCount < 1 {
		return fmt.Errorf("agents must be at least 1")
	}
	grid, err := simulation.LoadGrid(filepath.Join(*assets, "Map Mask.png"), gui.WorldSize)
	if err != nil {
		return err
	}
	world, err := simulation.New(grid, gui.WorldSize, gui.AgentSize, *agentCount, *seed)
	if err != nil {
		return err
	}
	defer world.Close()
	if !*serial {
		world.Start()
	}
	ui, err := gui.New(filepath.Join(*assets, "Map.png"))
	if err != nil {
		return err
	}
	game := &Game{world: world, serial: *serial, startTime: time.Now(), ui: ui,
		uiAgents: make([]gui.Agent, 0, *agentCount)}
	log.Printf("seed=%d agents=%d agent_goroutines=%d GOMAXPROCS=%d", *seed, *agentCount, world.AgentGoroutines(), runtime.GOMAXPROCS(0))
	ebiten.SetWindowSize(1280, 800)
	title := "Agent Contagion Simulation (Multi Thread)"
	if *serial {
		title = "Agent Contagion Simulation (Single Thread Reference)"
	}
	ebiten.SetWindowTitle(title)
	return ebiten.RunGame(game)
}
