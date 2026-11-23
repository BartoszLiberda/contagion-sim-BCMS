package pathing

import "github.com/bartoszliberda/contagion-sim-BCMS/gui"

func IsAllowedWalk(walkable [][]int, x, y int) bool {
	// Loop through every pixel of the agent and check what its on (white or black)
	for dy := range gui.AgentSize {
		for dx := range gui.AgentSize {
			// If any pixel is on a 0 (black), the agent can't be there
			if walkable[y+dy][x+dx] == 0 {
				return false
			}
		}
	}
	// all were 1 (white)
	return true
}
