package similarity

import (
	"github.com/oranmoshai/skills-similarity/extractor"
	"math"
)

// TFIDFComparer computes cosine similarity using TF-IDF vectors.
// It must be built from the full corpus so IDF values are accurate.
type TFIDFComparer struct {
	idf map[string]float64
}

// NewTFIDF builds IDF weights from the corpus of documents.
func NewTFIDF(documents []string) *TFIDFComparer {
	df := make(map[string]int) // document frequency per term
	N := len(documents)

	for _, doc := range documents {
		seen := make(map[string]bool)
		for _, token := range extractor.Tokenize(extractor.Normalize(doc)) {
			if !seen[token] {
				df[token]++
				seen[token] = true
			}
		}
	}

	idf := make(map[string]float64, len(df))
	for term, count := range df {
		// Smooth IDF: log((N+1)/(df+1)) + 1
		idf[term] = math.Log(float64(N+1)/float64(count+1)) + 1.0
	}

	return &TFIDFComparer{idf: idf}
}

func (c *TFIDFComparer) Name() string { return "tfidf-cosine" }

func (c *TFIDFComparer) Compare(a, b string) float64 {
	return c.CompareVectors(c.Vectorize(a), c.Vectorize(b))
}

// CompareVectors returns the cosine similarity between two precomputed vectors.
func (c *TFIDFComparer) CompareVectors(a, b Vector) float64 {
	return cosineSimilarity(a, b)
}

// Vectorize builds the TF-IDF vector for text. Callers doing all-pairs work can
// vectorise each document once and feed the results to CompareVectors.
func (c *TFIDFComparer) Vectorize(text string) Vector {
	tokens := extractor.Tokenize(extractor.Normalize(text))
	if len(tokens) == 0 {
		return nil
	}

	tf := make(map[string]float64)
	for _, t := range tokens {
		tf[t]++
	}

	vec := make(Vector, len(tf))
	for term, count := range tf {
		idfVal := c.idf[term] // zero for unseen terms
		vec[term] = (count / float64(len(tokens))) * idfVal
	}
	return vec
}

func cosineSimilarity(a, b Vector) float64 {
	if len(a) == 0 || len(b) == 0 {
		return 0
	}

	var dot, normA, normB float64
	for term, valA := range a {
		dot += valA * b[term]
		normA += valA * valA
	}
	for _, valB := range b {
		normB += valB * valB
	}

	if normA == 0 || normB == 0 {
		return 0
	}
	return dot / (math.Sqrt(normA) * math.Sqrt(normB))
}
