package autograd

import (
	"fmt"
	"math"
	"testing"
)

// A node used in several places collects gradient from each use.
// y = a*a + a, so dy/da = 2a + 1 = 7 at a = 3.
func Example() {
	a := New(3)
	y := Add(Mul(a, a), a)
	y.Backward()
	fmt.Println(y.Data, a.Grad)
	// Output: 12 7
}

// One neuron: y = tanh(w1*x1 + w2*x2 + b). The backward pass must agree
// with the slow, obvious way of measuring a derivative: nudge the input a
// little and see how much the output moves.
func TestGradientMatchesFiniteDifference(t *testing.T) {
	f := func(w1, w2, b float64) *Value {
		x1, x2 := New(2), New(-1)
		W1, W2, B := New(w1), New(w2), New(b)
		y := Tanh(Add(Add(Mul(W1, x1), Mul(W2, x2)), B))
		y.Backward()
		return y
	}
	in := []float64{0.3, -0.7, 0.1}

	// Analytic gradients from Backward.
	x1, x2 := New(2), New(-1)
	W1, W2, B := New(in[0]), New(in[1]), New(in[2])
	y := Tanh(Add(Add(Mul(W1, x1), Mul(W2, x2)), B))
	y.Backward()
	got := []float64{W1.Grad, W2.Grad, B.Grad}

	const h = 1e-6
	for i := range in {
		up, down := append([]float64{}, in...), append([]float64{}, in...)
		up[i] += h
		down[i] -= h
		num := (f(up[0], up[1], up[2]).Data - f(down[0], down[1], down[2]).Data) / (2 * h)
		if math.Abs(num-got[i]) > 1e-6 {
			t.Errorf("param %d: backward %.9f, finite difference %.9f", i, got[i], num)
		}
	}
}

// Gradient descent on one parameter: minimise (w*2 - 6)^2. The answer is w = 3.
func TestGradientDescentFindsMinimum(t *testing.T) {
	w := New(0)
	for range 100 {
		w.Grad = 0
		d := Add(Mul(w, New(2)), New(-6))
		loss := Mul(d, d)
		loss.Backward()
		w.Data -= 0.05 * w.Grad
	}
	if math.Abs(w.Data-3) > 1e-6 {
		t.Fatalf("w = %v, want 3", w.Data)
	}
}
