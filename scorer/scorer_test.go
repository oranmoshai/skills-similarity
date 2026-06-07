package scorer_test

import (
	"testing"

	"github.com/oranmoshai/skills-similarity/loader"
	"github.com/oranmoshai/skills-similarity/scorer"
	"github.com/oranmoshai/skills-similarity/similarity"
)

func makeSkill(id, name, description string) loader.Skill {
	return loader.Skill{ID: id, Name: name, Description: description, Body: description}
}

func buildComparer(skills []loader.Skill) *similarity.TFIDFComparer {
	corpus := make([]string, len(skills))
	for i, s := range skills {
		corpus[i] = s.Description
	}
	return similarity.NewTFIDF(corpus)
}

func TestScorer_AllPairsGenerated(t *testing.T) {
	skills := []loader.Skill{
		makeSkill("a", "A", "review code for bugs"),
		makeSkill("b", "B", "review pull request changes"),
		makeSkill("c", "C", "deploy application"),
	}
	c := buildComparer(skills)
	// Use threshold 0 to capture all pairs
	pairs := scorer.New(c, 0.0).Score(skills)

	// n=3 → C(3,2) = 3 pairs
	if len(pairs) != 3 {
		t.Errorf("expected 3 pairs for 3 skills, got %d", len(pairs))
	}
}

func TestScorer_ThresholdFiltersLowScores(t *testing.T) {
	skills := []loader.Skill{
		makeSkill("a", "A", "review code for bugs and issues"),
		makeSkill("b", "B", "review pull request for bugs"),
		makeSkill("c", "C", "deploy application to kubernetes cluster"),
	}
	c := buildComparer(skills)

	highThresholdPairs := scorer.New(c, 0.99).Score(skills)
	lowThresholdPairs := scorer.New(c, 0.0).Score(skills)

	if len(highThresholdPairs) >= len(lowThresholdPairs) {
		t.Errorf("high threshold should produce fewer pairs: high=%d low=%d",
			len(highThresholdPairs), len(lowThresholdPairs))
	}
}

func TestScorer_SortedByScoreDescending(t *testing.T) {
	skills := []loader.Skill{
		makeSkill("a", "A", "review code for bugs and security issues"),
		makeSkill("b", "B", "review pull request code for bugs"),
		makeSkill("c", "C", "deploy application server"),
	}
	c := buildComparer(skills)
	pairs := scorer.New(c, 0.0).Score(skills)

	for i := 1; i < len(pairs); i++ {
		if pairs[i].Score > pairs[i-1].Score {
			t.Errorf("pairs not sorted descending at index %d: %.4f > %.4f",
				i, pairs[i].Score, pairs[i-1].Score)
		}
	}
}

func TestScorer_AllPairsAboveThreshold(t *testing.T) {
	skills := []loader.Skill{
		makeSkill("a", "A", "review code bugs"),
		makeSkill("b", "B", "review pull request bugs"),
		makeSkill("c", "C", "deploy application"),
	}
	c := buildComparer(skills)
	threshold := 0.3
	pairs := scorer.New(c, threshold).Score(skills)

	for _, p := range pairs {
		if p.Score < threshold {
			t.Errorf("pair (%s, %s) has score %.4f below threshold %.4f",
				p.A.Name, p.B.Name, p.Score, threshold)
		}
	}
}

func TestScorer_TooFewSkills(t *testing.T) {
	skills := []loader.Skill{
		makeSkill("a", "A", "review code"),
	}
	c := buildComparer(skills)
	pairs := scorer.New(c, 0.0).Score(skills)

	if len(pairs) != 0 {
		t.Errorf("expected 0 pairs for single skill, got %d", len(pairs))
	}
}

func TestScorer_NoSkills(t *testing.T) {
	c := similarity.NewTFIDF([]string{"placeholder"})
	pairs := scorer.New(c, 0.0).Score(nil)

	if len(pairs) != 0 {
		t.Errorf("expected 0 pairs for empty skills, got %d", len(pairs))
	}
}

func TestScorer_PairFieldsPopulated(t *testing.T) {
	skills := []loader.Skill{
		makeSkill("id-a", "Skill A", "review code for bugs"),
		makeSkill("id-b", "Skill B", "review code for issues"),
	}
	c := buildComparer(skills)
	pairs := scorer.New(c, 0.0).Score(skills)

	if len(pairs) == 0 {
		t.Fatal("expected at least one pair")
	}
	p := pairs[0]
	if p.A.ID == "" || p.B.ID == "" {
		t.Error("pair skill IDs should be populated")
	}
	if p.A.Name == "" || p.B.Name == "" {
		t.Error("pair skill names should be populated")
	}
	if p.Score < 0 || p.Score > 1 {
		t.Errorf("score out of range: %.4f", p.Score)
	}
}
