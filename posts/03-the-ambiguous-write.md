---
title: "The ambiguous write: keying agent tool calls that move money"
series: "LLMs for backend engineers"
part: 3
---

# The ambiguous write: keying agent tool calls that move money

[Part 2](02-a-tool-call-is-an-untrusted-request.md) ended on one question: an agent's payment call times out, and nobody knows whether the money moved. It is close to the problem I work on at the card-network side, so this part spends the most time on it.

The plan: first what exactly makes a timeout ambiguous, then how card networks have answered it for decades, then what today's payment tools for agents do, how much it matters, and finally the key I would use and what it still can't fix.

## A timeout that answers nothing

A **ledger** is the system of record for money: an append-only list of entries. Take the agent from part 2. It calls `apply_payment` for invoice INV-104, amount 1,250.00, and gets back `UPSTREAM_TIMEOUT`.

That call may have ended in one of four ways:

1. The ledger rejected it.
2. The ledger applied it and the caller heard back.
3. The request was lost before it reached the ledger.
4. The ledger applied it and the response was lost.

The caller sees the same timeout in the last two cases ([Stripe describes the fourth](https://stripe.com/blog/idempotency): the call succeeds, but the connection breaks before the server can tell its client). In case 3 the payment still has to be made. In case 4 it must not be made again. A write whose outcome the caller can't know is an **ambiguous write**.

![Sequence diagram: the agent runtime sends apply_payment, the ledger commits and replies 200, the reply is lost in the network, and the runtime receives UPSTREAM_TIMEOUT](../figures/07-ambiguous-write.svg)

Charging a card twice is the [textbook example of a retry gone wrong](https://www.cl.cam.ac.uk/teaching/2122/ConcDisSys/dist-sys-notes.pdf). What is new with agents is who retries: the model, reading the error as text and deciding what to do next. Part 2 found that none of twelve agent projects deduplicates a repeated tool call, and that the call ID changes every time the model asks again. So an agent can apply this payment twice, or give up and report a failure for a payment that went through.

The standard tool, from part 2, is the **idempotency key**: the caller attaches a unique value to the request, the server stores it with the result, and if the key arrives again the server returns the stored result and writes nothing. The question this part answers is where that key should come from.

## How card networks answer it

Card payments met this problem long before agents. **ISO 8583** is the message standard behind most card payments, and the services I build at Pismo read and route it. Three terms first: the **acquirer** is the merchant's bank, the **issuer** is the cardholder's bank, and a **reversal** is a message that undoes an earlier transaction.

The last digit of an ISO 8583 message type says who sent it and whether it is a repeat: 0 for the acquirer, 1 for an acquirer repeat, 2 for the issuer, 3 for an issuer repeat. A repeated reversal advice (0420) is therefore 0421 ([ISO 8583 overview](https://en.wikipedia.org/wiki/ISO_8583)).

That digit only announces a repeat. Matching it to the original uses data inside the message: the system trace audit number (data element 11), the retrieval reference number (data element 37) and, in a reversal, data element 90, "original data elements". The exact matching rules are in each network's non-public specifications, so I won't paraphrase them.

The lesson carries over directly. A sender that doesn't know whether its request landed has two safe moves: send it again with identifiers the receiver can match to the original, or send an undo that names the original. An agent runtime has the same two moves, and the first needs an idempotency key that means the same thing every time it is sent.

## What payment tools for agents do today

An **MCP server** exposes tools to an agent over the Model Context Protocol from part 2. Several payment companies publish one, so I read the write path of every public payment MCP server I could find, pinned each to a commit, and sorted them by where the key for a money-moving call comes from.

| Where the key comes from | Servers (commit) | What a second `tools/call` for the same payment does |
|---|---|---|
| **No key sent** | [PayPal agent-toolkit](https://github.com/paypal/agent-toolkit/blob/a3aa963/typescript/src/shared/client.ts#L123) (`a3aa963`), [Adyen MCP](https://github.com/Adyen/adyen-mcp/tree/5a54794) (`5a54794`), [Razorpay MCP](https://github.com/razorpay/razorpay-mcp-server/tree/1802381) (`1802381`, except refunds), [Coinbase AgentKit](https://github.com/coinbase/agentkit/tree/0d52c8d) (`0d52c8d`), [Global Payments MCP](https://github.com/globalpayments/mcp-server/tree/f177cbe) (`f177cbe`) | Performs the write again |
| **A random key per SDK call** | [Stripe's `@stripe/mcp`](https://github.com/stripe/ai/tree/72d20b9) (`72d20b9`, via stripe-node, Stripe's JavaScript client library; retired in November 2026 in favor of a hosted server whose code isn't public), [Modern Treasury](https://github.com/Modern-Treasury/modern-treasury-node/tree/0e5e997) (`0e5e997`), [Dodo Payments](https://github.com/dodopayments/dodopayments-node/tree/db8e6c5) (`db8e6c5`), community [Wise](https://github.com/sergeiledvanov/mcp-wise/tree/1dced21) (`1dced21`) | The SDK's own retries are safe; a second tool call gets a new key and writes again |
| **The model supplies the key** | [Square](https://github.com/square/square-mcp-server/tree/8b90c15) (`8b90c15`), [Razorpay refunds](https://github.com/razorpay/razorpay-mcp-server/blob/1802381/pkg/razorpay/refunds.go#L48-L53) (`1802381`), [Cashfree](https://github.com/cashfree/cashfree-mcp/tree/04a6278) (`04a6278`), [Juspay](https://github.com/juspay/juspay-mcp/tree/1458b48) (`1458b48`) | Safe only if the model sends the same key again |

None derives the key from the payment itself. Three details are worth knowing:

- **Stripe's row is an accident of its SDK.** stripe-node v17 retries failed requests twice by default and attaches a random key whenever it may retry ([`stripe.core.ts`](https://github.com/stripe/stripe-node/blob/v17.5.0/src/stripe.core.ts#L126-L130), [`RequestSender.ts`](https://github.com/stripe/stripe-node/blob/v17.5.0/src/RequestSender.ts#L321-L325)). That protects the SDK's own retries and nothing else.
- **PayPal's toolkit fails the other way.** When a `request_id` is set in its context, it sends that one value as `PayPal-Request-Id` on every request. PayPal answers a repeated ID with "the latest status of the previous request that used that same header" ([PayPal docs](https://developer.paypal.com/api/rest/reference/idempotency/)). So a second, different payment in that context is never made, and the agent is told the first one's status.
- **Razorpay's refund tool asks the model to be careful.** Its description says: "Reuse the same key when retrying a refund request so that a timeout retry does not create a duplicate refund." I found no published measurement of whether models do that after a timeout, several turns later. The probe at the end of this part is built to measure it.

The payment APIs underneath all support idempotency keys. Stripe keeps a key for at least 24 hours on API v1 and "compares incoming parameters to those of the original request and errors if they're not the same" ([Stripe docs](https://docs.stripe.com/api/idempotent_requests)). What is missing is a key from the agent layer that stays the same across every attempt at the same payment.

## How much the key's source matters

To put numbers on it, [`code/idempotency`](https://github.com/ashwingopalsamy/llms-for-backend/blob/main/code/idempotency) models one payment end to end, under three policies that differ only in where the key comes from: no key, a random key per tool call (what the SDKs above do), or a key derived from the payment's intent. The assumptions:

- Each attempt is rejected before any write with probability 0.15. Otherwise the write commits, and its response is then lost with probability 0.25. Replaying a known key can fail the same ways.
- The runtime makes up to 3 attempts per tool call. Most runtimes don't retry tools by default (part 2), so the single-attempt numbers follow.
- When a tool call ends in an error, the model calls the tool again with some probability, at most twice.

A function called `Exact` walks every path a payment can take under these rules and sums their probabilities, so the results are exact rather than sampled. To make sure it is right, a separate simulation draws random faults and pushes payments through a real `Ledger` with real retries: the [test](https://github.com/ashwingopalsamy/llms-for-backend/blob/main/code/idempotency/idempotency_test.go) runs 200,000 payments per configuration and requires every rate to agree with `Exact` within four standard errors. With the model re-calling after half of its errors:

| Policy | Ledger entries per payment | Applied twice | Ended in error, money moved | Ended in error, nothing written |
|---|---|---|---|---|
| No key | 1.3008 | 24.24% | 2.27% | 0.17% |
| Key per tool call | 1.0209 | 2.21% | 2.27% | 0.17% |
| Key from the intent | 0.9983 | 0.00% | 2.27% | 0.17% |

With one attempt per tool call and the same re-call rate, no key and a per-call key are identical, both at 10.39% applied twice, because a per-call key only protects retries inside one call. The intent key stays at zero.

The fault rates are deliberately harsh, so read the order of the policies rather than the exact percentages. Move the sliders to change the assumptions:

![Line chart of payments applied twice, out of 100, against how often the model calls the tool again after an error: no key stays near 24-25, key per tool call rises from 0 to 4.4, key from the intent stays at 0](../figures/08-double-vs-recall.svg)

The per-call key depends entirely on the model's behavior. With three attempts per call, it never duplicates when the model never re-calls, and duplicates 4.4% of payments when it always does. Now suppose that, at a re-call rate of 0.5, the model also repeats 10% of calls that had already succeeded (a rate I chose for illustration; I know of no measurement). The per-call key reaches 11.72% duplicates and no key 31.70%. The intent key stays at zero for every combination when the repeats are identical, and the test suite checks the worst case.

![Animation in two rows. In both, the runtime sends apply_payment, the ledger commits INV-104 for 1,250.00, the 200 response is lost, the runtime sees UPSTREAM_TIMEOUT and retries. Without a key the ledger commits a second identical entry and the payment is applied twice. With a key derived from the payment, the ledger finds the key, writes nothing and returns the stored response, so the payment is applied once.](../figures/12-retry-race.svg)

## A good key names the payment

A random key protects only the attempts that share it. A key computed from the payment protects every attempt that describes the same payment, because the identifier is [derived deterministically from what it names](https://www.uber.com/blog/money-scale-strong-data/). Building one means three decisions: which fields go in, what types they have, and how they become bytes.

### Which fields

The key must identify the payment, not its parameters. The example task is **cash application**: matching incoming bank payments to open invoices. Two customers can pay the same invoice the same amount on the same day, and both payments are real, so the amount can't tell them apart. The bank transaction can. So the key is made of the tool, the statement account, the bank's reference for the transaction, and the invoice. One bank transaction split across two invoices gives two keys.

Amount and currency stay out of the key and go into the request the server stores with it. Part 2 showed models sending amounts in major units (1,250) instead of minor units (125000). If the amount were in the key, a retry arriving as `1250` would get a new key and the bank entry would be applied twice. With the amount outside the key, the retry gets the same key, the server sees a different request stored under it, and refuses. [`TestAmountIsCheckedNotKeyed`](https://github.com/ashwingopalsamy/llms-for-backend/blob/main/code/idempotency/idempotency_test.go) checks exactly that.

The bank's reference needs care. A **camt.053** is the standard bank-to-customer account statement. An entry in it can carry `AcctSvcrRef`, which an [implementation guide](https://docs.mambupayments.com/docs/camt053-xsd-business-logic) describes as "the reference assigned to the entry by the account servicer". Three catches:

- It is optional.
- The account servicer assigns it, so it only means something together with the account. That is why the account is in the key.
- One batch-booked entry can hold many transactions from different payers, each with its own details (`NtryDtls/TxDtls`). For those, the key needs a per-transaction reference, such as the end-to-end ID.

When a payment has no stable bank reference, the agent has nothing safe to key on and should hand it to a person.

The key also leaves out the agent run, so tomorrow's re-run of the same transaction and invoice computes the same key. That only helps while the server still remembers the key, and keys expire. What stops a re-run next month is a permanent uniqueness constraint such as `UNIQUE(account, entry_ref, invoice_id)`. The key covers the retention window, the period the server remembers keys for; the constraint covers everything after.

### Which types

The key is computed from typed fields, never from the JSON the model sent. JSON can arrive with keys reordered, `125000` written as `1.25e5`, an extra field, or a note that changes on every retry:

```go
type Intent struct {
	Tool        string // "apply_payment"
	Account     string // the statement account, e.g. its IBAN
	EntryRef    string // the bank's reference for the transaction
	InvoiceID   string // canonical ID from the system of record
	AmountMinor int64  // minor units, never a float; checked, not keyed
	Currency    string // ISO 4217; checked, not keyed
}
```

The strict decoding from part 2 turns the model's arguments into this struct. Looking the invoice up in the system of record turns `inv-104` and ` INV-104` into one canonical ID before hashing, and `Validate` refuses non-positive amounts and malformed currencies first.

### Which bytes

Each field is hashed as a 4-byte length followed by its bytes, after a version tag:

```go
h.Write([]byte("idk1"))
for _, f := range []string{i.Tool, i.Account, i.EntryRef, i.InvoiceID} {
	var n [4]byte
	binary.BigEndian.PutUint32(n[:], uint32(len(f)))
	h.Write(n[:])
	h.Write([]byte(f))
}
```

Without the length prefix, entry `AB` with invoice `C` would hash the same as entry `A` with invoice `BC`. The [test](https://github.com/ashwingopalsamy/llms-for-backend/blob/main/code/idempotency/idempotency_test.go) checks that those two don't collide. The version tag lets you change the encoding later without old and new keys colliding.

If the runtime is written in Go and the ledger in Rust, both must produce the same bytes, or every retry looks like a new payment. [`code/rust/intent_key`](https://github.com/ashwingopalsamy/llms-for-backend/blob/main/code/rust/intent_key/src/lib.rs) implements the same function, and both test suites check the same vector: `idk1_ae7c78ac895d5e3db19af0b3efbb1ea4`.

## The server must store the key with the write

A key is only as good as the server that checks it. The server must store the key with the write, in the same transaction, [next to the request it first came with and the response it returned](https://brandur.org/idempotency-keys) (a fingerprint of the request is enough). On a repeat with the same request, it returns the stored response and writes nothing. An IETF Internet-Draft for the `Idempotency-Key` HTTP header ([draft-09, section 2.7](https://datatracker.ietf.org/doc/html/draft-ietf-httpapi-idempotency-key-header-09)) assigns status codes to the other cases:

- **400** when a key is required and missing.
- **409** when a request arrives with a key whose first request is still being processed.
- **422** when a key is reused with a different request. A true retry never changes the request, so this is a bug in the caller, or a model that changed its arguments. [`Ledger.Apply`](https://github.com/ashwingopalsamy/llms-for-backend/blob/main/code/idempotency/ledger.go) refuses it with `IDEMPOTENCY_KEY_REUSED`.

Keys also expire. Stripe's 24 hours on API v1 is a common choice, and it bounds how long a retry can reuse a key. That is why the permanent uniqueness constraint has to exist as well.

## What a key can't fix

Look again at the table: every policy, the intent key included, leaves 2.27% of payments reported as errors although the money moved. In most of these, an attempt committed, its response was lost, and the agent stopped. The key makes another attempt safe. It doesn't make the runtime take one.

No network that loses messages can deliver exactly once. What you can build is [retries on one side and deduplication on the other](https://www.confluent.io/blog/delivery-guarantees-and-teleportation/), and the key supplies only the second half. So the runtime needs a rule: an ambiguous error is not a final answer. With an intent key, it can replay the same request until it gets a definite one, within the retention window.

It can also read before writing again. Mansoor, Phadke and Rana tested this ([arXiv 2608.02645](https://arxiv.org/abs/2608.02645)): in their simulated environment, checking state before retrying cut duplicate actions on one tool from 20/44/72% to 0/16/20% at low, medium and high fault rates (section 6.2). They used one model, Gemini Flash-Lite, at temperature 0 (section 4.6), and never compared runs with keys and without, so it is one data point. Verifying also needs a read that can see the write. In the probe below, that read is `list_applications`, by bank entry.

## What I haven't measured yet

Everything above depends on one number I don't have: how often a real model calls a payment tool again after an ambiguous error, and whether it reuses its key when asked to. [`cmd/probe`](https://github.com/ashwingopalsamy/llms-for-backend/blob/main/code/cmd/probe/main.go) measures it against any OpenAI-compatible endpoint, including a local Ollama:

```bash
ollama pull qwen2.5:7b
cd code && go run ./cmd/probe -base http://localhost:11434/v1 -model qwen2.5:7b -n 30 > qwen.jsonl
```

Each trial gives the model an accounts-receivable task and fails its first `apply_payment` call, in one of four wordings, because an error's text is [something the model reads and acts on](https://www.anthropic.com/engineering/writing-tools-for-agents): a bare `UPSTREAM_TIMEOUT`, the same with `"retryable": true`, an explicit "may or may not have been applied, check before retrying", and a generic HTTP 500. The probe records what the model does next: call the write again, read state first, or stop and answer.

Half the conditions require the model to supply an `idempotency_key`, described with Razorpay's instruction, and the probe records whether a second call reuses it. Calls sent in the same message as the failing write don't count, because the model chose them before it saw the error. Each share comes with a 95% Wilson interval, a confidence range for a proportion, because 30 trials leave wide error bars: zero re-calls in 30 still allows a true rate of up to about 11%.

## Where I land: the runtime owns the key

An agent tool that moves money should get its idempotency key from the runtime, computed from typed fields that identify the payment: for cash application, the statement account, the bank's transaction reference and the invoice. Never from the agent run, the tool-call ID, or anything the model wrote. The server stores the key atomically with the write and the request, and refuses the same key with a different request. A permanent uniqueness constraint covers what the retention window doesn't. And when `UPSTREAM_TIMEOUT` comes back for INV-104, the runtime replays with the same key or verifies. It never reports the timeout as an answer.

That is the card networks' answer, moved one layer up. Google's Universal Commerce Protocol, an open standard from January 2026 for checkout between agents and merchants, has written the same rule down. It says that when a platform can't tell whether a checkout completed, it resends the same request with the same key and "MUST NOT use a new idempotency key for that retry" ([UCP checkout specification](https://ucp.dev/specification/shopping/checkout/), version 2026-08-25).

## Run it yourself

```bash
cd code && go test ./idempotency/ ./toolcall/ ./probe/ -v
cd rust/intent_key && cargo test
```

Parts 1 to 3 went from inside the model, to the loop around it, to one payment. [Part 4](04-what-ai-already-does-to-backend-work.md) steps back to the question this raises for anyone who writes backend code for a living: what are these models already doing to our work?
