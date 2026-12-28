---
title: "A tool call is a request from a client you don't control"
series: "LLMs for backend engineers"
part: 2
---

# A tool call is a request from a client you don't control

[Part 1](01-what-a-language-model-computes.md) ended with an answer to the question I started the series with. The client calling a payment API is a function that writes probable text, run in a loop, with no memory except the text it is given. This part connects that client to code that moves money.

To see what that takes, I wrote the smallest agent I could in Go: a loop, a fake ledger of open invoices, and two tools, one that looks up an invoice and one that applies a payment to it ([`code/toolcall`](https://github.com/ashwingopalsamy/llms-for-backend/blob/main/code/toolcall)). Then I looked at it the way I would look at any service that receives payment requests. Three things about this client matter more than anything else:

- it can send arguments nobody checked,
- it can be talked into a request by text it was only supposed to read,
- and it can't tell you whether it already sent a request.

This part covers the first and third. The second gets [part 6](06-securing-an-agent-that-can-move-money.md) to itself.

## What the model actually sends

A **tool** is a function your code offers to the model, described by a name, a sentence of explanation and a **schema**, the list of arguments it accepts. A **tool call** is the model asking to run one.

Part 1 showed that a model only ever writes the next token. A tool call is no exception. During post-training, a model sees many conversations in which the assistant writes a structured block that names a tool and gives its arguments, so it learns to write such blocks itself. Qwen2.5's format, for example, has the model write JSON between two tags ([Qwen's function-calling guide](https://qwen.readthedocs.io/en/v2.5/framework/function_call.html)):

```text
Let me look that up.
<tool_call>{"name":"get_invoice","arguments":{"invoice_id":"INV-104"}}</tool_call>
```

That is ordinary text, written token by token. A hosted API parses it for you and hands you an object with a name, the arguments and an ID. Each of those three deserves a closer look, because each behaves differently from what an HTTP request would lead you to expect.

**The arguments are generated text.** They usually parse. They can also carry an amount as a string, as a float, in dollars instead of cents, or with a field the schema doesn't have. Constrained decoding, which limits the model to output that matches the schema, and [strict schema modes](https://developers.openai.com/api/docs/guides/function-calling) make this rarer. Your server should decode as if neither existed.

**The call ID comes from the serving API, not from the model's intent.** It identifies one call within one response. If the model asks again for the same payment, the next response carries a new ID.

**The model keeps no state between requests.** Your program sends the whole conversation each time, or the provider stores it and feeds it back in (OpenAI's [`previous_response_id`](https://platform.openai.com/docs/api-reference/responses/create), for example). Everything the model knows about earlier tool calls is the text of that conversation.

## The loop around the model

A model on its own only writes text. An **agent** is [a model using tools in a loop](https://www.anthropic.com/engineering/building-effective-agents), and the loop is your code. I'll call it the **runtime**. It sends the conversation to the model, runs any tool calls in the reply, adds the results to the conversation, and repeats. It stops when the model answers without a tool call, or when a cap on the number of rounds, the turn budget, runs out ([`loop.go`](https://github.com/ashwingopalsamy/llms-for-backend/blob/main/code/toolcall/loop.go)):

```go
for range maxTurns {
	msg, err := m.Next(ctx, tools, history)
	// ...
	if len(msg.Calls) == 0 {
		return msg.Text, history, nil
	}
	for _, c := range msg.Calls {
		results = append(results, execute(ctx, byName, c))
	}
	history = append(history, Message{Role: User, Results: results})
}
return "", history, ErrTurnBudget
```

To a backend engineer this is familiar: it is a request handler, called in a loop, by a client that reads your responses and decides what to send next.

One design choice matters a lot. `execute` never returns a Go error to the loop. An unknown tool, a missing argument or a failed write becomes a result marked as an error, and the model reads it on its next turn. That is how a model corrects a wrong invoice number on its own, which makes the wording of your errors part of your API ([Anthropic on designing tools for agents](https://www.anthropic.com/engineering/writing-tools-for-agents)). It is also how the model learns that a payment timed out, which is where the trouble in part 3 begins.

The line between the model's text and your code is a **trust boundary**. On the model's side there is only text. Every decision that touches money has to happen on the runtime's side, in code you can test.

![Diagram: the model emits a tool call as text, which crosses a trust boundary into the runtime: parse and strict decode, validate and authorize, derive a key and execute, then the result or error goes back as text](../figures/06-agent-loop.svg)

## Arguments are untrusted input

The `apply_payment` tool takes an invoice id and an amount in minor units, cents rather than dollars, so that no amount is ever a float. Written the way most handlers are written, decode and then use, it breaks on arguments a model can plausibly produce:

- `"amount_minor": "125000"`, a string, fails to decode. If the error is ignored, the amount stays 0 and the call "succeeds" having done nothing.
- `-5000` passes an "amount exceeds balance" check and makes the open balance go up.

The fix is the same as for any untrusted client: decode strictly, then validate in typed code before anything is written.

```go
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
```

Try it. Pick an example or edit the JSON, and watch which check stops it and what error text goes back to the model:

![Animation: one turn of the loop, where the model proposes a call, a bad amount is rejected with an error the model can read, and a corrected call runs once](../figures/16-agent-loop.svg)

The [test](https://github.com/ashwingopalsamy/llms-for-backend/blob/main/code/toolcall/toolcall_test.go) sends seven malformed argument sets: a string amount, a float, a negative, zero, an unknown invoice, an unknown field, and two JSON objects back to back. It checks that each is refused and that the balance never moves.

Go's `encoding/json` needs one more caution. It matches field names case-insensitively, so `"Amount_Minor"` decodes into `amount_minor`, and it accepts an object that names the same field twice. Both are [defaults the Go team set out to change](https://go.dev/blog/jsonv2-exp): the [`encoding/json/v2` documentation](https://pkg.go.dev/encoding/json/v2) lists them as differences from v1, and v2 rejects both by default. With v1, the validation after decoding is what keeps a bad value out of the ledger.

## When a call fails, who makes sure it doesn't run twice?

Strict decoding stops bad arguments. The harder problem is a good call that fails halfway.

When a tool call fails, a runtime can return the error to the model, retry the call itself, or stop. For a read, any of these is fine. For a write whose outcome is unknown, a retry may perform the write twice, and returning the error invites the model to try again.

Backend engineering has a name and a tool for this. An operation is **idempotent** if doing it twice has the same effect as doing it once: reading a balance is, paying an invoice is not. An **idempotency key** is a unique value sent with a request so the receiver can recognize a repeat and skip it. Skipping a repeat is called **deduplicating** it.

I wanted to know whether the agent tooling people actually use does this, so I read the retry and error-handling code of twelve projects: the Model Context Protocol (MCP) specification, a common standard for exposing tools to models, its three official SDKs, six agent frameworks and two model SDKs. Each is pinned to a commit so anyone can check the findings. MCP lets a tool carry **annotations**, hints such as `idempotentHint` (repeating the call is harmless) and `destructiveHint` (the call may destroy data).

| Project | Commit | What happens after a failed tool call |
|---|---|---|
| [MCP specification](https://github.com/modelcontextprotocol/modelcontextprotocol/tree/f440e1ea5997) | `f440e1ea5997` | Tool annotations are hints; clients "MUST consider tool annotations to be untrusted unless they come from trusted servers" ([tools page](https://modelcontextprotocol.io/specification/2026-07-28/server/tools)). No idempotency key in the protocol. |
| [MCP Python SDK](https://github.com/modelcontextprotocol/python-sdk/blob/643f5e9242b1/src/mcp/shared/exceptions.py#L58) | `643f5e9242b1` | Timeout and closed-connection errors say "The peer may still have acted on the request." No retry. |
| [MCP Go SDK](https://github.com/modelcontextprotocol/go-sdk/tree/24481733f387) | `24481733f387` | No tool-call retry, no deduplication. |
| [MCP TypeScript SDK](https://github.com/modelcontextprotocol/typescript-sdk/tree/afbf9de83032) | `afbf9de83032` | No tool-call retry, no deduplication. |
| [OpenAI Agents SDK](https://github.com/openai/openai-agents-python/blob/f6a4ffba148f/src/agents/mcp/server.py#L976) | `f6a4ffba148f` | MCP `max_retry_attempts` defaults to 0; −1 means unlimited. Retries ignore annotations. |
| [LangGraph](https://github.com/langchain-ai/langgraph/blob/288f4046d72b/libs/langgraph/langgraph/types.py) | `288f4046d72b` | `RetryPolicy` is opt-in and re-runs the whole node (one step of the agent's graph), so tool calls that already succeeded in that node run again. |
| [Google ADK](https://github.com/google/adk-python/blob/5b3096eb30ee/src/google/adk/apps/_configs.py#L33-L35) | `5b3096eb30ee` | Resume is documented as at-least-once: "Tool call to resume needs to be idempotent." |
| [Vercel AI SDK](https://github.com/vercel/ai/tree/2c6308e770ac/packages/mcp) | `2c6308e770ac` | MCP `maxRetries` is opt-in. Annotations are passed through, not acted on. |
| [Pydantic AI](https://github.com/pydantic/pydantic-ai/blob/d67c89c84666/pydantic_ai_slim/pydantic_ai/mcp.py#L986) | `d67c89c84666` | MCP `tool_error_behavior` defaults to `'retry'`: the error goes back to the model with a request to try again. Its integration with Temporal, a workflow engine, retries activities (units of work) without limit by default. |
| [Semantic Kernel (Python)](https://github.com/microsoft/semantic-kernel/tree/6a592c298bfb) | `6a592c298bfb` | No tool-call retry, no deduplication. |
| [anthropic-sdk-go](https://github.com/anthropics/anthropic-sdk-go/blob/42de6854648e/internal/requestconfig/requestconfig.go#L179) | `42de6854648e` | Retries the model request, twice by default. This happens before any tool runs. |
| [openai-go](https://github.com/openai/openai-go/tree/4054736cf743) | `4054736cf743` | Same: model requests retried twice by default. |

What the table says:

- **None of the twelve deduplicates a repeated tool call**, and none offers a mode that runs a tool at most once.
- **None acts on the annotations.** No project changes its retries because a tool says `idempotentHint: false` or `destructiveHint: true`. The specification makes `idempotentHint` default to false, so honouring it would leave unannotated tools alone. These projects pass the hint along and do nothing else with it.
- **Retries by the runtime are mostly opt-in.** Pydantic AI is the exception: by default it asks the model to retry a failed MCP call, and under Temporal it inherits unlimited retries. Where retries exist, they treat writes and reads alike.
- **The call ID doesn't identify the payment.** In LangGraph, Vercel's SDK and ADK the ID stays the same across a retry by the runtime, but a new model response brings a new ID. A key built from the call ID protects against your runtime retrying, not against the model asking twice.

None of this is negligence. A framework can't know which of your tools move money, and the MCP specification is explicit that hints are only hints. The guarantee has to come from your runtime and your server.

## Go's HTTP client replays requests that carry an idempotency key

There is one more place a write can repeat without anyone asking: Go's standard HTTP client.

Say your tool calls a payment API over HTTP and, to be safe, you add an `Idempotency-Key` header. That header changes what `net/http` does. When a reused connection fails, the `Transport` resends a request on its own if the request is idempotent and its body can be recreated. Idempotent normally means GET, HEAD, OPTIONS or TRACE, but the [Transport documentation](https://pkg.go.dev/net/http#Transport) adds any request whose "Header map contains an "Idempotency-Key" or "X-Idempotency-Key" entry." [`http.NewRequest`](https://pkg.go.dev/net/http#NewRequestWithContext) makes the body recreatable for `bytes` and `strings` readers, so an ordinary JSON POST qualifies.

The replay carries the same key. Against a server that [remembers keys and returns the stored result](https://brandur.org/idempotency-keys), that is safe. Against a server that ignores the key, the payment is written twice. The same documentation notes that setting the header to an empty slice marks a request idempotent without sending the key at all.

Your own retries are safe only if they [send the same key again](https://aws.amazon.com/builders-library/making-retries-safe-with-idempotent-APIs/).

## The memory of a write has to be yours

So the agent loop is a request handler whose client sends unchecked arguments, can't remember what it already sent, and gets a new call ID every time it asks. Strict decoding handles the arguments. Nothing in the twelve projects handles the repeat, and the call ID can't.

That leaves the case I care about most: the payment that timed out. Did it happen or not? [Part 3](03-the-ambiguous-write.md) takes that question, starting with how card networks answered it decades ago.
