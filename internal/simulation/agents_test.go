package simulation

import (
	"bytes"
	"runtime"
	"testing"
)

func TestOnePersistentGoroutinePerAgent(t *testing.T) {
	w, err := New(openGrid(2), 2, 1, 100, 42)
	if err != nil {
		t.Fatal(err)
	}
	defer w.Close()
	w.Start()
	inboxes := append([]chan agentJob(nil), w.inboxes...)
	for tick := 0; tick < 10; tick++ {
		w.Step()
		if w.AgentGoroutines() != 100 {
			t.Fatal("wrong agent goroutine count")
		}
		for id, inbox := range inboxes {
			if w.inboxes[id] != inbox {
				t.Fatal("agent inbox was replaced")
			}
		}
	}
	if len(w.InfectedAgents) <= 4 {
		t.Fatal("test must exercise infection transitions")
	}
	// Inspect actual goroutine stacks, rather than relying only on channel count.
	buffer := make([]byte, 1<<20)
	n := runtime.Stack(buffer, true)
	if n == len(buffer) {
		t.Fatal("goroutine stack buffer truncated")
	}
	if count := bytes.Count(buffer[:n], []byte("simulation.(*World).runAgent(")); count != 100 {
		t.Fatalf("found %d actual agent goroutines, want 100", count)
	}
	w.Close()
	w.Close()
	if w.AgentGoroutines() != 0 {
		t.Fatal("workers not cleared after Close")
	}
}

func TestVariablePopulationAndStableIDs(t *testing.T) {
	for _, count := range []int{1, 3, 10, 81, 2500, 10000} {
		func() {
			w, err := New(openGrid(560), 560, 4, count, 42)
			if err != nil {
				t.Fatal(err)
			}
			defer w.Close()
			if w.AgentGoroutines() != 0 {
				t.Fatal("New must not start workers")
			}
			w.Start()
			w.Start()
			if w.AgentGoroutines() != count {
				t.Fatal("wrong population worker count")
			}
			w.Step()
			seen := make(map[int]bool)
			for _, group := range [][]Agent{w.Agents, w.InfectedAgents} {
				for _, a := range group {
					if a.ID < 0 || a.ID >= count || seen[a.ID] {
						t.Fatal("invalid or duplicate stable ID")
					}
					seen[a.ID] = true
				}
			}
			if len(seen) != count {
				t.Fatal("population changed")
			}
		}()
	}
}

func TestSerialDoesNotStartAgentGoroutines(t *testing.T) {
	w, err := New(openGrid(12), 12, 2, 100, 42)
	if err != nil {
		t.Fatal(err)
	}
	defer w.Close()
	w.StepSerial()
	if w.AgentGoroutines() != 0 {
		t.Fatal("serial mode created agent goroutines")
	}
}

func TestRejectNonPositivePopulation(t *testing.T) {
	for _, count := range []int{0, -1} {
		if _, err := New(openGrid(4), 4, 1, count, 42); err == nil {
			t.Fatal("expected population error")
		}
	}
}
