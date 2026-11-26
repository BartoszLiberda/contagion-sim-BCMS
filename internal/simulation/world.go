package simulation

import (
	"fmt"
	"math/rand"
	"sort"
	"sync"
)

// Agent stores the same position and infection state as the supplied model.
type Agent struct {
	ID       int
	X, Y     int
	Infected bool
}

// World is owned by the caller. Read its slices only after Step returns.
// Step must not be called concurrently for the same World.
type World struct {
	Agents         []Agent
	InfectedAgents []Agent
	Ticks          int
	grid           [][]int
	worldLimit     int
	agentSize      int
	rng            *rand.Rand
	contacts       [][]int
	ids            []int
	positions      []int
	inboxes        []chan agentJob
	phase          sync.WaitGroup
	lifetime       sync.WaitGroup
	closed         bool
}

func New(grid [][]int, worldSize, agentSize, count int, seed int64) (*World, error) {
	if agentSize < 1 || worldSize < agentSize || count < 1 {
		return nil, fmt.Errorf("invalid world size, agent size or population")
	}
	if len(grid) != worldSize {
		return nil, fmt.Errorf("mask height must equal world size")
	}
	for _, row := range grid {
		if len(row) != worldSize {
			return nil, fmt.Errorf("mask width must equal world size")
		}
	}
	w := &World{
		Agents: make([]Agent, 0, count), InfectedAgents: make([]Agent, 0, count),
		grid: grid, worldLimit: worldSize - agentSize, agentSize: agentSize,
		rng:      rand.New(rand.NewSource(seed)),
		contacts: make([][]int, count), ids: make([]int, count), positions: make([]int, count),
	}
	// Reject an unusable mask before entering the original rejection-sampling loop.
	found := false
	for y := 0; y <= w.worldLimit && !found; y++ {
		for x := 0; x <= w.worldLimit; x++ {
			if w.allowed(x, y) {
				found = true
				break
			}
		}
	}
	if !found {
		return nil, fmt.Errorf("mask has no walkable area large enough for an agent")
	}
	initial := initialInfections(count)
	for i := 0; i < count; i++ {
		a := Agent{ID: i}
		for {
			a.X = w.rng.Intn(w.worldLimit + 1)
			a.Y = w.rng.Intn(w.worldLimit + 1)
			if w.allowed(a.X, a.Y) {
				break
			}
		}
		if initial[i] {
			a.Infected = true
			w.InfectedAgents = append(w.InfectedAgents, a)
		} else {
			w.Agents = append(w.Agents, a)
		}
	}
	return w, nil
}

// Step executes one tick using one persistent goroutine per agent.
func (w *World) Step() bool {
	w.Start()
	w.Ticks++
	w.stepParallel()
	return len(w.Agents) == 0
}

// StepSerial executes the original loop order without starting agent goroutines.
func (w *World) StepSerial() bool {
	if w.closed {
		panic("simulation: StepSerial after Close")
	}
	w.Ticks++
	w.stepSerial()
	return len(w.Agents) == 0
}

func (w *World) stepSerial() {
	for i := range w.Agents {
		w.move(&w.Agents[i], w.rng.Intn(4))
	}
	for i := range w.InfectedAgents {
		w.move(&w.InfectedAgents[i], w.rng.Intn(4))
	}
	// Capture source count: newly infected agents transmit from the next tick.
	sources := len(w.InfectedAgents)
	for i := 0; i < sources; i++ {
		for j := 0; j < len(w.Agents); {
			if samePosition(w.InfectedAgents[i], w.Agents[j]) && w.rng.Intn(100) > 50 {
				w.infect(j)
				continue
			}
			j++
		}
	}
}

func (w *World) stepParallel() {
	susceptible, sources := len(w.Agents), len(w.InfectedAgents)
	// Random draws remain with the coordinator in original list order.
	// Each inbox belongs to a stable agent ID, even after swap-removal.
	w.phase.Add(susceptible + sources)
	for i := range w.Agents {
		a := &w.Agents[i]
		w.inboxes[a.ID] <- agentJob{agent: a, direction: w.rng.Intn(4)}
	}
	for i := range w.InfectedAgents {
		a := &w.InfectedAgents[i]
		w.inboxes[a.ID] <- agentJob{agent: a, direction: w.rng.Intn(4)}
	}
	w.phase.Wait()

	// All movement has finished. Infected agents detect their own contacts;
	// susceptible agents wait for the next movement phase.
	w.phase.Add(sources)
	for i := 0; i < sources; i++ {
		a := &w.InfectedAgents[i]
		w.inboxes[a.ID] <- agentJob{agent: a, detect: true, source: i}
	}
	w.phase.Wait()
	w.applyContacts(sources, susceptible)
}

func (w *World) applyContacts(sources, susceptible int) {
	for j := 0; j < susceptible; j++ {
		w.ids[j], w.positions[j] = j, j
	}
	// Swap-removal changes list order. Track original indices and sort current
	// positions to reproduce the source model's exact random-draw order.
	for i := 0; i < sources; i++ {
		row := w.contacts[i]
		current := row[:0]
		for _, originalID := range row {
			if j := w.positions[originalID]; j >= 0 {
				current = append(current, j)
			}
		}
		sort.Ints(current)
		for _, j := range current {
			// A matching tail agent moved into j must be attempted immediately,
			// just as continue does in the original inner infection loop.
			for j < len(w.Agents) && samePosition(w.InfectedAgents[i], w.Agents[j]) {
				if w.rng.Intn(100) <= 50 {
					break
				}
				last := len(w.Agents) - 1
				removedID, movedID := w.ids[j], w.ids[last]
				w.ids[j] = movedID
				w.positions[movedID] = j
				w.positions[removedID] = -1
				w.infect(j)
			}
		}
	}
}

func (w *World) infect(j int) {
	a := w.Agents[j]
	a.Infected = true
	w.InfectedAgents = append(w.InfectedAgents, a)
	w.Agents[j] = w.Agents[len(w.Agents)-1]
	w.Agents = w.Agents[:len(w.Agents)-1]
}

func (w *World) move(a *Agent, direction int) {
	x, y := a.X, a.Y
	switch direction {
	case 0:
		if y < w.worldLimit {
			y++
		}
	case 1:
		if x < w.worldLimit {
			x++
		}
	case 2:
		if y > 0 {
			y--
		}
	case 3:
		if x > 0 {
			x--
		}
	}
	if w.allowed(x, y) {
		a.X, a.Y = x, y
	}
}

func (w *World) allowed(x, y int) bool {
	if x < 0 || y < 0 || x > w.worldLimit || y > w.worldLimit {
		return false
	}
	for dy := 0; dy < w.agentSize; dy++ {
		for dx := 0; dx < w.agentSize; dx++ {
			if w.grid[y+dy][x+dx] == 0 {
				return false
			}
		}
	}
	return true
}

func samePosition(a, b Agent) bool { return a.X == b.X && a.Y == b.Y }
