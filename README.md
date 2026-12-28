<p align="center"><img src="assets/banner.svg" alt="LLMs for backend engineers" width="760"></p>

A series for engineers who build backend and payments systems and want to understand language models and agents from zero. Every number comes from code in this repo or a linked primary source, and every figure is generated from those numbers.

Read the series on [ashwingopalsamy.in](https://ashwingopalsamy.in/blog/series/llms-for-backend-engineers/), or as Markdown in `posts/` below.

<p align="center"><img src="figures/12-retry-race.svg" alt="Animation: the ledger commits a payment, the response is lost and the runtime retries. Without a key the ledger writes twice; with a key derived from the payment it writes once" width="760"></p>

## Read it in order

1. [**What a language model computes**](posts/01-what-a-language-model-computes.md): a model you can train on a CPU, from next-letter odds to attention heads.
2. [**A tool call is an untrusted request**](posts/02-a-tool-call-is-an-untrusted-request.md): what 12 agent frameworks do after a tool call fails.
3. [**The ambiguous write**](posts/03-the-ambiguous-write.md): keying agent tool calls that move money, with exact duplicate rates.
4. [**What AI already does to backend work**](posts/04-what-ai-already-does-to-backend-work.md): time horizons, controlled studies, surveys and jobs data.
5. [**Where this is heading, and what to learn**](posts/05-where-this-is-heading-and-what-to-learn.md): cost and capability trends, risk lists, protocols, a learning list.
6. [**Securing an agent that can move money**](posts/06-securing-an-agent-that-can-move-money.md): a policy layer between the model and the payment tool.

Code per part: `autograd`, `bigram`, `attention` and [go-tiny-gpt](https://github.com/ashwingopalsamy/go-tiny-gpt) (1), `toolcall` (2), `idempotency`, `probe`, `rust/intent_key` (3), `figures/data` (4), `guard` (6). Eight figures are animated SVGs; with motion off they show a complete still.

## Run everything

Go 1.24 or later, standard library only. Rust stable for the key's twin, no dependencies.

```sh
cd code && go test ./...
cd code/rust/intent_key && cargo test
python3 figures/make.py         # regenerate the static SVG figures
python3 figures/animate.py      # regenerate the animated SVG figures (09 to 16)
python3 figures/png.py          # PNG copies (needs: pip install cairosvg)
python3 site/build.py           # reading pages in site/out (needs: pip install markdown pygments)
```

The Go examples print the numbers quoted in the posts, so `go test` fails if any of them drift.

## Measure a real model (free with Ollama)

```sh
ollama pull qwen2.5:7b
cd code && go run ./cmd/probe -base http://localhost:11434/v1 -model qwen2.5:7b -n 30 > qwen.jsonl
```

The summary on stderr is the result post 3 says is missing: how often a model calls a payment tool again after an ambiguous error, and whether it reuses its idempotency key.

Layout: `posts/` the posts, `code/` the Go packages and the Rust crate, `figures/` the figure generator, its input data and the output, `site/` the reading-page builder (light and dark themes, an accent that follows the local time of day, interactive figures for temperature and backpropagation), `SOURCES.md` every outside source with what it's cited for.

## Licence

Code: MIT (`LICENSE`). The posts and figures are not covered by it. The Geist fonts in `site/assets` are under the SIL Open Font License, and `figures/data/metr_th11.csv` is data published by METR.
