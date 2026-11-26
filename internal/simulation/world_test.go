package simulation

import (
	"fmt"
	"math/rand"
	"reflect"
	"testing"
)

// This independent reference retains the supplied main.go loop order,
// swap-removal, movement bounds and infection threshold.
type reference struct {
	agents, infected []Agent
	grid             [][]int
	size, agentSize  int
	rng              *rand.Rand
}

func (r *reference) allowed(x, y int) bool {
	for dy := 0; dy < r.agentSize; dy++ {
		for dx := 0; dx < r.agentSize; dx++ {
			if r.grid[y+dy][x+dx] == 0 {
				return false
			}
		}
	}
	return true
}

func newReference(grid [][]int, size, agentSize, count int, seed int64) *reference {
	r := &reference{grid: grid, size: size, agentSize: agentSize, rng: rand.New(rand.NewSource(seed)),
		agents: make([]Agent, 0, count), infected: make([]Agent, 0, count)}
	for i := 0; i < count; i++ {
		a := Agent{ID: i}
		for {
			a.X, a.Y = r.rng.Intn(size-agentSize+1), r.rng.Intn(size-agentSize+1)
			if r.allowed(a.X, a.Y) {
				break
			}
		}
		if referenceInitial(count)[i] {
			a.Infected = true
			r.infected = append(r.infected, a)
		} else {
			r.agents = append(r.agents, a)
		}
	}
	return r
}

func (r *reference) step() {
	for _, agents := range [][]Agent{r.agents, r.infected} {
		for i := range agents {
			x, y := agents[i].X, agents[i].Y
			switch r.rng.Intn(4) {
			case 0:
				if y < r.size-r.agentSize {
					y++
				}
			case 1:
				if x < r.size-r.agentSize {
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
			if r.allowed(x, y) {
				agents[i].X, agents[i].Y = x, y
			}
		}
	}
	for i := range r.infected {
		for j := 0; j < len(r.agents); {
			if r.infected[i].X == r.agents[j].X && r.infected[i].Y == r.agents[j].Y {
				if r.rng.Intn(100) > 50 {
					a := r.agents[j]
					a.Infected = true
					r.infected = append(r.infected, a)
					r.agents[j] = r.agents[len(r.agents)-1]
					r.agents = r.agents[:len(r.agents)-1]
					continue
				}
			}
			j++
		}
	}
}

func openGrid(size int) [][]int {
	grid := make([][]int, size)
	for y := range grid {
		grid[y] = make([]int, size)
		for x := range grid[y] {
			grid[y][x] = 1
		}
	}
	return grid
}

func checkParity(t *testing.T, grid [][]int, size, agentSize, count, ticks int, parallel bool, seed int64) {
	t.Helper()
	w, err := New(grid, size, agentSize, count, seed)
	if err != nil {
		t.Fatal(err)
	}
	defer w.Close()
	r := newReference(grid, size, agentSize, count, seed)
	previousInfected := len(w.InfectedAgents)
	for tick := 0; tick <= ticks; tick++ {
		if !reflect.DeepEqual(w.Agents, r.agents) || !reflect.DeepEqual(w.InfectedAgents, r.infected) {
			t.Fatalf("state differs at tick %d, parallel %t, seed %d", tick, parallel, seed)
		}
		if len(w.Agents)+len(w.InfectedAgents) != count || len(w.InfectedAgents) < previousInfected {
			t.Fatal("population or monotonic infection invariant failed")
		}
		for _, agents := range [][]Agent{w.Agents, w.InfectedAgents} {
			for _, a := range agents {
				if !w.allowed(a.X, a.Y) {
					t.Fatal("agent left walkable area")
				}
			}
		}
		previousInfected = len(w.InfectedAgents)
		if tick == ticks {
			break
		}
		var done bool
		if !parallel {
			done = w.StepSerial()
		} else {
			done = w.Step()
		}
		r.step()
		if done != (len(r.agents) == 0) {
			t.Fatal("termination differs")
		}
	}
	if w.rng.Int63() != r.rng.Int63() {
		t.Fatal("random stream differs")
	}
}

func TestParallelMatchesSuppliedSerial(t *testing.T) {
	grid := openGrid(12)
	for y := 0; y < 9; y++ {
		grid[y][5] = 0
	}
	for _, parallel := range []bool{false, true} {
		for seed := int64(0); seed < 20; seed++ {
			t.Run(fmt.Sprintf("parallel%t/seed%d", parallel, seed), func(t *testing.T) {
				checkParity(t, grid, 12, 2, 120, 50, parallel, seed)
			})
		}
	}
}

func TestDenseContactsAndSwapRemoval(t *testing.T) {
	for seed := int64(0); seed < 40; seed++ {
		checkParity(t, openGrid(1), 1, 1, 100, 5, true, seed)
		checkParity(t, openGrid(3), 3, 1, 100, 15, true, seed)
	}
}

func TestSmallPopulation(t *testing.T) {
	checkParity(t, openGrid(8), 8, 4, 10, 25, true, 42)
}

func TestSuppliedMapParity(t *testing.T) {
	grid, err := LoadGrid("../../assets/Map Mask.png", 560)
	if err != nil {
		t.Fatal(err)
	}
	for _, parallel := range []bool{false, true} {
		checkParity(t, grid, 560, 4, 2500, 100, parallel, 42)
	}
}

func TestOriginalInfectionThreshold(t *testing.T) {
	// Exercise all 100 first-draw outcomes against a single contact.
	seen := make(map[int]bool)
	for seed := int64(0); len(seen) < 100; seed++ {
		roll := rand.New(rand.NewSource(seed)).Intn(100)
		if seen[roll] {
			continue
		}
		seen[roll] = true
		w := &World{Agents: []Agent{{}}, InfectedAgents: []Agent{{Infected: true}},
			rng: rand.New(rand.NewSource(seed)), contacts: [][]int{{0}}, ids: make([]int, 1), positions: make([]int, 1)}
		w.applyContacts(1, 1)
		if (len(w.Agents) == 0) != (roll > 50) {
			t.Fatalf("wrong threshold at roll %d", roll)
		}
	}
}

func TestRejectUnusableMasks(t *testing.T) {
	for _, grid := range [][][]int{nil, {{1}}, {{0, 0}, {0, 0}}, {{1, 0}, {0, 1}}} {
		if _, err := New(grid, 2, 2, 100, 42); err == nil {
			t.Fatal("expected invalid-mask error")
		}
	}
}

func referenceInitial(count int) map[int]bool {
	result := map[int]bool{}
	for _, id := range []int{10, 12, 20, 80} {
		if id < count {
			result[id] = true
		}
	}
	for i := 0; len(result) < 4 && i < count; i++ {
		result[i] = true
	}
	return result
}
