package simulation

type agentJob struct {
	agent     *Agent
	direction int
	detect    bool
	source    int
}

// Start creates exactly one persistent goroutine and inbox per agent.
// Start, Step, StepSerial and Close must be called by the same coordinator.
func (w *World) Start() {
	if w.closed {
		panic("simulation: Start after Close")
	}
	if w.inboxes != nil {
		return
	}
	count := len(w.Agents) + len(w.InfectedAgents)
	w.inboxes = make([]chan agentJob, count)
	w.lifetime.Add(count)
	for id := 0; id < count; id++ {
		inbox := make(chan agentJob, 1)
		w.inboxes[id] = inbox
		go w.runAgent(id, inbox)
	}
}

func (w *World) runAgent(id int, inbox <-chan agentJob) {
	defer w.lifetime.Done()
	for job := range inbox {
		if job.agent.ID != id {
			panic("simulation: wrong agent inbox")
		}
		if job.detect {
			row := w.contacts[job.source][:0]
			for j, other := range w.Agents {
				if samePosition(*job.agent, other) {
					row = append(row, j)
				}
			}
			w.contacts[job.source] = row
		} else {
			w.move(job.agent, job.direction)
		}
		w.phase.Done()
	}
}

// AgentGoroutines reports the dedicated agent goroutines, excluding runtime/GUI.
func (w *World) AgentGoroutines() int { return len(w.inboxes) }

// Close stops and joins all agent goroutines. Repeated calls are safe.
// The caller must finish the current Step before calling Close.
func (w *World) Close() {
	if w.closed {
		return
	}
	w.closed = true
	for _, inbox := range w.inboxes {
		close(inbox)
	}
	w.lifetime.Wait()
	w.inboxes = nil
}

// Preserve original initial IDs where possible, filling missing IDs for small
// populations. Every positive population starts with min(4, count) infected.
func initialInfections(count int) map[int]bool {
	initial := make(map[int]bool)
	for _, id := range []int{10, 12, 20, 80} {
		if id < count {
			initial[id] = true
		}
	}
	for id := 0; len(initial) < 4 && len(initial) < count; id++ {
		initial[id] = true
	}
	return initial
}
