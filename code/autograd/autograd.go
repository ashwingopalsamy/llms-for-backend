// Package autograd is the smallest useful reverse-mode autodiff engine:
// every arithmetic step records its inputs and how to push a gradient back
// to them. Backward walks that record in reverse and applies the chain rule.
package autograd

import "math"

// Value is one number in a computation. Grad holds dL/dData once Backward
// has run on the final result L.
type Value struct {
	Data, Grad float64
	parents    []*Value
	backward   func()
}

// New returns a leaf: an input or a parameter.
func New(x float64) *Value { return &Value{Data: x} }

// Add returns a + b. Both local derivatives are 1.
func Add(a, b *Value) *Value {
	out := &Value{Data: a.Data + b.Data, parents: []*Value{a, b}}
	out.backward = func() {
		a.Grad += out.Grad
		b.Grad += out.Grad
	}
	return out
}

// Mul returns a * b. d(ab)/da = b and d(ab)/db = a.
func Mul(a, b *Value) *Value {
	out := &Value{Data: a.Data * b.Data, parents: []*Value{a, b}}
	out.backward = func() {
		a.Grad += b.Data * out.Grad
		b.Grad += a.Data * out.Grad
	}
	return out
}

// Tanh returns tanh(a). d(tanh a)/da = 1 - tanh(a)^2.
func Tanh(a *Value) *Value {
	t := math.Tanh(a.Data)
	out := &Value{Data: t, parents: []*Value{a}}
	out.backward = func() { a.Grad += (1 - t*t) * out.Grad }
	return out
}

// Backward fills Grad for every Value that v depends on.
func (v *Value) Backward() {
	var order []*Value
	seen := map[*Value]bool{}
	var visit func(*Value)
	visit = func(n *Value) {
		if seen[n] {
			return
		}
		seen[n] = true
		for _, p := range n.parents {
			visit(p)
		}
		order = append(order, n) // n comes after everything it depends on
	}
	visit(v)

	v.Grad = 1
	for i := len(order) - 1; i >= 0; i-- {
		if order[i].backward != nil {
			order[i].backward()
		}
	}
}
