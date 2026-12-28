package idempotency

import (
	"errors"
	"fmt"
	"math/rand/v2"
)

// Errors a caller can see. Unavailable and Timeout are both retryable, and
// that is the hazard: Timeout can arrive after the write committed.
var (
	ErrUnavailable = errors.New("UNAVAILABLE")      // rejected before commit
	ErrTimeout     = errors.New("UPSTREAM_TIMEOUT") // outcome unknown to the caller
	ErrKeyReused   = errors.New("IDEMPOTENCY_KEY_REUSED")
)

// Retryable reports whether an error is worth another attempt.
func Retryable(err error) bool { return errors.Is(err, ErrUnavailable) || errors.Is(err, ErrTimeout) }

// Faults are per-attempt probabilities. A replayed request is an attempt
// like any other: it can be rejected or lose its response too.
type Faults struct {
	Reject  float64 // nothing written, caller gets ErrUnavailable
	Timeout float64 // the request was processed, caller gets ErrTimeout
}

// Ledger is a receivables store with an idempotency table. The table maps a
// key to the request it first saw; a key reused with a different request is
// refused (draft-ietf-httpapi-idempotency-key-header-09, section 2.7: 422).
// A real one also keeps the table in the same database transaction as the
// write, answers 409 to a second request whose key is still in flight, and
// expires keys after a retention period. Because keys expire, it also needs
// a permanent UNIQUE(account, entry_ref, invoice_id) on applications. This
// one runs requests one at a time, so the in-flight case cannot happen here.
type Ledger struct {
	f       Faults
	rng     *rand.Rand
	Commits map[Intent]int
	seen    map[string]Intent
}

func NewLedger(f Faults, rng *rand.Rand) *Ledger {
	return &Ledger{f: f, rng: rng, Commits: map[Intent]int{}, seen: map[string]Intent{}}
}

// Apply performs in, or replays it when key was seen with the same intent.
func (l *Ledger) Apply(in Intent, key string) (string, error) {
	if err := in.Validate(); err != nil {
		return "", err
	}
	if l.rng.Float64() < l.f.Reject {
		return "", ErrUnavailable
	}
	prev, replay := l.seen[key]
	switch {
	case key == "" || !replay:
		l.Commits[in]++
		if key != "" {
			l.seen[key] = in
		}
	case prev != in:
		return "", ErrKeyReused
	}
	if l.rng.Float64() < l.f.Timeout {
		return "", ErrTimeout
	}
	return fmt.Sprintf("applied %d %s from %s/%s to %s", in.AmountMinor, in.Currency, in.Account, in.EntryRef, in.InvoiceID), nil
}
