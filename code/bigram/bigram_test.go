package bigram

import (
	"fmt"
	"math"
	"math/rand/v2"
	"testing"
)

// Sonnet 18, public domain.
const corpus = `shall i compare thee to a summer's day?
thou art more lovely and more temperate:
rough winds do shake the darling buds of may,
and summer's lease hath all too short a date;
sometime too hot the eye of heaven shines,
and often is his gold complexion dimm'd;
and every fair from fair sometime declines,
by chance or nature's changing course untrimm'd;
but thy eternal summer shall not fade,
nor lose possession of that fair thou ow'st;
nor shall death brag thou wander'st in his shade,
when in eternal lines to time thou grow'st:
so long as men can breathe or eyes can see,
so long lives this, and this gives life to thee.
`

func TestTrainingApproachesCountOptimum(t *testing.T) {
	v := NewVocab(corpus)
	ids := v.Encode(corpus)
	m := New(v.Size())

	start := m.Loss(ids)
	if math.Abs(start-math.Log(float64(v.Size()))) > 1e-9 {
		t.Fatalf("untrained loss %.4f, want ln(%d) = %.4f", start, v.Size(), math.Log(float64(v.Size())))
	}
	for range 3000 {
		m.Step(ids, 20)
	}
	got, best := m.Loss(ids), CountLoss(ids, v.Size())
	if got-best > 0.05 {
		t.Fatalf("trained loss %.4f, count optimum %.4f", got, best)
	}
}

func Example_training() {
	v := NewVocab(corpus)
	ids := v.Encode(corpus)
	m := New(v.Size())
	for step := range 3001 {
		loss := m.Step(ids, 20)
		if step == 0 || step == 10 || step == 100 || step == 3000 {
			fmt.Printf("step %4d  loss %.3f\n", step, loss)
		}
	}
	fmt.Printf("vocab %d, uniform guess ln(V) = %.3f, best bigram = %.3f\n",
		v.Size(), math.Log(float64(v.Size())), CountLoss(ids, v.Size()))
	// Output:
	// step    0  loss 3.434
	// step   10  loss 2.604
	// step  100  loss 2.053
	// step 3000  loss 1.965
	// vocab 31, uniform guess ln(V) = 3.434, best bigram = 1.963
}

func Example_generate() {
	v := NewVocab(corpus)
	ids := v.Encode(corpus)
	m := New(v.Size())
	for range 3000 {
		m.Step(ids, 20)
	}
	rng := rand.New(rand.NewPCG(1, 2))
	fmt.Println(v.Decode(m.Generate(v.Encode("t")[0], 80, 1.0, rng)))
	// Output: theeathompeno sisorthire'sese o te ative thaloolleer in towisthoss ngr's owhyes,
}
