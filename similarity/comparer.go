package similarity

// Comparer computes a similarity score between two text strings.
// Score is in [0.0, 1.0] where 1.0 means identical.
type Comparer interface {
	Name() string
	Compare(a, b string) float64
}

// Vector is a sparse term-weight vector.
type Vector map[string]float64

// VectorComparer is an optional optimisation over Comparer: callers that compare
// the same documents many times (e.g. all-pairs scoring) can vectorise each
// document once and reuse the vectors, avoiding repeated tokenisation.
type VectorComparer interface {
	Comparer
	Vectorize(text string) Vector
	CompareVectors(a, b Vector) float64
}
