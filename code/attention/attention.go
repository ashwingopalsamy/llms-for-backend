// Package attention is one head of causal self-attention, written with plain
// loops so every multiply is visible. This is the part a bigram model lacks:
// a way for each position to pull in information from earlier positions.
package attention

import (
	"math"

	"github.com/ashwingopalsamy/llms-for-backend/bigram"
)

// Matrix is rows of float64. X[t] is the vector for position t.
type Matrix [][]float64

// MatMul returns a (n×k) times b (k×m).
func MatMul(a, b Matrix) Matrix {
	out := make(Matrix, len(a))
	for i := range a {
		out[i] = make([]float64, len(b[0]))
		for p := range b {
			for j := range b[0] {
				out[i][j] += a[i][p] * b[p][j]
			}
		}
	}
	return out
}

// Head computes one attention head over x (T positions × C features).
//
//	Q = x·Wq   what each position is looking for
//	K = x·Wk   what each position offers
//	V = x·Wv   what each position hands over if chosen
//
// Position t scores every s ≤ t with q_t·k_s / sqrt(d), turns the scores
// into weights with softmax, and returns the weighted sum of the v_s.
// Positions after t get no weight at all: that is the causal mask, and it is
// what lets the model be trained to predict token t+1 without seeing it.
func Head(x, wq, wk, wv Matrix) (out, weights Matrix) {
	q, k, v := MatMul(x, wq), MatMul(x, wk), MatMul(x, wv)
	d := float64(len(q[0]))
	T := len(x)
	out = make(Matrix, T)
	weights = make(Matrix, T)
	for t := range T {
		scores := make([]float64, t+1) // only s = 0..t
		for s := 0; s <= t; s++ {
			var dot float64
			for i := range q[t] {
				dot += q[t][i] * k[s][i]
			}
			scores[s] = dot / math.Sqrt(d)
		}
		w := bigram.Softmax(scores)
		weights[t] = w
		out[t] = make([]float64, len(v[0]))
		for s, ws := range w {
			for j := range v[s] {
				out[t][j] += ws * v[s][j]
			}
		}
	}
	return out, weights
}
