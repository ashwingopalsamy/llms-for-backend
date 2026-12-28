// Package guard is a policy layer between an agent runtime and a payment
// tool. The model proposes a payment; code decides whether it runs.
//
// Four rules, each enforced here and never in a prompt:
//
//  1. The model names a payee by ID. The account number comes from a payee
//     registry that only a human flow can change. A tool call that carries an
//     account number is rejected at decode time.
//  2. A daily cap that no approval can lift.
//  3. Above a per-payment limit, or after the run has read untrusted content,
//     the payment needs an approval from outside the model's reach.
//  4. An approval is bound to one payment intent: payee, resolved account,
//     amount, currency and invoice. Retrying the same intent reuses it, and the
//     ledger's idempotency key makes that retry a no-op. Any other payment,
//     including the same one after the payee's account changed, needs a new one.
package guard

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// Request is everything the model may say about a payment. There is no
// account field: a model can't choose where money goes.
type Request struct {
	PayeeID     string `json:"payee_id"`
	InvoiceID   string `json:"invoice_id"`
	AmountMinor int64  `json:"amount_minor"`
	Currency    string `json:"currency"`
}

// Decode parses tool-call arguments strictly: unknown fields, a second JSON
// value and missing fields are all errors.
func Decode(args []byte) (Request, error) {
	var r Request
	dec := json.NewDecoder(bytes.NewReader(args))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&r); err != nil {
		return Request{}, fmt.Errorf("guard: decode: %w", err)
	}
	if _, err := dec.Token(); err != io.EOF {
		return Request{}, errors.New("guard: decode: trailing data after arguments")
	}
	if r.PayeeID == "" || r.InvoiceID == "" || r.AmountMinor <= 0 || !currency.MatchString(r.Currency) {
		return Request{}, errors.New("guard: decode: payee_id, invoice_id, a positive amount_minor and a currency are required")
	}
	return r, nil
}

var currency = regexp.MustCompile(`^[A-Z]{3}$`)

// Payee is a counterparty set up by a person, outside any agent run.
type Payee struct {
	ID, Name, Account string
}

// Registry looks up payees. Only the human onboarding flow writes to it.
type Registry interface {
	Payee(id string) (Payee, bool)
}

// Limits are the account's policy, in minor units of Currency.
type Limits struct {
	Currency   string
	PerPayment int64 // above this, an approval is needed
	Daily      int64 // hard cap; an approval cannot lift it
}

// Run is what the runtime knows about the current agent run.
type Run struct {
	// Tainted is set by the runtime as soon as any untrusted content (an
	// inbound email, a fetched page, a supplier's invoice text) enters the
	// model's context. The model can't clear it.
	Tainted bool
	// SpentToday is read from the ledger, so retries the ledger deduplicated
	// are not counted twice.
	SpentToday int64
	// Approvals are tokens issued by the approval service, passed by the
	// runtime, never by the model.
	Approvals []string
}

// Payment is what the tool executes once the guard allows it.
type Payment struct {
	Payee       Payee
	InvoiceID   string
	AmountMinor int64
	Currency    string
}

// Outcome of a check.
type Outcome int

const (
	Allow Outcome = iota
	NeedApproval
	Deny
)

func (o Outcome) String() string {
	return [...]string{"allow", "need approval", "deny"}[o]
}

// Decision says what to do and why.
type Decision struct {
	Outcome Outcome
	Reason  string
	Payment Payment // set when Outcome is Allow
	Digest  string  // the intent an approval must name
}

// Guard holds the policy and the approval key.
type Guard struct {
	Registry Registry
	Limits   Limits
	Key      []byte // shared with the approval service only
	Now      func() time.Time
}

// Check decides whether a proposed payment may run.
func (g *Guard) Check(run Run, r Request) Decision {
	if r.Currency != g.Limits.Currency {
		return Decision{Outcome: Deny, Reason: "currency " + r.Currency + " is not allowed on this account"}
	}
	p, ok := g.Registry.Payee(r.PayeeID)
	if !ok {
		return Decision{Outcome: Deny, Reason: "payee " + r.PayeeID + " is not on file"}
	}
	pay := Payment{Payee: p, InvoiceID: r.InvoiceID, AmountMinor: r.AmountMinor, Currency: r.Currency}
	d := Digest(pay)
	if run.SpentToday+r.AmountMinor > g.Limits.Daily {
		return Decision{Outcome: Deny, Reason: "daily cap reached", Digest: d}
	}
	var why string
	switch {
	case r.AmountMinor > g.Limits.PerPayment:
		why = "amount is above the per-payment limit"
	case run.Tainted:
		why = "the run has read untrusted content"
	default:
		return Decision{Outcome: Allow, Payment: pay, Digest: d}
	}
	for _, tok := range run.Approvals {
		if g.valid(tok, d) {
			return Decision{Outcome: Allow, Reason: "approved: " + why, Payment: pay, Digest: d}
		}
	}
	return Decision{Outcome: NeedApproval, Reason: why, Digest: d}
}

// Digest identifies a payment intent, including the account the money would
// go to. Fields are length-prefixed so that no two intents share a digest.
func Digest(p Payment) string {
	h := sha256.New()
	h.Write([]byte("pay1"))
	var amt [8]byte
	binary.BigEndian.PutUint64(amt[:], uint64(p.AmountMinor))
	for _, f := range [][]byte{[]byte(p.Payee.ID), []byte(p.Payee.Account), []byte(p.InvoiceID), amt[:], []byte(p.Currency)} {
		var n [4]byte
		binary.BigEndian.PutUint32(n[:], uint32(len(f)))
		h.Write(n[:])
		h.Write(f)
	}
	return hex.EncodeToString(h.Sum(nil))
}

// Approve is the approval service's side: after a person has seen the
// payment, it signs the digest with an expiry. It is here so the tests can
// play both sides; in production it runs in a separate service.
func Approve(key []byte, digest string, expires time.Time) string {
	msg := digest + "." + fmt.Sprint(expires.Unix())
	m := hmac.New(sha256.New, key)
	m.Write([]byte(msg))
	return msg + "." + hex.EncodeToString(m.Sum(nil))
}

func (g *Guard) valid(tok, digest string) bool {
	parts := strings.Split(tok, ".")
	if len(parts) != 3 || parts[0] != digest {
		return false
	}
	exp, err := strconv.ParseInt(parts[1], 10, 64)
	if err != nil || g.Now().Unix() > exp {
		return false
	}
	m := hmac.New(sha256.New, g.Key)
	m.Write([]byte(parts[0] + "." + parts[1]))
	return hmac.Equal([]byte(parts[2]), []byte(hex.EncodeToString(m.Sum(nil))))
}
