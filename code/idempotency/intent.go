// Package idempotency models one write that an agent asks for, the ledger
// that performs it, and three ways a runtime can key it. Every number the
// package prints can be computed exactly (Exact) and also measured by
// simulation (Simulate); the tests check that the two agree.
package idempotency

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"regexp"
)

// Intent is the business meaning of one write: apply this much of this bank
// transaction to this invoice. It splits in two. Tool, Account, EntryRef and
// InvoiceID say which payment this is, and only they go into the key.
// AmountMinor and Currency are parameters of that payment: the ledger stores
// them with the key and refuses a retry whose parameters differ (422),
// instead of treating it as a new payment.
//
// Nothing here is read from the JSON the model sent, which can carry extra
// fields, reordered keys, 125000 written as 1.25e5, or a note that changes on
// every retry. The caller resolves the model's arguments to these fields
// first, including looking the invoice up so that "inv-104" and "INV-104"
// become the same ID.
type Intent struct {
	Tool        string // the write being performed, e.g. "apply_payment"
	Account     string // the statement account, e.g. its IBAN
	EntryRef    string // the bank's reference for the transaction; see the post for which camt.053 field
	InvoiceID   string // canonical invoice ID from the system of record
	AmountMinor int64  // minor units, never a float
	Currency    string // ISO 4217 alphabetic code
}

var currency = regexp.MustCompile(`^[A-Z]{3}$`)

// Validate rejects intents that should never reach a ledger.
func (i Intent) Validate() error {
	switch {
	case i.Tool == "" || i.Account == "" || i.EntryRef == "" || i.InvoiceID == "":
		return errors.New("tool, account, entry reference and invoice are required")
	case i.AmountMinor <= 0:
		return fmt.Errorf("amount_minor must be positive, got %d", i.AmountMinor)
	case !currency.MatchString(i.Currency):
		return fmt.Errorf("currency must be an ISO 4217 code, got %q", i.Currency)
	}
	return nil
}

// Key is a versioned SHA-256 over the identity fields (Tool, Account,
// EntryRef, InvoiceID), each written as a 4-byte big-endian length followed
// by its bytes. Length prefixes mean no choice of field values can make two
// different payments encode the same way ("AB"+"C" and "A"+"BC" differ).
// The key leaves out the amount, so a retry that arrives in major units
// instead of minor units gets the same key and is refused, not applied. It
// also leaves out the agent run, so a re-run tomorrow gets the same key; the
// ledger's permanent uniqueness constraint, not the key's retention window,
// is what stops that re-run.
//
// The Rust version in code/rust/intent_key computes the same bytes; both
// test suites check the same vector.
func (i Intent) Key() string {
	h := sha256.New()
	h.Write([]byte("idk1"))
	for _, f := range []string{i.Tool, i.Account, i.EntryRef, i.InvoiceID} {
		var n [4]byte
		binary.BigEndian.PutUint32(n[:], uint32(len(f)))
		h.Write(n[:])
		h.Write([]byte(f))
	}
	return "idk1_" + hex.EncodeToString(h.Sum(nil))[:32]
}
