package words

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

// TestIndexAnswers: the index finds the entries ClozeLine.Match finds,
// in order, with the same spelling of the answer.
func TestIndexAnswers(t *testing.T) {
	entries := []Entry{
		{Prompt: "friend", Answers: []string{"l'ami", "L’Amie", "l'amie"}},
		{Prompt: "girlfriend", Answers: []string{"l'amie"}},
		{Prompt: "summer", Answers: []string{"l'e\u0301te\u0301"}},
		{Prompt: "yes", Answers: []string{"oui"}},
	}
	x := IndexAnswers(entries)
	for _, answer := range []string{"l'ami", "L'AMIE", "l’amie", " l'amie ", "l'\u00e9t\u00e9", "oui", "non", ""} {
		c := ClozeLine{Answer: answer}
		var want []AnswerMatch
		for i, e := range entries {
			if a, ok := c.Match(e); ok {
				want = append(want, AnswerMatch{i, a})
			}
		}
		if got := x.Matches(c); fmt.Sprint(got) != fmt.Sprint(want) {
			t.Errorf("Matches(%q) = %v, want %v", answer, got, want)
		}
	}
}

// bigList is a list with n words and n gap-fill sentences, each for the
// last word; bad adds a sentence no word fits.
func bigList(n int, bad bool) string {
	var b strings.Builder
	b.WriteString("language: fr\n")
	for i := range n {
		fmt.Fprintf(&b, "w%d = m%d\n", i, i)
	}
	for range n {
		fmt.Fprintf(&b, ">> ___ | m%d\n", n-1)
	}
	if bad {
		b.WriteString(">> ___ | zut\n")
	}
	return b.String()
}

// TestManyGaps: checking the sentences of a long list takes a moment, not
// minutes (comparing every sentence with every word took over a minute
// for a list this long).
func TestManyGaps(t *testing.T) {
	const n = 10000
	start := time.Now()
	l, err := Parse(strings.NewReader(bigList(n, false)), "big.txt")
	if err != nil || len(l.Cloze) != n || l.Title != "big" {
		t.Fatalf("Parse: %v", err)
	}
	_, err = Parse(strings.NewReader(bigList(n, true)), "big.txt")
	if want := fmt.Sprintf("big.txt line %d: the gap's answer \"zut\" is not one of the list's answers", 2*n+2); err == nil || err.Error() != want {
		t.Errorf("error %v, want %q", err, want)
	}
	l, ps := ParseLenient(strings.NewReader(bigList(n, true)), "big.txt")
	if len(l.Cloze) != n || len(ps) != 1 {
		t.Errorf("ParseLenient kept %d sentences with %d problems", len(l.Cloze), len(ps))
	}
	if d := time.Since(start); d > 10*time.Second {
		t.Errorf("reading three lists took %v", d)
	}
}
