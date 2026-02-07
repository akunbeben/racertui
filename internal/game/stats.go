package game

import "time"

// Stats contains game statistics
type Stats struct {
	Duration  time.Duration
	WPM       float64
	Accuracy  float64
	Correct   int
	Incorrect int
}

// CalculateStats computes final game statistics
func (g *GameState) CalculateStats() Stats {
	elapsed := time.Since(g.StartTime)

	var accuracy float64
	if g.Correct+g.Incorrect > 0 {
		accuracy = float64(g.Correct) / float64(g.Correct+g.Incorrect) * 100
	}

	var wpm float64
	minutes := elapsed.Minutes()
	if minutes > 0 {
		wpm = (float64(len(g.Typed)) / 5.0) / minutes
	}

	return Stats{
		Duration:  elapsed,
		WPM:       wpm,
		Accuracy:  accuracy,
		Correct:   g.Correct,
		Incorrect: g.Incorrect,
	}
}
