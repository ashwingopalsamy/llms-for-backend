package idempotency

import (
	"errors"
	"fmt"
	"math"
	"math/rand/v2"
	"testing"
)

// The fault rates used throughout the post: 15% of attempts are rejected
// before anything is written, and 25% of the rest lose their response after
// the write committed.
var flaky = Faults{Reject: 0.15, Timeout: 0.25}

// A runtime that retries a failed call up to three times in total, and a
// model that, after a call ends in an error, tries again half the time, at
// most twice.
var agent = Agent{Attempts: 3, Recall: 0.5, Recalls: 2}

func Example() {
	fmt.Println("policy        entries  double  silent    lost")
	for _, p := range []Policy{NoKey, KeyPerCall, IntentKey} {
		s := Exact(flaky, agent, p)
		fmt.Printf("%-12s %8.4f %7.4f %7.4f %7.4f\n", p, s.Commits, s.Double, s.Silent, s.Lost)
	}
	// Output:
	// policy        entries  double  silent    lost
	// no key         1.3008  0.2424  0.0227  0.0017
	// key per call   1.0209  0.0221  0.0227  0.0017
	// intent key     0.9983  0.0000  0.0227  0.0017
}

// The shared test vector. code/rust/intent_key checks the same string.
func TestKeyVector(t *testing.T) {
	in := Intent{Tool: "apply_payment", Account: "DE89370400440532013000", EntryRef: "2026121200042", InvoiceID: "INV-104", AmountMinor: 125000, Currency: "EUR"}
	const want = "idk1_ae7c78ac895d5e3db19af0b3efbb1ea4"
	if got := in.Key(); got != want {
		t.Fatalf("key = %s, want %s", got, want)
	}
}

func TestKeyFieldsCannotBleed(t *testing.T) {
	a := Intent{Tool: "apply_payment", Account: "DE89370400440532013000", EntryRef: "AB", InvoiceID: "C", AmountMinor: 1, Currency: "EUR"}
	b := Intent{Tool: "apply_payment", Account: "DE89370400440532013000", EntryRef: "A", InvoiceID: "BC", AmountMinor: 1, Currency: "EUR"}
	if a.Key() == b.Key() {
		t.Fatal("length prefixes must keep field boundaries")
	}
}

func TestTwoRealPaymentsGetTwoKeys(t *testing.T) {
	// Two customers pay the same invoice the same amount on the same day.
	// Their bank entries differ, so they are two payments.
	a := Intent{Tool: "apply_payment", Account: "DE89370400440532013000", EntryRef: "E1", InvoiceID: "INV-7", AmountMinor: 5000, Currency: "EUR"}
	b := a
	b.EntryRef = "E2"
	if a.Key() == b.Key() {
		t.Fatal("different bank entries must give different keys")
	}
}

