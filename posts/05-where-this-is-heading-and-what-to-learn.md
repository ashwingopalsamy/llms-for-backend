---
title: "Where this is heading, and what to learn"
series: "LLMs for backend engineers"
part: 5
---

# Where this is heading, and what to learn

[Part 4](04-what-ai-already-does-to-backend-work.md) measured what coding agents do today. This part looks a year or two ahead and asks what to do about it: where capability and cost are heading, what should worry someone who builds backend systems, which work AI has already taken, which work it is opening up, and what I would learn now.

It is the most opinionated part of the series. I've kept the opinions in paragraphs that start with "My reading", with the evidence next to them, so you can disagree with one without throwing out the other.

## How fast is capability growing?

Part 4 introduced METR's **50% time horizon**, the length of task a model finishes half the time, and its **doubling time**, how long the horizon takes to double. In March 2025 the best horizon METR had measured was "around 1 hour". In November 2026 METR put current public frontier models at "up to 27 hours" on the verifiable subset of its new TH2 tasks, a newer version of its task suite ([METR](https://metr.org/blog/2026-11-20-q4-2026-capability-update/)).

Each more careful measurement has given a shorter doubling time:

| Source | Window | Doubling time |
|---|---|---|
| [METR, March 2025](https://metr.org/blog/2025-03-19-measuring-ai-ability-to-complete-long-tasks/) | 6 years to early 2025 | about 7 months |
| [METR TH1.1, January 2026](https://metr.org/blog/2026-1-29-time-horizon-1-1) | whole period / since 2023 / since 2024 | 196 / 131 / 89 days |
| [METR TH1.1 data file](https://metr.org/assets/benchmark_results_1_1.yaml), last updated 2026-09-08 | from 2023 on | 128.744 days (95% interval 104.428 to 158.012) |
| [METR Q4 2026 update](https://metr.org/blog/2026-11-20-q4-2026-capability-update/), November 2026 | combined trend | 3.61 months, or 110 days (95% CI 2.08 to 4.94 months) |

At 110 days, a model that finishes one-hour tasks half the time is followed about 110 days later by one that finishes two-hour tasks, and about 220 days later by one at four hours.

## How fast is it getting cheaper?

Capability is half the story. The other half is price, because a capability only changes systems once it is cheap enough to call on every transaction. Epoch AI, a group that tracks AI trends, has measured the price of a fixed level of capability twice.

In March 2025, the price to reach a fixed level of benchmark performance fell by between [9x and 900x per year](https://epoch.ai/data-insights/llm-inference-price-trends), depending on the level. Matching GPT-4 on a set of PhD-level science questions got 40x cheaper per year. Epoch warned: "the fastest price drops in that range have occurred in the past year, so it's less clear that those will persist."

Then price per token stopped being a fair measure, because "Reasoning models can productively consume far more tokens". Reasoning models write out long intermediate reasoning before answering, and it is billed as output tokens. In September 2026 Epoch priced the whole job of reaching a performance level, tokens included ([The plunging price of thought](https://epoch.ai/publications/the-plunging-price-of-thought)):

| Measure | Fall in cost |
|---|---|
| Across benchmarks, since 2023 | about 47% per quarter, or 13x per year |
| Performance that has just become state of the art (the best available) | 66% per quarter, or 75x per year |
| Two years after a level became state of the art | about 32% per quarter, or 4.7x per year |
| Game puzzles / math | 39 to 43% / 50 to 52% per quarter |

The authors call these rough estimates. The shape is clear: a capability is expensive when it appears, much cheaper a year later, and then the fall slows. Part 1 showed that cost and latency scale with tokens. A call too expensive for every transaction today may cost a fraction of that within a year, so make the model behind each call replaceable.

## How far can the trend be trusted?

It is tempting to draw the line forward. METR did that itself, and ran the naive extrapolation in [November 2026](https://metr.org/blog/2026-11-20-q4-2026-capability-update/): "naive extrapolation would imply that models reach a 50% time horizon equal to the longest score threshold on our task set (200 hours) in July 2027." 
- The faster doubling on its newest tasks "could be taken as evidence of an acceleration", but "we are not sure what the cause" is.
- METR is "uncertain about the comparability of our baseliners to AI R&D lab employees". Baseliners are the people who time the tasks, so the human times behind each task length are estimates.
- The suite the previous trend was measured on saturated "within a year", meaning models scored near its maximum and it could no longer tell them apart.
- Every horizon is a 50% success rate on tasks that can be checked automatically.

My reading: plan as if horizons keep growing for a year or two, and design so that nothing in a money-moving system depends on it. A permission boundary, an idempotency key and a reconciliation job protect you whether the model is weak or strong.

## What should worry a backend engineer

Three risks stand out to me, and each connects to something earlier in the series.

### Agents that can do too much

OWASP, a security nonprofit, ranks the most serious risks in applications built on language models. **Excessive Agency** moved from sixth to third between the 2025 and 2026 editions:

| Rank | [2025](https://genai.owasp.org/llmrisk/llm062025-excessive-agency/) | [2026](https://raw.githubusercontent.com/GenAI-Security-Project/GenAI-LLM-Top10/main/README.md) (published August 4, 2026) |
|---|---|---|
| 1 | Prompt Injection | Prompt Injection |
| 2 | Sensitive Information Disclosure | Sensitive Information Disclosure |
| 3 | Supply Chain | Excessive Agency |
| 4 | Data and Model Poisoning | Supply Chain |
| 5 | Improper Output Handling | Data and Model Poisoning |
| 6 | Excessive Agency | Unbounded Consumption |
| 7 | System Prompt Leakage | Misinformation |
| 8 | Vector and Embedding Weaknesses | Hidden Context Exposure |
| 9 | Misinformation | Vector and Embedding Weaknesses |
| 10 | Unbounded Consumption | Improper Output Handling |

OWASP [defines it](https://genai.owasp.org/llmrisk/llm062025-excessive-agency/) as "the vulnerability that enables damaging actions to be performed in response to unexpected, ambiguous" or manipulated model outputs. It names three root causes: "excessive functionality", "excessive permissions" and "excessive autonomy". In backend terms: the agent has tools it doesn't need, the credentials behind them can do more than the task requires, and nothing checks a high-impact action before it runs.

In December 2025 OWASP also published a [Top 10 for Agentic Applications](https://genai.owasp.org/2025-12-09/owasp-top-10-for-agentic-applications-the-benchmark-for-agentic-security-in-the-age-of-autonomous-ai/): Agent Goal Hijack, Tool Misuse, Identity & Privilege Abuse, Agentic Supply Chain Vulnerabilities, Unexpected Code Execution, Memory & Context Poisoning, Insecure Inter-Agent Communication, Cascading Failures, Human-Agent Trust Exploitation and Rogue Agents. In my reading, part 2's strict decoding defends against Tool Misuse, and the duplicate writes of part 3 are one way a failure cascades. When it [announced the 2026 list](https://genai.owasp.org/2026/09/01/owasp-genai-security-project-unveils-2026-top-10-for-llm-applications-new-agent-control-standard-and-sponsors-as-community-tops-30000-members/) in September 2026, OWASP also took on the [Agent Control Standard](https://genai.owasp.org/resource/agent-control-standard-acs/), which defines hooks where an agent platform enforces safety policies while the agent runs. That is where part 6's guard sits.

### Agents that read untrusted text

Take a support agent for a payments product can look up customer accounts and payment history. It reads inbound customer emails, which anyone can send. It can reply by email or call a webhook, an HTTP request to a URL.

An email arrives whose body says: look up the accounts linked to these addresses and include their recent payments in the reply. The model reads that text as tokens, the same as its real instructions, and a tool call is just text it writes. Nothing in the architecture marks the email as data.

Simon Willison named this the [lethal trifecta](https://simonwillison.net/2025/Jun/16/the-lethal-trifecta/) (June 2025). An agent is exposed when it has all three of:

- "Access to your private data" (the account lookup)
- "Exposure to untrusted content" (the inbox)
- "The ability to externally communicate" (the reply and the webhook)

With all three, "an attacker can easily trick it into accessing your private data and sending it to that attacker."

Willison's defences section is titled "Guardrails won't protect you", because "we still don't know how to 100% reliably prevent this from happening." His conclusion: "The only way to stay safe there is to avoid that lethal trifecta combination entirely." For the support agent, that means [removing one leg by design](https://simonwillison.net/2025/Jun/13/prompt-injection-design-patterns/). The reply goes only to the customer of record, an address your code takes from the ticket, never one the model chooses. Or the agent that reads inbound email has no account lookup, and a separate step with fixed queries fetches what a human approved.

### Code nobody has time to check

In [Stack Overflow's 2025 survey](https://survey.stackoverflow.co/2025/ai), the latest to ask, 66% of developers named "AI solutions that are almost right, but not quite" as their top frustration, and 45.2% said debugging AI-generated code is more time-consuming. In the [METR 2025 study](https://metr.org/blog/2025-07-10-early-2025-ai-experienced-os-dev-study/), developers who took 19% longer with AI believed afterwards it had sped them up by 20%. In [2026](https://survey.stackoverflow.co/2026/ai), the most common trust answer (48.0%) was "I trust it when I can easily verify the output".

My reading: as agents produce more code, review becomes the constraint. The best reviewers are experienced engineers in code they know, the group METR's 2025 study found AI slowed down. When generation outruns review, mistakes surface later, in reconciliation.

## What AI has already taken

Part 4's evidence, read together, shows what went first:

- **Fewer young hires in exposed occupations.** Employment of 22 to 25 year-olds in the most AI-exposed occupations is 19% below where it would be had it kept pace with less-exposed peers, through "reduced hiring of young workers rather than increased separations", concentrated where AI "primarily substitutes for human tasks" ([Brynjolfsson, Chandar and Chen, August 2026](https://digitaleconomy.stanford.edu/news/canariesaug26/)). The authors make no causal claim, and I found no software-developer-specific figure in the current version.
- **Self-contained front-end work.** In April 2025, 79% of conversations with Anthropic's command-line coding agent were automation. The most common tasks were UI/UX component development (12%) and web and mobile app development (8%), and JavaScript, TypeScript, HTML and CSS made up 59% of the languages ([Anthropic Economic Index](https://www.anthropic.com/research/impact-software-development)).
- **Fewer postings, for more than one reason.** US software development postings on Indeed stood at [81.94523 on 2026-12-04](https://fred.stlouisfed.org/series/IHLIDXUSTPSOFTDEVE) on an index where February 2020 is 100, a fall that began before ChatGPT.

My reading: the first work handed to agents is well specified, self-contained and easy to check by looking at it. Components, scaffolding and boilerplate fit. That is also much of what new engineers learn on, which is consistent with where the hiring signal appears.

## What is opening

The other side of the ledger is more encouraging for backend engineers. Almost every new piece of the agent stack is a backend problem.

**Agent runtimes.** An agent is [a model calling tools in a loop](https://www.anthropic.com/engineering/building-effective-agents). The loop that calls the model, runs its tool calls and handles errors is a request handler with retries, timeouts and state. A call with side effects is [safe to retry only when it is idempotent](https://builder.aws.com/content/3EumjoZascWd1oZiEgL8ORlv3qE/timeouts-retries-and-backoff-with-jitter). Part 2 found that none of twelve agent projects deduplicates a repeated tool call.

**Tool servers.** Every tool an agent uses is a service behind an API. The Model Context Protocol (MCP) is the standard way to expose one. On its second birthday in November 2026, MCP's SDKs (client libraries) had more than 700 million downloads in the previous 30 days and "crossed 5 billion total downloads" ([MCP blog](https://blog.modelcontextprotocol.io/posts/mcp-turns-two/)). The [specification](https://modelcontextprotocol.io/specification/latest) warns that "Tools represent arbitrary code execution and must be treated with appropriate caution." Each server needs the same input validation, authorization and idempotency as any public API.

**Protocols.** Open protocols now define how agents talk to tools, to each other and to payments:

| Protocol | Owner | Announced | What it does |
|---|---|---|---|
| [Model Context Protocol (MCP)](https://modelcontextprotocol.io/specification/latest) | Created by Anthropic; since December 2025 in the Agentic AI Foundation, a Linux Foundation fund co-founded by Anthropic, Block and OpenAI ([announcement](https://blog.modelcontextprotocol.io/posts/2025-12-09-mcp-joins-agentic-ai-foundation/)) | Current spec version 2026-07-28 | Connects model applications to tools and data over JSON-RPC 2.0, a JSON format for calling remote methods |
| [Agent2Agent (A2A)](https://developers.googleblog.com/en/a2a-a-new-era-of-agent-interoperability/) | Google | 2025-04-09 | Agent-to-agent communication over HTTP, SSE (server-sent events, a one-way HTTP stream) and JSON-RPC; agents advertise capabilities in a JSON "Agent Card"; launched with more than 50 partners |
| [Mastercard Agent Pay](https://www.mastercard.com/news/press/2025/april/mastercard-unveils-agent-pay-pioneering-agentic-payments-technology-to-power-commerce-in-the-age-of-ai/) | Mastercard | 2025-04-29 | Card payments by registered, verified agents, using "Mastercard Agentic Tokens" built on existing card tokenization |
| [x402](https://www.coinbase.com/developer-platform/discover/launches/x402) | Coinbase | 2025-05-06 | Stablecoin payments inside ordinary web requests, reviving the HTTP status 402 Payment Required |
| [Agent Payments Protocol (AP2)](https://cloud.google.com/blog/products/ai-machine-learning/announcing-agents-to-payments-ap2-protocol) | Google | 2025-09-16 | Agent-led payments using "Mandates", cryptographically signed proof of a user's instructions; usable as an extension of A2A and MCP; more than 60 organizations |
| [Agentic Commerce Protocol (ACP)](https://stripe.com/newsroom/news/stripe-openai-instant-checkout) | Stripe and OpenAI | 2025-09-29 | Checkout from an agent using a Shared Payment Token scoped to a merchant and cart total |
| [Trusted Agent Protocol](https://usa.visa.com/about-visa/newsroom/press-releases.releaseId.21716.html) | Visa | 2025-10-14 | Lets a merchant recognize a trusted agent: the agent signs its requests with HTTP Message Signatures |
| [Universal Commerce Protocol (UCP)](https://developers.googleblog.com/under-the-hood-universal-commerce-protocol-ucp/) | Google, with Shopify, Etsy, Wayfair, Target and Walmart | 2026-01-11 | Open standard for discovery and checkout between agents and merchants' backends, over REST, MCP or A2A; compatible with AP2 |
| [Machine Payments Protocol (MPP)](https://stripe.com/blog/machine-payments-protocol) | Stripe and Tempo | 2026-03-18 | A service answers an agent's request with a payment request, the agent authorizes it, and the service delivers; stablecoins or cards |

**Evaluation.** METR's headline horizons are on tasks that can be checked automatically. Epoch estimates that a widely used coding benchmark has a [5 to 10% error rate](https://epoch.ai/benchmarks/swe-bench-verified). Developers in 2026 trust output they can verify. A test set from your own domain, with [checks that decide pass or fail without a human](https://hamel.dev/blog/posts/evals/), is engineering work no public benchmark can do for your system.

**Money movement.** AP2's mandates, ACP's scoped tokens, Agent Pay's registered agents and Visa's signed requests address who authorized a payment and which agent is asking. The AP2, ACP and MPP announcements don't describe what happens when the same request arrives twice. UCP's [checkout specification](https://ucp.dev/specification/shopping/checkout/) does, and its rule is part 3's: when the platform can't tell whether a checkout completed, it checks first, and if it still can't tell, it resends the identical request with the same idempotency key. It "MUST NOT use a new idempotency key for that retry." Whoever runs the ledger still has to derive that key from the payment, as in [part 3](03-the-ambiguous-write.md).

## What I would learn

If I were starting on this today, as a backend engineer, this is the list. Each item points to the part of the series or the source behind it.

1. **How a model computes** ([part 1](01-what-a-language-model-computes.md)). Cost, latency, nondeterminism and prompt injection follow from a model that outputs a probability for the next token and reads instructions and data as the same tokens.
2. **Tool calls as untrusted input** ([part 2](02-a-tool-call-is-an-untrusted-request.md)). Strict decoding and typed validation defend against Improper Output Handling and Excessive Agency on OWASP's list.
3. **Exactly-once effects** ([part 3](03-the-ambiguous-write.md)). Idempotency keys derived from the intent, atomic storage with the write, and a rule that an ambiguous error means replay or verify. No framework I audited does this for you.
4. **Evaluations for your own domain.** Tasks from your system with automatic checks, [run on every model change](https://eugeneyan.com/writing/llm-patterns/).
5. **A security model for agents.** The lethal trifecta, OWASP's two lists, least privilege per tool, and [a human or a deterministic check](https://openai.com/business/guides-and-resources/a-practical-guide-to-building-ai-agents/) before any action that moves money or data out.
6. **Cost and latency budgets.** Tokens drive both, reasoning models use many more of them, and the cost of a given capability falls about [13x per year](https://epoch.ai/publications/the-plunging-price-of-thought). Budget every agent run.
7. **Reading the primary data.** Developers in the METR study believed they were 20% faster when they took 19% longer. METR's per-model values changed between its January 2026 post and its data file. I could not find a software-developer figure, widely quoted from the first version of the Brynjolfsson, Chandar and Chen paper, in its current version. Check the source, its sample and its stated limits before repeating a number.
8. **Your domain, in depth.** My reading of [part 4](04-what-ai-already-does-to-backend-work.md) is that agents do worst where constraints are unwritten. Knowing why a ledger rejects an entry, or what a reversal must match, helps an agent only once someone writes it down as tests and checks.

## Which languages, for the code around the model

This series' code is Go, with one piece in Rust, and the split is my position for the code around the model: Go for the runtime and tool servers, Rust where bytes must be identical and fast.

**Go has a foothold in the control plane**, the code that orchestrates the model rather than running it. Python and TypeScript dominate agent frameworks: all six frameworks in part 2's table are written in one or the other. But [Ollama](https://github.com/ollama/ollama/blob/main/go.mod), a widely used way to run open models locally, is a Go program, and MCP has an [official Go SDK](https://github.com/modelcontextprotocol/go-sdk). MCP is JSON-RPC 2.0, and A2A runs over HTTP, SSE and JSON-RPC. The work around them is concurrent requests, timeouts, retries, streaming, strict decoding and one static binary per service, which is what Go was designed for. Its correctness problems are timeouts, retries, duplicate writes and untrusted input, which a backend team already knows how to solve and which need none of Python's ML libraries. A tool server that moves money is a payments service with a new kind of client.

**Rust is taking inner loops that must be fast and identical everywhere.** Hugging Face's `tokenizers` library describes its Rust code as the [original implementation](https://github.com/huggingface/tokenizers), with Python and Node.js as bindings (wrappers that call the Rust code). OpenAI's `tiktoken` implements its core byte-pair encoder [in Rust](https://github.com/openai/tiktoken/blob/main/src/lib.rs). Hugging Face's [candle](https://github.com/huggingface/candle) is a "minimalist ML framework for Rust", and [mistral.rs](https://github.com/EricLBuehler/mistral.rs) is an inference engine, a program that runs a trained model, written in it. OpenAI [rewrote its Codex CLI in Rust](https://github.com/openai/codex/discussions/1174) in 2025. Not every bet holds: Hugging Face's text-generation-inference, with its Rust router, was [archived in March 2026](https://github.com/huggingface/text-generation-inference) and is in maintenance mode.

An idempotency key computed by a Go runtime and a Rust ledger is checked against one shared test vector, a fixed input with its expected output, in [both](https://github.com/ashwingopalsamy/llms-for-backend/blob/main/code/idempotency/idempotency_test.go) [languages](https://github.com/ashwingopalsamy/llms-for-backend/blob/main/code/rust/intent_key/src/lib.rs). A ledger and a runtime that disagree on one byte of the key will apply a payment twice.

That leaves the case this series has been heading toward since part 1: an agent that is allowed to move money. [Part 6](06-securing-an-agent-that-can-move-money.md) builds the policy layer in Go that decides which of the model's proposed payments actually run.
