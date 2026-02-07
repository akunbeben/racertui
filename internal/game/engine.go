package game

import (
	"math/rand"
	"strings"
	"time"
)

// GameState represents the current state of a typing game
type GameState struct {
	Target    string
	Typed     string
	Correct   int
	Incorrect int
	StartTime time.Time
	Started   bool
	Finished  bool
}

// NewGame creates a new game with random words
func NewGame(wordCount int) *GameState {
	words := pickRandomWords(wordCount)
	return &GameState{
		Target: strings.Join(words, " "),
	}
}

// ProcessInput handles a single character input
// Returns true if game is finished
func (g *GameState) ProcessInput(char byte) bool {
	if g.Finished {
		return true
	}

	// Start timer on first input
	if !g.Started {
		g.StartTime = time.Now()
		g.Started = true
	}

	g.Typed += string(char)

	// Track correctness
	pos := len(g.Typed) - 1
	if pos < len(g.Target) {
		if g.Typed[pos] == g.Target[pos] {
			g.Correct++
		} else {
			g.Incorrect++
		}
	}

	// Check win condition
	if len(g.Typed) >= len(g.Target) {
		g.Finished = true
		return true
	}

	return false
}

// Backspace removes the last character
func (g *GameState) Backspace() {
	if len(g.Typed) > 0 {
		g.Typed = g.Typed[:len(g.Typed)-1]
	}
}

// Progress returns completion percentage (0-100)
func (g *GameState) Progress() float64 {
	if len(g.Target) == 0 {
		return 0
	}
	return float64(len(g.Typed)) / float64(len(g.Target)) * 100
}

func pickRandomWords(count int) []string {
	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	result := make([]string, count)
	for i := range result {
		result[i] = WordList[rng.Intn(len(WordList))]
	}
	return result
}
