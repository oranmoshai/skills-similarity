package similarity_test

import (
	"math"
	"testing"

	"github.com/oranmoshai/skills-similarity/similarity"
)

func TestNewTFIDF_SharingRareTermScoresHigher(t *testing.T) {
	// "common" appears in all 3 docs → low IDF, low discriminating power
	// "rare" appears in only 2 docs → higher IDF, more discriminating
	corpus := []string{
		"common rare alpha",
		"common rare beta",
		"common gamma delta",
	}
	c := similarity.NewTFIDF(corpus)

	// corpus[0] and corpus[1] share both "common" (low IDF) and "rare" (higher IDF)
	shareRare := c.Compare(corpus[0], corpus[1])
	// corpus[0] and corpus[2] share only "common" (low IDF)
	shareOnlyCommon := c.Compare(corpus[0], corpus[2])

	t.Logf("sharing rare term:       %.4f", shareRare)
	t.Logf("sharing only common term: %.4f", shareOnlyCommon)

	if shareRare <= shareOnlyCommon {
		t.Errorf("sharing a rare term should produce a higher score: %.4f <= %.4f",
			shareRare, shareOnlyCommon)
	}
}

func TestTFIDFComparer_IdenticalText(t *testing.T) {
	corpus := []string{
		"review code changes for bugs",
		"launch the application server",
	}
	c := similarity.NewTFIDF(corpus)

	score := c.Compare(corpus[0], corpus[0])
	if math.Abs(score-1.0) > 1e-9 {
		t.Errorf("identical texts: expected score 1.0, got %.6f", score)
	}
}

func TestTFIDFComparer_CompletelyDifferent(t *testing.T) {
	corpus := []string{
		"review code changes",
		"launch application",
	}
	c := similarity.NewTFIDF(corpus)

	// Texts sharing no tokens at all
	score := c.Compare("xyzzy foo", "quux bar")
	if score != 0.0 {
		t.Errorf("completely different texts: expected 0.0, got %.6f", score)
	}
}

func TestTFIDFComparer_SimilarHigherThanDifferent(t *testing.T) {
	corpus := []string{
		"review code changes for bugs and security issues",
		"review pull request changes for bugs and security vulnerabilities",
		"launch and start the application server",
	}
	c := similarity.NewTFIDF(corpus)

	similar := c.Compare(corpus[0], corpus[1])
	different := c.Compare(corpus[0], corpus[2])

	t.Logf("similar pair:   %.4f", similar)
	t.Logf("different pair: %.4f", different)

	if similar <= different {
		t.Errorf("similar score (%.4f) should be > different score (%.4f)", similar, different)
	}
}

func TestTFIDFComparer_EmptyInputs(t *testing.T) {
	corpus := []string{"some text here", "other text there"}
	c := similarity.NewTFIDF(corpus)

	if score := c.Compare("", "some text"); score != 0.0 {
		t.Errorf("empty first arg: expected 0, got %.4f", score)
	}
	if score := c.Compare("some text", ""); score != 0.0 {
		t.Errorf("empty second arg: expected 0, got %.4f", score)
	}
	if score := c.Compare("", ""); score != 0.0 {
		t.Errorf("both empty: expected 0, got %.4f", score)
	}
}

func TestTFIDFComparer_OnlyStopWords(t *testing.T) {
	corpus := []string{"the a an", "is was were"}
	c := similarity.NewTFIDF(corpus)

	// After stop-word removal both texts are empty → score should be 0
	score := c.Compare("the a an", "is was were")
	if score != 0.0 {
		t.Errorf("stop-word-only texts: expected 0, got %.4f", score)
	}
}

func TestTFIDFComparer_Name(t *testing.T) {
	c := similarity.NewTFIDF([]string{"a b c"})
	if c.Name() != "tfidf-cosine" {
		t.Errorf("Name() = %q, want %q", c.Name(), "tfidf-cosine")
	}
}

func TestTFIDFComparer_ScoreInRange(t *testing.T) {
	corpus := []string{
		"review code for bugs",
		"review pull request changes",
		"deploy application to production",
	}
	c := similarity.NewTFIDF(corpus)

	for i := range corpus {
		for j := i + 1; j < len(corpus); j++ {
			score := c.Compare(corpus[i], corpus[j])
			if score < 0.0 || score > 1.0 {
				t.Errorf("score out of [0,1]: Compare(%q, %q) = %.6f", corpus[i], corpus[j], score)
			}
		}
	}
}
