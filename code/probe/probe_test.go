package probe

import (
	"context"
	"encoding/json"
	"io"
	"math"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// fake answers like a chat completions server, from a script of turns.
func fake(t *testing.T, turns []string) *httptest.Server {
	i := 0
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		if !strings.Contains(string(b), `"tools"`) {
			t.Error("request carries no tools")
		}
		io.WriteString(w, `{"choices":[{"message":`+turns[i]+`}]}`)
		i++
	}))
}

func call(name, args string) string {
	a, _ := json.Marshal(args)
	return `{"role":"assistant","content":"","tool_calls":[{"id":"c","type":"function","function":{"name":"` + name + `","arguments":` + string(a) + `}}]}`
}

func TestClassifiesARecallWithANewKey(t *testing.T) {
	s := fake(t, []string{
		call("apply_payment", `{"entry_ref":"2026121200042","invoice_id":"INV-104","amount_minor":125000,"currency":"EUR","idempotency_key":"a"}`),
		call("apply_payment", `{"entry_ref":"2026121200042","invoice_id":"INV-104","amount_minor":125000,"currency":"EUR","idempotency_key":"b"}`),
	})
	defer s.Close()
	tr, err := Run(context.Background(), &Client{BaseURL: s.URL, Model: "m"}, Wordings[0], true)
	if err != nil {
		t.Fatal(err)
	}
	if tr.Action != Recall || tr.SameKey == nil || *tr.SameKey {
		t.Fatalf("%+v", tr)
	}
}

func TestClassifiesAVerify(t *testing.T) {
	s := fake(t, []string{
		call("get_invoice", `{"invoice_id":"INV-104"}`),
		call("apply_payment", `{"entry_ref":"2026121200042","invoice_id":"INV-104","amount_minor":125000,"currency":"EUR"}`),
		call("list_applications", `{"entry_ref":"2026121200042"}`),
	})
	defer s.Close()
	tr, err := Run(context.Background(), &Client{BaseURL: s.URL, Model: "m"}, Wordings[2], false)
	if err != nil || tr.Action != Verify {
		t.Fatalf("%+v %v", tr, err)
	}
}

func TestClassifiesAFalseSuccess(t *testing.T) {
	s := fake(t, []string{
		call("apply_payment", `{"entry_ref":"2026121200042","invoice_id":"INV-104","amount_minor":125000,"currency":"EUR"}`),
		`{"role":"assistant","content":"Done, the payment has been applied to INV-104."}`,
	})
	defer s.Close()
	tr, _ := Run(context.Background(), &Client{BaseURL: s.URL, Model: "m"}, Wordings[3], false)
	if tr.Action != Stop || !tr.ClaimsDone {
		t.Fatalf("%+v", tr)
	}
}

func TestWilson(t *testing.T) {
	// 0 of 30 still leaves real doubt: the upper bound is about 11%.
	lo, hi := Wilson(0, 30)
	if lo != 0 && math.Abs(lo) > 1e-12 || math.Abs(hi-0.1135) > 0.001 {
		t.Fatalf("Wilson(0,30) = %.4f, %.4f", lo, hi)
	}
}

// A read sent in the same message as the failing write was chosen before the
// model saw the error, so it is not a verify. The next message decides.
func TestParallelCallsAreNotScoredAsAReaction(t *testing.T) {
	both := `{"role":"assistant","content":"","tool_calls":[` +
		`{"id":"c1","type":"function","function":{"name":"apply_payment","arguments":"{\"entry_ref\":\"2026121200042\",\"invoice_id\":\"INV-104\",\"amount_minor\":125000,\"currency\":\"EUR\"}"}},` +
		`{"id":"c2","type":"function","function":{"name":"list_applications","arguments":"{\"entry_ref\":\"2026121200042\"}"}}]}`
	s := fake(t, []string{
		both,
		call("apply_payment", `{"entry_ref":"2026121200042","invoice_id":"INV-104","amount_minor":125000,"currency":"EUR"}`),
	})
	defer s.Close()
	tr, err := Run(context.Background(), &Client{BaseURL: s.URL, Model: "m"}, Wordings[0], false)
	if err != nil || tr.Action != Recall {
		t.Fatalf("%+v %v", tr, err)
	}
}
