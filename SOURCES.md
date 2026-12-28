# Sources

Each source with what it is cited for. Pages were read in December 2026; code is pinned to the commit shown.

## Measured in this repository and go-tiny-gpt

- go-tiny-gpt run, seed 1337, 6,000 steps, 51 minutes on 4 CPU cores: validation loss 1.589, bigram baseline 2.482, uniform 4.174; ablation table at 800 steps; attention statistics. https://github.com/ashwingopalsamy/go-tiny-gpt (README "Results", `runs/`). Figure data copied to `figures/data/`.
- Next-character probabilities and attention weights: extracted from the go-tiny-gpt checkpoint `runs/shakespeare.gob`; saved as `figures/data/nexttok.json` and `figures/data/attn.json`.
- Duplicate rates for three keying policies: `code/idempotency`, `Example` and `Example_recallSweep`, exact; checked against 200,000-payment simulations in `TestExactMatchesSimulation`.
- Shared key vector `idk1_ae7c78ac895d5e3db19af0b3efbb1ea4` (tool, account, entry, invoice): `code/idempotency` and `code/rust/intent_key` tests; recomputed independently in Python.
- Single-attempt numbers (no key and key per call both 10.39% applied twice at re-call 0.5): `Exact` with `Agent{Attempts: 1, Recall: 0.5, Recalls: 2}`.

## Part 1

- nanoGPT shakespeare_char best validation loss 1.4697 on one A100 in about 3 minutes (6 layers, width 384, 256-character context). https://github.com/karpathy/nanoGPT
- micrograd, a tiny scalar-valued autograd engine (prior art for the autograd package). https://github.com/karpathy/micrograd
- Nondeterminism in hosted inference from batch-size-dependent kernels. Thinking Machines, "Defeating Nondeterminism in LLM Inference", Sep 10, 2025. https://thinkingmachines.ai/blog/defeating-nondeterminism-in-llm-inference/
- Training compute about 6N per token, forward about 2N. Kaplan et al., "Scaling Laws for Neural Language Models", section 2.1. https://arxiv.org/abs/2001.08361
- Attention and scaled dot products. Vaswani et al., "Attention Is All You Need". https://arxiv.org/abs/1706.03762
- Attention sinks. Xiao et al., "Efficient Streaming Language Models with Attention Sinks". https://arxiv.org/abs/2309.17453
- Hugging Face tokenizers: Rust is the "original implementation", with Python and Node.js bindings. https://github.com/huggingface/tokenizers
- tiktoken's core BPE in Rust (`CoreBPE`). https://github.com/openai/tiktoken/blob/main/src/lib.rs
- candle, "Minimalist ML framework for Rust". https://github.com/huggingface/candle
- mistral.rs, Rust inference engine. https://github.com/EricLBuehler/mistral.rs
- Codex CLI rewrite in Rust, announced May 30, 2025. https://github.com/openai/codex/discussions/1174
- text-generation-inference archived Mar 21, 2026, maintenance mode. https://github.com/huggingface/text-generation-inference
- Ollama is a Go module. https://github.com/ollama/ollama/blob/main/go.mod
- Official MCP Go SDK, "Maintained in collaboration with Google". https://github.com/modelcontextprotocol/go-sdk

## Part 2

