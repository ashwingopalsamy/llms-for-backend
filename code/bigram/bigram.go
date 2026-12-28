// Package bigram is the smallest language model that is still a language
// model: it predicts the next character from the current one. It is trained
// the same way a GPT is trained, by gradient descent on cross-entropy loss.
// The only difference is how much context it gets to look at.
package bigram

import (
	"math"
	"math/rand/v2"
	"slices"
)

// Vocab maps characters to token ids and back.
type Vocab struct {
	itos []rune
	stoi map[rune]int
}

// NewVocab builds a vocabulary from every distinct character in text.
func NewVocab(text string) *Vocab {
	set := map[rune]bool{}
	for _, r := range text {
		set[r] = true
	}
	v := &Vocab{stoi: map[rune]int{}}
	for r := range set {
		v.itos = append(v.itos, r)
	}
	slices.Sort(v.itos)
	for i, r := range v.itos {
		v.stoi[r] = i
	}
	return v
}

func (v *Vocab) Size() int { return len(v.itos) }

func (v *Vocab) Encode(s string) []int {
	out := make([]int, 0, len(s))
	for _, r := range s {
		out = append(out, v.stoi[r])
	}
	return out
}

func (v *Vocab) Decode(ids []int) string {
	out := make([]rune, len(ids))
	for i, id := range ids {
		out[i] = v.itos[id]
	}
	return string(out)
}

// Model holds one row of scores (logits) per current token: W[a][b] is how
// strongly the model believes b follows a. Softmax turns a row into
// probabilities.
type Model struct {
	V int
	W []float64 // V*V, row-major
}

func New(vocab int) *Model { return &Model{V: vocab, W: make([]float64, vocab*vocab)} }

// Softmax turns scores into probabilities that are positive and sum to 1.
// Subtracting the max first changes nothing mathematically and keeps exp
// from overflowing.
func Softmax(logits []float64) []float64 {
	m := slices.Max(logits)
	p := make([]float64, len(logits))
	var sum float64
	for i, z := range logits {
		p[i] = math.Exp(z - m)
		sum += p[i]
	}
	for i := range p {
		p[i] /= sum
	}
	return p
}

// Loss is the average cross-entropy: the mean of -ln P(actual next token).
// A model that guesses uniformly over V tokens scores ln V.
func (m *Model) Loss(ids []int) float64 {
	var loss float64
	for i := 0; i+1 < len(ids); i++ {
		p := Softmax(m.W[ids[i]*m.V : (ids[i]+1)*m.V])
		loss -= math.Log(p[ids[i+1]])
	}
	return loss / float64(len(ids)-1)
}

// Step does one pass of gradient descent over ids and returns the loss
// before the update. For softmax followed by cross-entropy the gradient with
// respect to the logits is simply p - onehot(target): push the right answer
// up by (1-p) and every wrong answer down by its own probability.
func (m *Model) Step(ids []int, lr float64) float64 {
	grad := make([]float64, len(m.W))
	var loss float64
	n := float64(len(ids) - 1)
	for i := 0; i+1 < len(ids); i++ {
		a, b := ids[i], ids[i+1]
		row := m.W[a*m.V : (a+1)*m.V]
		p := Softmax(row)
		loss -= math.Log(p[b])
		for j := range p {
			g := p[j]
			if j == b {
				g -= 1
			}
			grad[a*m.V+j] += g / n
		}
	}
	for i := range m.W {
		m.W[i] -= lr * grad[i]
	}
	return loss / n
}

// CountLoss is the best loss any bigram model can reach on ids: use the
// observed frequencies directly as probabilities. Training should approach
// it from above.
func CountLoss(ids []int, vocab int) float64 {
	counts := make([]float64, vocab*vocab)
	rowTotal := make([]float64, vocab)
	for i := 0; i+1 < len(ids); i++ {
		counts[ids[i]*vocab+ids[i+1]]++
		rowTotal[ids[i]]++
	}
	var loss float64
	for i := 0; i+1 < len(ids); i++ {
		loss -= math.Log(counts[ids[i]*vocab+ids[i+1]] / rowTotal[ids[i]])
	}
	return loss / float64(len(ids)-1)
}

// Generate samples n tokens after start. Temperature divides the logits
// before softmax: below 1 the model plays safe, above 1 it takes chances.
func (m *Model) Generate(start, n int, temperature float64, rng *rand.Rand) []int {
	out := []int{start}
	cur := start
	for range n {
		row := slices.Clone(m.W[cur*m.V : (cur+1)*m.V])
		for i := range row {
			row[i] /= temperature
		}
		p := Softmax(row)
		r, acc := rng.Float64(), 0.0
		next := len(p) - 1
		for i, pi := range p {
			acc += pi
			if r < acc {
				next = i
				break
			}
		}
		out = append(out, next)
		cur = next
	}
	return out
}
