package idempotency

import (
	"fmt"
	"math/rand/v2"
)

// Policy is where the idempotency key comes from.
type Policy int

const (
	// NoKey sends writes bare. Every attempt that gets past the front door
	// writes again.
	NoKey Policy = iota
	// KeyPerCall makes a fresh random key for each tool call and reuses it
	// for that call's own retries. This is what an HTTP SDK does when it
	// adds a key to make its retries safe. A second tool call for the same
	// payment, from the model, gets a new key and writes again.
	KeyPerCall
	// IntentKey derives the key from the Intent, so every attempt and every
	// tool call for the same payment carries the same key.
	IntentKey
)

func (p Policy) String() string { return [...]string{"no key", "key per call", "intent key"}[p] }

// Agent describes how the runtime and the model behave around one write.
type Agent struct {
	Attempts int     // attempts per tool call, for retryable errors (1 = no retries)
	Recall   float64 // chance the model calls the tool again after a call ends in error
	Recalls  int     // most extra calls the model makes after errors
	Repeat   float64 // chance the model calls again after a success (a duplicate call)
}

// Stats describe what happens to one intended payment.
type Stats struct {
	Commits float64 // expected number of ledger entries (1 is correct)
	Double  float64 // probability of two or more entries
	Silent  float64 // the agent ended on an error, yet money moved
	Lost    float64 // the agent ended on an error and nothing was written
}

func (s Stats) String() string {
	return fmt.Sprintf("entries %.4f  double %.4f  silent %.4f  lost %.4f", s.Commits, s.Double, s.Silent, s.Lost)
}

// Exact sums the probability of every path one payment can take. Paths
// that reach the same situation are merged, so the work stays small. No
// randomness is involved.
func Exact(f Faults, a Agent, p Policy) Stats {
	type state struct {
		commits       int
		stored        bool // the ledger already holds this call's key
		left, recalls int
		sawOK         bool // the model has its answer; this call is a duplicate
	}
	memo := map[state]Stats{}
	add := func(s, t Stats, w float64) Stats {
		return Stats{s.Commits + w*t.Commits, s.Double + w*t.Double, s.Silent + w*t.Silent, s.Lost + w*t.Lost}
	}
	end := func(commits int, ok bool) Stats {
		var s Stats
		s.Commits = float64(commits)
		if commits >= 2 {
			s.Double = 1
		}
		if !ok && commits >= 1 {
			s.Silent = 1
		}
		if !ok && commits == 0 {
			s.Lost = 1
		}
		return s
	}
	var attempt func(st state) Stats
	newCall := func(commits int, stored bool, recalls int, sawOK bool) Stats {
		if p == KeyPerCall {
			stored = false // a new tool call, a new random key
		}
		return attempt(state{commits, stored, a.Attempts, recalls, sawOK})
	}
	failed := func(st state) Stats {
		switch {
		case st.left > 1:
			st.left--
			return attempt(st)
		case st.sawOK:
			return end(st.commits, true)
		case st.recalls > 0:
			var s Stats
			s = add(s, newCall(st.commits, st.stored, st.recalls-1, false), a.Recall)
			return add(s, end(st.commits, false), 1-a.Recall)
		default:
			return end(st.commits, false)
		}
	}
	attempt = func(st state) Stats {
		if s, ok := memo[st]; ok {
			return s
		}
		var s Stats
		s = add(s, failed(st), f.Reject)
		after := st
		if p == NoKey || !st.stored {
			after.commits++
			after.stored = p != NoKey
		}
		s = add(s, failed(after), (1-f.Reject)*f.Timeout)
		ok := (1 - f.Reject) * (1 - f.Timeout)
		if st.sawOK || a.Repeat == 0 {
			s = add(s, end(after.commits, true), ok)
		} else {
			s = add(s, newCall(after.commits, after.stored, 0, true), ok*a.Repeat)
			s = add(s, end(after.commits, true), ok*(1-a.Repeat))
		}
		memo[st] = s
		return s
	}
	return newCall(0, false, a.Recalls, false)
}

// Simulate sends n payments through a Ledger with real retries and real
// randomness and reports the same quantities as Exact, measured.
func Simulate(n int, f Faults, a Agent, p Policy, seed uint64) Stats {
	rng := rand.New(rand.NewPCG(seed, 0x9e3779b97f4a7c15))
	l := NewLedger(f, rng)
	var s Stats
	for i := range n {
		in := Intent{Tool: "apply_payment", Account: "DE89370400440532013000", EntryRef: fmt.Sprintf("ENTRY-%06d", i),
			InvoiceID: fmt.Sprintf("INV-%06d", i), AmountMinor: 10000, Currency: "EUR"}
		call := func() error {
			key := ""
			switch p {
			case KeyPerCall:
				key = fmt.Sprintf("rnd_%016x", rng.Uint64())
			case IntentKey:
				key = in.Key()
			}
			var err error
			for range a.Attempts {
				if _, err = l.Apply(in, key); err == nil || !Retryable(err) {
					break
				}
			}
			return err
		}
		err := call()
		for r := 0; err != nil && r < a.Recalls && rng.Float64() < a.Recall; r++ {
			err = call()
		}
		if err == nil && rng.Float64() < a.Repeat {
			call() // the model already has its answer; this is the duplicate
		}
		c := l.Commits[in]
		s.Commits += float64(c)
		if c >= 2 {
			s.Double++
		}
		if err != nil && c >= 1 {
			s.Silent++
		}
		if err != nil && c == 0 {
			s.Lost++
		}
	}
	m := float64(n)
	return Stats{s.Commits / m, s.Double / m, s.Silent / m, s.Lost / m}
}