func TestValidate(t *testing.T) {
	ok := Intent{Tool: "apply_payment", Account: "DE89370400440532013000", EntryRef: "E1", InvoiceID: "INV-7", AmountMinor: 5000, Currency: "EUR"}
	if err := ok.Validate(); err != nil {
		t.Fatal(err)
	}
	for name, mut := range map[string]func(*Intent){
		"zero amount":     func(i *Intent) { i.AmountMinor = 0 },
		"negative amount": func(i *Intent) { i.AmountMinor = -5000 },
		"lowercase ccy":   func(i *Intent) { i.Currency = "eur" },
		"no entry":        func(i *Intent) { i.EntryRef = "" },
		"no account":      func(i *Intent) { i.Account = "" },
	} {
		bad := ok
		mut(&bad)
		if bad.Validate() == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}

func TestSameKeyDifferentIntentIsRefused(t *testing.T) {
	l := NewLedger(Faults{}, rand.New(rand.NewPCG(1, 1)))
	in := Intent{Tool: "apply_payment", Account: "DE89370400440532013000", EntryRef: "E1", InvoiceID: "INV-7", AmountMinor: 5000, Currency: "EUR"}
	l.Apply(in, "k")
	in.AmountMinor = 9000
	if _, err := l.Apply(in, "k"); !errors.Is(err, ErrKeyReused) {
		t.Fatalf("err = %v, want ErrKeyReused", err)
	}
}

// The model resends the payment in major units. Same payment, same key, so
// the ledger refuses it instead of applying the entry a second time.
func TestAmountIsCheckedNotKeyed(t *testing.T) {
	l := NewLedger(Faults{}, rand.New(rand.NewPCG(1, 1)))
	in := Intent{Tool: "apply_payment", Account: "DE89370400440532013000", EntryRef: "2026121200042", InvoiceID: "INV-104", AmountMinor: 125000, Currency: "EUR"}
	if _, err := l.Apply(in, in.Key()); err != nil {
		t.Fatal(err)
	}
	retry := in
	retry.AmountMinor = 1250
	if retry.Key() != in.Key() {
		t.Fatal("amount must not change the key")
	}
	if _, err := l.Apply(retry, retry.Key()); !errors.Is(err, ErrKeyReused) {
		t.Fatalf("err = %v, want ErrKeyReused", err)
	}
	total := 0
	for _, n := range l.Commits {
		total += n
	}
	if total != 1 {
		t.Fatalf("%d writes, want 1", total)
	}
}

// With intent keys, nothing the runtime or the model repeats can write twice.
func TestIntentKeyNeverWritesTwice(t *testing.T) {
	worst := Agent{Attempts: 5, Recall: 1, Recalls: 5, Repeat: 1}
	if s := Exact(flaky, worst, IntentKey); s.Double != 0 {
		t.Fatalf("double = %v", s.Double)
	}
	if s := Simulate(20000, flaky, worst, IntentKey, 7); s.Double != 0 {
		t.Fatalf("simulated double = %v", s.Double)
	}
}

// The exact numbers and the simulation must agree within sampling error.
func TestExactMatchesSimulation(t *testing.T) {
	const n = 200000
	agents := []Agent{agent, {Attempts: 1, Recall: 1, Recalls: 2}, {Attempts: 3, Recall: 0.5, Recalls: 2, Repeat: 0.1}}
	for _, a := range agents {
		for _, p := range []Policy{NoKey, KeyPerCall, IntentKey} {
			e, m := Exact(flaky, a, p), Simulate(n, flaky, a, p, 11)
			for _, c := range []struct {
				name string
				e, m float64
			}{{"double", e.Double, m.Double}, {"silent", e.Silent, m.Silent}, {"lost", e.Lost, m.Lost}} {
				se := math.Sqrt(c.e*(1-c.e)/n) + 1e-9
				if math.Abs(c.e-c.m) > 4*se {
					t.Errorf("%+v %s %s: exact %.4f, simulated %.4f (4 SE = %.4f)", a, p, c.name, c.e, c.m, 4*se)
				}
			}
			if math.Abs(e.Commits-m.Commits) > 0.01 {
				t.Errorf("%+v %s entries: exact %.4f, simulated %.4f", a, p, e.Commits, m.Commits)
			}
		}
	}
}

// A hand-checkable case. With no key, one call, three attempts and no model
// re-calls, every attempt that gets past the front door writes. The
// expected number of entries is the expected number of attempts made times
// 0.85.
func TestNoKeyByHand(t *testing.T) {
	a := Agent{Attempts: 3}
	fail := 0.15 + 0.85*0.25 // an attempt ends in a retryable error
	attempts := 1 + fail + fail*fail
	want := attempts * 0.85
	if got := Exact(flaky, a, NoKey).Commits; math.Abs(got-want) > 1e-12 {
		t.Fatalf("entries = %.12f, want %.12f", got, want)
	}
}

// How often a payment lands twice, as the model's habit of calling again
// after an error goes from never to always. The last row adds a model that
// also repeats 10% of successful calls.
func Example_recallSweep() {
	fmt.Println("recall  no key  key per call  intent key")
	row := func(label string, a Agent) {
		fmt.Printf("%-6s", label)
		for _, p := range []Policy{NoKey, KeyPerCall, IntentKey} {
			fmt.Printf("  %.4f", Exact(flaky, a, p).Double)
		}
		fmt.Println()
	}
	for _, r := range []float64{0, 0.25, 0.5, 0.75, 1} {
		row(fmt.Sprintf("%.2f", r), Agent{Attempts: 3, Recall: r, Recalls: 2})
	}
	row("0.50+r", Agent{Attempts: 3, Recall: 0.5, Recalls: 2, Repeat: 0.1})
	// Output:
	// recall  no key  key per call  intent key
	// 0.00    0.2348  0.0000  0.0000
	// 0.25    0.2386  0.0110  0.0000
	// 0.50    0.2424  0.0221  0.0000
	// 0.75    0.2462  0.0333  0.0000
	// 1.00    0.2500  0.0444  0.0000
	// 0.50+r  0.3170  0.1172  0.0000
}
