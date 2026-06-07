package scorer

import (
	"sort"

	"github.com/oranmoshai/skills-similarity/loader"
	"github.com/oranmoshai/skills-similarity/similarity"
)

type Pair struct {
	A     loader.Skill
	B     loader.Skill
	Score float64
}

type Scorer struct {
	comparer  similarity.Comparer
	threshold float64
}

func New(comparer similarity.Comparer, threshold float64) *Scorer {
	return &Scorer{comparer: comparer, threshold: threshold}
}

// Score compares every pair of skills and returns those at or above the
// threshold, sorted by descending score. Normalisation is owned by the comparer,
// so the raw description text is passed straight through.
func (s *Scorer) Score(skills []loader.Skill) []Pair {
	scoreFn := s.pairScorer(skills)

	var pairs []Pair
	for i := 0; i < len(skills); i++ {
		for j := i + 1; j < len(skills); j++ {
			if score := scoreFn(i, j); score >= s.threshold {
				pairs = append(pairs, Pair{A: skills[i], B: skills[j], Score: score})
			}
		}
	}

	sort.Slice(pairs, func(i, j int) bool {
		return pairs[i].Score > pairs[j].Score
	})

	return pairs
}

// pairScorer returns a function that scores the pair (i, j). When the comparer
// supports vectorisation, each description is vectorised once up front so the
// O(n²) loop does not re-tokenise the same text repeatedly.
func (s *Scorer) pairScorer(skills []loader.Skill) func(i, j int) float64 {
	if vc, ok := s.comparer.(similarity.VectorComparer); ok {
		vectors := make([]similarity.Vector, len(skills))
		for i, sk := range skills {
			vectors[i] = vc.Vectorize(sk.Description)
		}
		return func(i, j int) float64 {
			return vc.CompareVectors(vectors[i], vectors[j])
		}
	}
	return func(i, j int) float64 {
		return s.comparer.Compare(skills[i].Description, skills[j].Description)
	}
}
