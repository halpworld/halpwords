package maps_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/halpworld/halpwords/pkg/maps"
	"github.com/halpworld/halpwords/pkg/words"
)

// TestCostlyQuest checks the biggest quest over a list whose words all
// share their answers, the slowest kind for the puzzles.
func TestCostlyQuest(t *testing.T) {
	l := &words.List{Title: "x", Language: "fr"}
	var answers []string
	for i := range 15 {
		answers = append(answers, fmt.Sprintf("mot%c", 'a'+i))
	}
	for i := range 500 {
		l.Entries = append(l.Entries, words.Entry{Prompt: fmt.Sprintf("w%d", i), Answers: answers})
	}
	for i := range 1500 {
		l.Cloze = append(l.Cloze, words.ClozeLine{Sentence: "Un ___.", Answer: answers[i%15]})
	}
	m := *good()
	m.Locks = nil
	for i := range maps.MaxLocks {
		m.Locks = append(m.Locks, maps.Lock{X: 5, Y: 2, Puzzle: "reverse", Word: fmt.Sprintf("w%d", i)})
	}
	q := &maps.Quest{Title: "Big", Language: "fr"}
	for range maps.MaxMaps {
		q.Maps = append(q.Maps, m)
	}
	start := time.Now()
	q.Check([]*words.List{l})
	d := time.Since(start)
	t.Log(d)
	if d > 20*time.Second {
		t.Errorf("the checks took %v", d)
	}
}