- Qwen2.5 tool calls between `<tool_call>` tags. https://qwen.readthedocs.io/en/v2.5/framework/function_call.html
- MCP tools page: clients "MUST consider tool annotations to be untrusted unless they come from trusted servers". https://modelcontextprotocol.io/specification/2026-07-28/server/tools
- Tool annotation defaults (readOnlyHint false, destructiveHint true, idempotentHint false, openWorldHint true). https://blog.modelcontextprotocol.io/posts/2026-03-16-tool-annotations/
- Framework audit, pinned commits (links in the post's table): modelcontextprotocol/modelcontextprotocol f440e1ea5997; python-sdk 643f5e9242b1 (`src/mcp/shared/exceptions.py:58`); go-sdk 24481733f387; typescript-sdk afbf9de83032; openai-agents-python f6a4ffba148f (`src/agents/mcp/server.py:976`); langgraph 288f4046d72b (`RetryPolicy` in `libs/langgraph/langgraph/types.py`); adk-python 5b3096eb30ee (`src/google/adk/apps/_configs.py:33-35`); vercel/ai 2c6308e770ac (`packages/mcp`); pydantic-ai d67c89c84666 (`pydantic_ai_slim/pydantic_ai/mcp.py:986`); semantic-kernel 6a592c298bfb; anthropic-sdk-go 42de6854648e (`internal/requestconfig/requestconfig.go:179`); openai-go 4054736cf743.
- Go net/http treats requests with Idempotency-Key or X-Idempotency-Key as replayable; a zero-length value marks the request idempotent without sending the header. https://pkg.go.dev/net/http#Transport (code: `isReplayable` in https://go.dev/src/net/http/request.go)
- `NewRequest` sets `GetBody` for bytes and strings readers. https://pkg.go.dev/net/http#NewRequestWithContext
- encoding/json v1 vs v2: case-insensitive matching and duplicate names allowed in v1, rejected by default in v2. https://pkg.go.dev/encoding/json/v2
- Provider-side conversation state, `previous_response_id`. https://platform.openai.com/docs/api-reference/responses/create
- Thorsten Ball, "How to Build an Agent" (prior art: a code-editing agent in Go in under 400 lines). https://ampcode.com/notes/how-to-build-an-agent

## Part 3

- ISO 8583 message types, reversal 0400/0420, fourth MTI digit (0 acquirer, 1 acquirer repeat, 2 issuer, 3 issuer repeat), data elements 7, 11, 37 and 90. https://en.wikipedia.org/wiki/ISO_8583.
- Payment MCP audit, pinned commits (links in the post's table): paypal/agent-toolkit a3aa963 (`typescript/src/shared/client.ts:123`); Adyen/adyen-mcp 5a54794; razorpay/razorpay-mcp-server 1802381 (`pkg/razorpay/refunds.go:48-53`); coinbase/agentkit 0d52c8d; globalpayments/mcp-server f177cbe; stripe/ai 72d20b9; Modern-Treasury/modern-treasury-node 0e5e997; dodopayments/dodopayments-node db8e6c5; sergeiledvanov/mcp-wise 1dced21; square/square-mcp-server 8b90c15; cashfree/cashfree-mcp 04a6278 (`x-idempotency-key` in `src/openapi/openapi-PG.json`); juspay/juspay-mcp 1458b48 (`juspay_mcp/api_schema/refund.py:12`).
- Stripe's agent-toolkit and `@stripe/mcp` packages retired (README, final packages commit a3196df, Nov 4, 2026). https://github.com/stripe/ai
- stripe-node v17.5.0: `maxNetworkRetries` defaults to 2 (`src/stripe.core.ts:126-130`); a random `stripe-node-retry-` key is generated when retries are allowed (`src/RequestSender.ts:321-325`). https://github.com/stripe/stripe-node/tree/v17.5.0
- PayPal returns "the latest status of the previous request that used that same header" for a repeated PayPal-Request-Id. https://developer.paypal.com/api/rest/reference/idempotency/
- Stripe idempotency: keys removed after at least 24 hours (API v1); parameters compared on reuse. https://docs.stripe.com/api/idempotent_requests
- camt.053 `Ntry/AcctSvcrRef`, optional, "The reference assigned to the entry by the account servicer"; batch entries carry per-transaction `NtryDtls/TxDtls` with `EndToEndId` and other references. https://docs.mambupayments.com/docs/camt053-xsd-business-logic
- IETF draft-ietf-httpapi-idempotency-key-header-09, section 2.7: 400 missing key, 409 concurrent, 422 reuse with different payload. https://datatracker.ietf.org/doc/html/draft-ietf-httpapi-idempotency-key-header-09
- AWS client tokens. "Making retries safe with idempotent APIs". https://aws.amazon.com/builders-library/making-retries-safe-with-idempotent-APIs/
- Jittered backoff; full jitter favoured. Marc Brooker. https://aws.amazon.com/blogs/architecture/exponential-backoff-and-jitter/
- Verify before retry: Mansoor, Phadke, Rana, "Verified Tool Calls Improve LLM Agent Reliability Under Non-Atomic Failures", one model (Gemini Flash-Lite, temperature 0, section 4.6), simulated faults; duplicate rates in section 6.2. https://arxiv.org/abs/2608.02645

## Parts 4 and 5

Every outside link in posts 04 and 05, checked against the page itself on Dec 12, 2026. Figure 13 uses METR's TH1.1 data file, copied to `figures/data/metr_th11.csv` (26 models; file last updated 2026-09-08).

- 93 software developers experienced in Python: https://openai.com/index/introducing-swe-bench-verified/
- a 5 to 10% error rate in the benchmark: https://epoch.ai/benchmarks/swe-bench-verified
- METR, March 2025: https://metr.org/blog/2025-03-19-measuring-ai-ability-to-complete-long-tasks/
- last updated on 2026-09-08: https://metr.org/time%2Dhorizons/
- data file: https://metr.org/assets/benchmark_results_1_1.yaml
- January 2026: https://metr.org/blog/2026-1-29-time-horizon-1-1
- Q4 2026 update: https://metr.org/blog/2026-11-20-q4-2026-capability-update/
- Peng et al.: https://arxiv.org/abs/2302.06590
- METR: https://metr.org/blog/2025-07-10-early-2025-ai-experienced-os-dev-study/
- METR: https://metr.org/blog/2026-02-24-uplift-update/
- 2025 survey: https://survey.stackoverflow.co/2025/ai
- 2026 survey: https://stackoverflow.blog/2026/10/06/the-results-of-the-2026-developer-survey-are-here/
- n = 14,304: https://survey.stackoverflow.co/2026/ai
- 2026-08-12: https://digitaleconomy.stanford.edu/news/canariesaug26/
- paper: https://digitaleconomy.stanford.edu/app/uploads/2026/08/Canaries_August2026.pdf
- 81.70530 on 2026-11-13: https://fred.stlouisfed.org/graph/?g=1ZAja
- software development study: https://www.anthropic.com/research/impact-software-development
- March 2026 report: https://www.anthropic.com/research/economic-index-march-2026-report
- 9x and 900x per year: https://epoch.ai/data-insights/llm-inference-price-trends
- The plunging price of thought: https://epoch.ai/publications/the-plunging-price-of-thought
- 2025: https://genai.owasp.org/llmrisk/llm062025-excessive-agency/
- 2026: https://raw.githubusercontent.com/GenAI-Security-Project/GenAI-LLM-Top10/main/README.md
- Top 10 for Agentic Applications: https://genai.owasp.org/2025-12-09/owasp-top-10-for-agentic-applications-the-benchmark-for-agentic-security-in-the-age-of-autonomous-ai/
- lethal trifecta: https://simonwillison.net/2025/Jun/16/the-lethal-trifecta/
- MCP blog: https://blog.modelcontextprotocol.io/posts/2025-12-09-mcp-joins-agentic-ai-foundation/
- specification: https://modelcontextprotocol.io/specification/latest
- Agent2Agent (A2A): https://developers.googleblog.com/en/a2a-a-new-era-of-agent-interoperability/
- Agent Payments Protocol (AP2): https://cloud.google.com/blog/products/ai-machine-learning/announcing-agents-to-payments-ap2-protocol
- Agentic Commerce Protocol (ACP): https://stripe.com/newsroom/news/stripe-openai-instant-checkout
- official Go SDK: https://github.com/modelcontextprotocol/go-sdk
- Ollama: https://github.com/ollama/ollama/blob/main/go.mod
- `tokenizers`: https://github.com/huggingface/tokenizers
- `tiktoken`: https://github.com/openai/tiktoken/blob/main/src/lib.rs

Could not verify, so not used: the current top SWE-bench score, and an older software-developer employment figure attributed to the first version of the Canaries paper.

## Part 6
Outside links in post 06 (all also used in parts 4-5 and checked there). Code: `code/guard`, `go test ./guard/`.
- the lethal trifecta: https://simonwillison.net/2025/Jun/16/the-lethal-trifecta/
- defines Excessive Agency: https://genai.owasp.org/llmrisk/llm062025-excessive-agency/
- announcement: https://cloud.google.com/blog/products/ai-machine-learning/announcing-agents-to-payments-ap2-protocol
- announcement: https://stripe.com/newsroom/news/stripe-openai-instant-checkout
- METR: https://metr.org/blog/2025-07-10-early-2025-ai-experienced-os-dev-study/
- survey: https://survey.stackoverflow.co/2025/ai
