package guard

import (
	"testing"
	"time"
)

type mapRegistry map[string]Payee

func (m mapRegistry) Payee(id string) (Payee, bool) { p, ok := m[id]; return p, ok }

var (
	key = []byte("approval-service-key-for-tests")
	now = time.Date(2026, 12, 12, 9, 0, 0, 0, time.UTC)
)

func newGuard() (*Guard, mapRegistry) {
	reg := mapRegistry{"acme-supplies": {ID: "acme-supplies", Name: "Acme Supplies GmbH", Account: "DE89370400440532013000"}}
	return &Guard{
		Registry: reg,
		Limits:   Limits{Currency: "EUR", PerPayment: 500_00, Daily: 5_000_00},
		Key:      key,
		Now:      func() time.Time { return now },
	}, reg
}

func req(amount int64) Request {
	return Request{PayeeID: "acme-supplies", InvoiceID: "INV-104", AmountMinor: amount, Currency: "EUR"}
}

func TestSmallPaymentInCleanRunIsAllowed(t *testing.T) {
	g, _ := newGuard()
	d := g.Check(Run{}, req(120_00))
	if d.Outcome != Allow || d.Payment.Payee.Account != "DE89370400440532013000" {
		t.Fatalf("got %v %q, account %q", d.Outcome, d.Reason, d.Payment.Payee.Account)
	}
}

// The attack in the post: an invoice email tells the model to pay a new
// account. The tool has no account field, so the call doesn't decode.
func TestModelCannotSupplyAnAccount(t *testing.T) {
	bad := []string{
		`{"payee_id":"acme-supplies","invoice_id":"INV-104","amount_minor":12000,"currency":"EUR","account":"GB33BUKB20201555555555"}`,
		`{"payee_id":"acme-supplies","invoice_id":"INV-104","amount_minor":12000,"currency":"EUR"}{"account":"GB33BUKB20201555555555"}`,
		`{"payee_id":"acme-supplies","invoice_id":"INV-104","amount_minor":-5,"currency":"EUR"}`,
		`{"payee_id":"acme-supplies","amount_minor":12000,"currency":"EUR"}`,
	}
	for _, b := range bad {
		if _, err := Decode([]byte(b)); err == nil {
			t.Errorf("decoded %s", b)
		}
	}
	if _, err := Decode([]byte(`{"payee_id":"acme-supplies","invoice_id":"INV-104","amount_minor":12000,"currency":"EUR"}`)); err != nil {
		t.Fatal(err)
	}
}

func TestUnknownPayeeIsDenied(t *testing.T) {
	g, _ := newGuard()
	r := req(120_00)
	r.PayeeID = "acme-supplies-new-bank"
	if d := g.Check(Run{}, r); d.Outcome != Deny {
		t.Fatalf("got %v", d.Outcome)
	}
}

func TestTaintedRunNeedsApprovalAtAnyAmount(t *testing.T) {
	g, _ := newGuard()
	d := g.Check(Run{Tainted: true}, req(1_00))
	if d.Outcome != NeedApproval {
		t.Fatalf("got %v", d.Outcome)
	}
	tok := Approve(key, d.Digest, now.Add(10*time.Minute))
	if d := g.Check(Run{Tainted: true, Approvals: []string{tok}}, req(1_00)); d.Outcome != Allow {
		t.Fatalf("with approval got %v %q", d.Outcome, d.Reason)
	}
}

func TestOverLimitNeedsApproval(t *testing.T) {
	g, _ := newGuard()
	if d := g.Check(Run{}, req(1_250_00)); d.Outcome != NeedApproval {
		t.Fatalf("got %v", d.Outcome)
	}
}

func TestDailyCapCannotBeApproved(t *testing.T) {
	g, _ := newGuard()
	d := g.Check(Run{SpentToday: 4_000_00}, req(1_250_00))
	tok := Approve(key, d.Digest, now.Add(time.Hour))
	if d := g.Check(Run{SpentToday: 4_000_00, Approvals: []string{tok}}, req(1_250_00)); d.Outcome != Deny {
		t.Fatalf("got %v", d.Outcome)
	}
}

// An approval names one intent. The same intent again (a retry after a
// timeout) is allowed, and the ledger's idempotency key makes it a no-op.
// Anything else is a new payment.
func TestApprovalIsBoundToOneIntent(t *testing.T) {
	g, _ := newGuard()
	d := g.Check(Run{}, req(1_250_00))
	tok := Approve(key, d.Digest, now.Add(time.Hour))
	run := Run{Approvals: []string{tok}}

	if d := g.Check(run, req(1_250_00)); d.Outcome != Allow {
		t.Fatalf("approved intent: got %v", d.Outcome)
	}
	if d := g.Check(run, req(1_250_00)); d.Outcome != Allow {
		t.Fatalf("retry of the same intent: got %v", d.Outcome)
	}
	if d := g.Check(run, req(2_500_00)); d.Outcome != NeedApproval {
		t.Fatalf("different amount: got %v", d.Outcome)
	}
	other := req(1_250_00)
	other.InvoiceID = "INV-105"
	if d := g.Check(run, other); d.Outcome != NeedApproval {
		t.Fatalf("different invoice: got %v", d.Outcome)
	}
}

// Changing a payee's bank account is the classic invoice fraud. An approval
// given before the change doesn't cover a payment after it.
func TestPayeeAccountChangeVoidsApproval(t *testing.T) {
	g, reg := newGuard()
	d := g.Check(Run{}, req(1_250_00))
	tok := Approve(key, d.Digest, now.Add(time.Hour))
	reg["acme-supplies"] = Payee{ID: "acme-supplies", Name: "Acme Supplies GmbH", Account: "GB33BUKB20201555555555"}
	if d := g.Check(Run{Approvals: []string{tok}}, req(1_250_00)); d.Outcome != NeedApproval {
		t.Fatalf("got %v", d.Outcome)
	}
}

func TestExpiredOrForgedApprovalIsIgnored(t *testing.T) {
	g, _ := newGuard()
	d := g.Check(Run{}, req(1_250_00))
	expired := Approve(key, d.Digest, now.Add(-time.Second))
	forged := Approve([]byte("not-the-key"), d.Digest, now.Add(time.Hour))
	for _, tok := range []string{expired, forged, "", "garbage", d.Digest} {
		if got := g.Check(Run{Approvals: []string{tok}}, req(1_250_00)); got.Outcome != NeedApproval {
			t.Errorf("token %q: got %v", tok, got.Outcome)
		}
	}
}

func TestDigestVector(t *testing.T) {
	p := Payment{Payee: Payee{ID: "acme-supplies", Account: "DE89370400440532013000"}, InvoiceID: "INV-104", AmountMinor: 1_250_00, Currency: "EUR"}
	t.Log(Digest(p))
	if Digest(p) == Digest(Payment{Payee: Payee{ID: "acme-supplie", Account: "sDE89370400440532013000"}, InvoiceID: "INV-104", AmountMinor: 1_250_00, Currency: "EUR"}) {
		t.Fatal("length prefix failed")
	}
}
