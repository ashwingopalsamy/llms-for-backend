package toolcall

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"testing"
)

func TestExtractCalls(t *testing.T) {
	out := `Let me look that up.
<tool_call>{"id":"c1","name":"get_invoice","input":{"invoice_id":"INV-104"}}</tool_call>`
	text, calls, err := ExtractCalls(out)
	if err != nil {
		t.Fatal(err)
	}
	if text != "Let me look that up." || len(calls) != 1 || calls[0].Name != "get_invoice" {
		t.Fatalf("got %q %+v", text, calls)
	}
	if _, _, err := ExtractCalls(`<tool_call>{"name": "get_invoice", </tool_call>`); err == nil {
		t.Fatal("malformed JSON must be an error, not a guess")
	}
}

// ledger is a toy receivables system: open amount per invoice, in minor units.
type ledger struct{ open map[string]int64 }

func (l *ledger) tools() []Tool {
	return []Tool{
		{
			Name:        "get_invoice",
			Description: "Look up an invoice's open amount in minor units.",
			Required:    []string{"invoice_id"},
			Run: func(_ context.Context, in json.RawMessage) (string, error) {
				var a struct {
					InvoiceID string `json:"invoice_id"`
				}
				json.Unmarshal(in, &a)
				open, ok := l.open[a.InvoiceID]
				if !ok {
					return "", fmt.Errorf("no invoice %s", a.InvoiceID)
				}
				return fmt.Sprintf(`{"invoice_id":%q,"open_minor":%d}`, a.InvoiceID, open), nil
			},
		},
		{
			Name:        "apply_payment",
			Description: "Apply cash to an invoice.",
			Required:    []string{"invoice_id", "amount_minor"},
			Run: func(_ context.Context, in json.RawMessage) (string, error) {
				var a struct {
					InvoiceID   string `json:"invoice_id"`
					AmountMinor int64  `json:"amount_minor"`
				}
				// The arguments came from a model: decode strictly.
				// "125000" as a string, 1250.00 as a float, an
				// unknown field or a second JSON value after the
				// first is an error the model gets to see.
				dec := json.NewDecoder(bytes.NewReader(in))
				dec.DisallowUnknownFields()
				if err := dec.Decode(&a); err != nil {
					return "", fmt.Errorf("bad arguments: %v", err)
				}
				if _, err := dec.Token(); err != io.EOF {
					return "", fmt.Errorf("bad arguments: trailing data")
				}
				open, ok := l.open[a.InvoiceID]
				switch {
				case !ok:
					return "", fmt.Errorf("unknown invoice %q", a.InvoiceID)
				case a.AmountMinor <= 0:
					return "", fmt.Errorf("amount_minor must be positive")
				}
				if a.AmountMinor > open {
					return "", fmt.Errorf("amount exceeds open balance")
				}
				l.open[a.InvoiceID] -= a.AmountMinor
				return fmt.Sprintf(`{"ok":true,"open_minor":%d}`, l.open[a.InvoiceID]), nil
			},
		},
	}
}

// script replays canned assistant turns: a stand-in for a real model that
// costs nothing and always does the same thing.
type script []string

func (s script) Next(_ context.Context, _ []Tool, history []Message) (Message, error) {
	turn := 0
	for _, m := range history {
		if m.Role == Assistant {
			turn++
		}
	}
	text, calls, err := ExtractCalls(s[turn])
	return Message{Role: Assistant, Text: text, Calls: calls}, err
}

func Example() {
	l := &ledger{open: map[string]int64{"INV-104": 125000}}
	model := script{
		`<tool_call>{"id":"c1","name":"get_invoice","input":{"invoice_id":"INV-104"}}</tool_call>`,
		`<tool_call>{"id":"c2","name":"apply_payment","input":{"invoice_id":"INV-104","amount_minor":125000}}</tool_call>`,
		`Applied 1,250.00 to INV-104. It is now fully paid.`,
	}
	answer, history, err := Run(context.Background(), model, l.tools(), "Apply the 1,250.00 EUR credit to INV-104.", 5)
	if err != nil {
		panic(err)
	}
	for _, m := range history {
		for _, c := range m.Calls {
			fmt.Printf("model asks: %s %s\n", c.Name, c.Input)
		}
		for _, r := range m.Results {
			fmt.Printf("runtime returns: %s\n", r.Content)
		}
	}
	fmt.Println("answer:", answer)
	// Output:
	// model asks: get_invoice {"invoice_id":"INV-104"}
	// runtime returns: {"invoice_id":"INV-104","open_minor":125000}
	// model asks: apply_payment {"invoice_id":"INV-104","amount_minor":125000}
	// runtime returns: {"ok":true,"open_minor":0}
	// answer: Applied 1,250.00 to INV-104. It is now fully paid.
}

// A bad call comes back as an error result, and the model gets another turn.
func TestErrorsGoBackToTheModel(t *testing.T) {
	l := &ledger{open: map[string]int64{"INV-104": 5000}}
	model := script{
		`<tool_call>{"id":"c1","name":"apply_payment","input":{"invoice_id":"INV-104"}}</tool_call>`,
		`<tool_call>{"id":"c2","name":"apply_payment","input":{"invoice_id":"INV-104","amount_minor":5000}}</tool_call>`,
		`Done.`,
	}
	_, history, err := Run(context.Background(), model, l.tools(), "pay it", 5)
	if err != nil {
		t.Fatal(err)
	}
	first := history[2].Results[0]
	if !first.IsError || !strings.Contains(first.Content, "amount_minor") {
		t.Fatalf("first result = %+v, want a missing-argument error", first)
	}
	if l.open["INV-104"] != 0 {
		t.Fatalf("open = %d, want 0 after the corrected call", l.open["INV-104"])
	}
}

func TestTurnBudget(t *testing.T) {
	l := &ledger{open: map[string]int64{"INV-1": 1}}
	loop := `<tool_call>{"id":"c","name":"get_invoice","input":{"invoice_id":"INV-1"}}</tool_call>`
	_, _, err := Run(context.Background(), script{loop, loop, loop}, l.tools(), "?", 3)
	if err != ErrTurnBudget {
		t.Fatalf("err = %v, want ErrTurnBudget", err)
	}
}

// Arguments a model can plausibly produce, each of which must be refused
// before it touches the ledger.
func TestApplyPaymentRejectsBadArguments(t *testing.T) {
	for _, in := range []string{
		`{"invoice_id":"INV-104","amount_minor":"125000"}`,
		`{"invoice_id":"INV-104","amount_minor":1250.00}`,
		`{"invoice_id":"INV-104","amount_minor":-5000}`,
		`{"invoice_id":"INV-104","amount_minor":0}`,
		`{"invoice_id":"INV-999","amount_minor":100}`,
		`{"invoice_id":"INV-104","amount_minor":100,"force":true}`,
		`{"invoice_id":"INV-104","amount_minor":100}{"invoice_id":"INV-104","amount_minor":100}`,
	} {
		l := &ledger{open: map[string]int64{"INV-104": 125000}}
		var apply Tool
		for _, tl := range l.tools() {
			if tl.Name == "apply_payment" {
				apply = tl
			}
		}
		if _, err := apply.Run(context.Background(), json.RawMessage(in)); err == nil {
			t.Errorf("%s: accepted", in)
		}
		if l.open["INV-104"] != 125000 {
			t.Errorf("%s: balance changed to %d", in, l.open["INV-104"])
		}
	}
}
