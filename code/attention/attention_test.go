package attention

import (
	"math"
	"math/rand/v2"
	"testing"
)

func random(rows, cols int, rng *rand.Rand) Matrix {
	m := make(Matrix, rows)
	for i := range m {
		m[i] = make([]float64, cols)
		for j := range m[i] {
			m[i][j] = rng.NormFloat64()
		}
	}
	return m
}

// Changing a later token must not change any earlier output. If it did,
// the model could read the answer during training.
func TestCausal(t *testing.T) {
	rng := rand.New(rand.NewPCG(7, 7))
	const T, C, H = 6, 8, 4
	x := random(T, C, rng)
	wq, wk, wv := random(C, H, rng), random(C, H, rng), random(C, H, rng)
	before, _ := Head(x, wq, wk, wv)

	x[4] = random(1, C, rng)[0] // edit position 4
	after, _ := Head(x, wq, wk, wv)

	for p := 0; p < 4; p++ {
		for j := range before[p] {
			if before[p][j] != after[p][j] {
				t.Fatalf("output at position %d changed when position 4 changed", p)
			}
		}
	}
	if before[4][0] == after[4][0] {
		t.Fatal("output at position 4 should change")
	}
}

func TestWeightsAreADistribution(t *testing.T) {
	rng := rand.New(rand.NewPCG(1, 1))
	x := random(5, 8, rng)
	_, w := Head(x, random(8, 4, rng), random(8, 4, rng), random(8, 4, rng))
	if len(w[0]) != 1 || w[0][0] != 1 {
		t.Fatalf("position 0 can only attend to itself, got %v", w[0])
	}
	for tt, row := range w {
		var sum float64
		for _, v := range row {
			sum += v
		}
		if math.Abs(sum-1) > 1e-12 {
			t.Fatalf("row %d sums to %v", tt, sum)
		}
	}
}
