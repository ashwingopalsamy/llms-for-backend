---
title: "What a language model computes"
series: "LLMs for backend engineers"
part: 1
---

# What a language model computes

I build payment systems. At Pismo, a Visa company, I write the Go services that take card authorizations off the network. The network expects an answer within about two seconds, and the one mistake that must never happen is charging someone twice.

In the last two years, payment companies have started publishing servers that let AI models call their APIs. PayPal, Stripe and Adyen each have one, and [part 3](03-the-ambiguous-write.md) reads their code. A model is becoming one of the clients that call systems like mine. Before I trust a client, I want to know what it is. Does it give the same answer twice? Does it remember the last request? How can it be wrong?

Articles about language models answered these loosely, so I built one and looked inside.

## go-tiny-gpt

[go-tiny-gpt](https://github.com/ashwingopalsamy/go-tiny-gpt) is a GPT I wrote in Go, using only the standard library. It is about 2,200 lines, with no machine learning framework underneath, so every step is code you can read. It has 809,856 adjustable numbers and trained in 52 minutes on an ordinary 4-core CPU. The models behind ChatGPT or Claude have billions of parameters, thousands of times more, but they are built from the same parts, which is what makes a small one worth studying.

A small model is only useful if it is a correct one, so I checked it against PyTorch, the framework most models are built with. Given the same weights and the same input, the two produce the same outputs and gradients to about 15 significant digits, and the same weights after 20 training steps to about 12 ([the comparison](https://github.com/ashwingopalsamy/go-tiny-gpt#correctness-in-three-layers)).

It learned from [Tiny Shakespeare](https://karpathy.github.io/2015/05/21/rnn-effectiveness/), 1.1 million characters of Shakespeare's plays that Andrej Karpathy collected in 2015 for small experiments like this one. The text is small enough to train on in under an hour, and regular enough that you can see what was learned. Given the start `ROMEO:`, the trained model writes this:

```text
ROMEO:
Marry, thou go win perfect to the great choose.

MERCUTIO:
You must see the mean o'er love a wear breast!
```

It has learned the shape of a play: names in capitals, a colon, lines of verse, mostly real words. It has learned no meaning. This post takes that machine apart in the order it works: how text becomes numbers, how numbers become a guess at the next character, how training improves the guess, and how the model uses the text before it. Every number below was produced by go-tiny-gpt or by the small Go programs in this series' [`code/`](https://github.com/ashwingopalsamy/llms-for-backend/blob/main/code) folder.

## Text becomes numbers

A model can only do arithmetic, so the first step is turning text into numbers. The text is cut into pieces, and each piece gets a number. The pieces are called **tokens**, a word borrowed from compilers, where a lexer cuts source code into tokens before the parser reads them ([lexical analysis](https://en.wikipedia.org/wiki/Lexical_analysis)).

The list of every token a model knows is its **vocabulary**, and a token's position in that list is its **id**. go-tiny-gpt uses the simplest choice: one token per character. Tiny Shakespeare contains exactly 65 different characters (26 lowercase letters, 26 capitals, space, newline, 10 punctuation marks and the digit 3), so the vocabulary has 65 tokens, with ids 0 to 64. Type below to see your text the way the model sees it.

![Animation: the text "To be, or not" splits into 13 characters, each gets its id (T is 32, o is 53, space is 1), and each id becomes a column of learned numbers. The first 8 of 128 numbers are shown.](../figures/09-tokens.svg)

Large models cut text into pieces of words instead, from vocabularies of tens of thousands to a few hundred thousand entries ([what tokens are](https://help.openai.com/en/articles/4936856-what-are-tokens-and-how-to-count-them)). Single characters make text long, because every letter is a separate step. Whole words make the vocabulary huge and leave no way to spell a word the model has never seen. Pieces of words sit between the two. The usual method, byte pair encoding, starts from single characters and repeatedly merges the most frequent neighbouring pair into a new token ([Sennrich et al., 2015](https://arxiv.org/abs/1508.07909)).

This is also why you pay per token. The model does a fixed amount of work for every token it reads or writes, so providers price by the token: [Anthropic's price list](https://platform.claude.com/docs/en/about-claude/pricing), for example, is in dollars per million input and output tokens.

## The model's answer is a probability for every token

Give go-tiny-gpt the text `To be, or not to b`. It answers with 65 numbers, one for each token in its vocabulary. Each is the probability that this token comes next, and together they add up to 1.

![Bar chart of next-character probabilities after "To be, or not to b": e 76.9%, r 6.7%, o 4.3%](../figures/01-next-letter.svg)

`e` gets 76.9%, `r` 6.7%, `o` 4.3%, and every other character a little. That is all a language model computes: the probability of each possible next token, given the text so far.

To write text, the program around the model picks one token, appends it to the text and asks again. Picking at random in proportion to the probabilities is called **sampling**, so `e` is picked about 77 times in 100. Each new token is one more run of the model.

This answers two of the questions I started with, for every model behind an API:

- **Same input, same probabilities.** When the same prompt gets different answers, the difference comes from sampling. Some variation can remain even without sampling, because the order of floating-point operations depends on how the provider batches requests ([Thinking Machines, 2025](https://thinkingmachines.ai/blog/defeating-nondeterminism-in-llm-inference/)).
- **No memory between calls.** The model's only input is the text it is given, so each request carries the whole conversation again. [Prompt caching](https://platform.claude.com/docs/en/build-with-claude/prompt-caching) makes the repeated part cheaper, not free.

It also explains why long answers are slow: every output token is another run of the model.

## Temperature reshapes the probabilities

The probabilities come from one number per token that the model computes first, its **score**. A higher score means more likely. A function called **softmax** turns the scores into probabilities: raise $e$ to the power of each score, then divide each result by the total, so they add up to 1.

$$p_i = \frac{e^{z_i}}{\sum_j e^{z_j}}$$

Here $z_i$ is token $i$'s score and $p_i$ its probability.

Most APIs let you set the **temperature**, and this is where it acts: every score is divided by it before softmax. Below 1, the gaps between scores grow and the likely tokens take more of the probability. Above 1, the gaps shrink and the probability spreads out. Temperature 0 means always pick the most likely token. Move the slider and draw some samples to see it on go-tiny-gpt's real scores.

![Animated bar chart of the next character after "To be, or not to b" at temperatures 0.5, 1.0 and 1.5: e gets 98.4%, 76.9% and 53.7%. The still frame shows temperature 1.0.](../figures/10-sampling.svg)

`e` gets 98.4% at temperature 0.5, 76.9% at 1.0 and 53.7% at 1.5. The Romeo sample above used 0.8.

## Each id becomes a row of numbers

Between the ids going in and the scores coming out, the model computes. It can't compute with the ids themselves, because an id is only a label: 53 is not more of anything than 32. So each id picks a row of 128 numbers, its **embedding**, and everything after works on those. The numbers start random. Training makes them useful.

Both `o`s in `To be, or not` get id 53 and the same embedding. What tells them apart is their position and the text around them, which comes later, from attention.

## Training: measuring how wrong, then moving every number

The embeddings and every other adjustable number in the model are its **parameters**: the 809,856 mentioned above. **Training** runs the model over the text, measures how wrong its probabilities were, nudges every parameter to make them a little less wrong, and repeats thousands of times. That needs two things: one number for how wrong the model is, and for each parameter, which way to move it.

### Loss: one number for how wrong

At each position in the text, look at the probability the model gave to the character that actually came next. The **loss** at that position is minus the natural logarithm of that probability. A sure and correct guess costs 0. A guess of 20% costs 1.61. A confident wrong guess costs a lot, because the logarithm of a small number is very negative. Averaged over all positions, this is the **cross-entropy loss**:

$$\text{loss} = -\frac{1}{N}\sum_{t=1}^{N} \ln p(x_t \mid x_{<t})$$

$N$ is the number of positions and $p(x_t \mid x_{<t})$ is the probability given to the true character $x_t$ after the text before it.

<!-- widget: loss -->

A loss only means something next to a baseline, and it has to be measured on text the model never trained on, or memorizing would look like learning. go-tiny-gpt keeps the last 10% of Tiny Shakespeare aside for this. Two baselines need no neural network:

- **Guessing uniformly:** $1/65$ for every character, a loss of $\ln 65 \approx 4.174$.
- **Counting pairs:** predict from how often each character followed each other character in the training text. This is a **bigram model**. Its loss is 2.482.

After 6,000 training steps go-tiny-gpt reaches 1.589. On average the right next character gets $e^{-1.589} \approx 20\%$, against 1.5% for a uniform guess.

![Horizontal bars of held-out loss: uniform 4.174, no attention 2.491, bigram 2.482, step 1,000 2.025, step 3,000 1.746, step 6,000 1.589](../figures/02-loss-ladder.svg)

One more baseline keeps this honest. A careful counter that looks five characters back, a 6-gram model with Kneser-Ney smoothing, scores 1.558, slightly better than go-tiny-gpt. Scored so that every character has at least 32 characters of text before it, go-tiny-gpt gets 1.553 and the two tie ([the measurement](https://github.com/ashwingopalsamy/go-tiny-gpt#where-the-gpt-stands-against-counting)). At this size, a transformer does about as well as good counting. The difference is in how they use the past: the counter gets worse beyond five characters, because longer strings are too rare in 1 MB of text to count, while go-tiny-gpt keeps improving up to about twelve. Large models are where learning pulls far ahead of counting.

### Gradients: which way to move each number

A parameter's **gradient** is how much the loss changes when that parameter increases slightly. Training moves every parameter a small step against its gradient, which lowers the loss. This is **gradient descent**.

Measuring each gradient by nudging one parameter at a time would take 809,856 runs of the model per step. **Backpropagation** gets them all in two passes. The forward pass computes the result. The backward pass walks the calculation in reverse and, at each step, applies the chain rule, the calculus rule for the derivative of a function inside another function ([3Blue1Brown's lesson](https://www.3blue1brown.com/lessons/backpropagation)).

The smallest example is $y = a \cdot a + a$ at $a = 3$. Step through it:

![Animation: values flow forward through the graph a → m = a·a → y = m + a, then gradients flow back from y, and the three paths into a add up to 7](../figures/15-backprop.svg)

Forward: $m = a \cdot a = 9$, then $y = m + a = 12$. Backward: $y$ starts with gradient 1. Addition passes it unchanged to $m$ and to $a$. Multiplication sends each input the other input's value times the gradient that arrived, so each use of $a$ inside $m$ gets $3 \times 1 = 3$. $a$ collects $1 + 3 + 3 = 7$, which matches $dy/da = 2a + 1$.

In Go, each operation records its inputs and a function that sends the gradient back to them ([`code/autograd`](https://github.com/ashwingopalsamy/llms-for-backend/blob/main/code/autograd/autograd.go), the same design as Karpathy's [micrograd](https://github.com/karpathy/micrograd)):

```go
// Mul returns a * b. d(ab)/da = b and d(ab)/db = a.
func Mul(a, b *Value) *Value {
	out := &Value{Data: a.Data * b.Data, parents: []*Value{a, b}}
	out.backward = func() {
		a.Grad += b.Data * out.Grad
		b.Grad += a.Data * out.Grad
	}
	return out
}
```

The `+=` is the whole trick. A value used three times receives three contributions, and they must add up. With `=`, each arriving gradient overwrites the last and the example gives 3 instead of 7. The [tests](https://github.com/ashwingopalsamy/llms-for-backend/blob/main/code/autograd/autograd_test.go) catch that by comparing every gradient with a direct measurement, $\big(f(a+h) - f(a-h)\big)/2h$ for a small $h$.

The backward pass costs about twice the forward pass, so a training step costs about three runs of the model. That is why training a large model costs so much more than using it: about $6N$ operations per token for a model with $N$ parameters, against $2N$ to run it ([Kaplan et al., 2020, section 2.1](https://arxiv.org/abs/2001.08361)).

Here is the whole run, 6,000 steps in 52 minutes. Hover to read the loss at any step.

![Held-out loss by training step, falling from about 4.2 below the bigram line at 2.482 and reaching 1.589 at step 6,000](../figures/03-loss-curve.svg)

At the end the loss is 1.380 on the training text and 1.589 on held-out text. The gap means the model has started to memorize its training text.

## Attention: using the text that came before

The bigram model sees one character back, and the first `o` in `To be, or not` looks the same to it as the second. **Attention** is the part that lets each position use the text before it: up to 64 characters in go-tiny-gpt, its **context length**. Large models have contexts of hundreds of thousands of tokens, and this is the mechanism that reads them ([Vaswani et al., 2017](https://arxiv.org/abs/1706.03762)).

At each position, attention takes a weighted average of information from that position and every earlier one. Each position computes three rows of numbers from its own embedding: a **query** (what it is looking for), a **key** (what it offers) and a **value** (what it passes on). The weight position $t$ gives position $s$ is how well $t$'s query matches $s$'s key, turned into probabilities by the same softmax as before:

$$w_{t,s} = \frac{\exp(q_t \cdot k_s / \sqrt{d})}{\sum_{s' \le t} \exp(q_t \cdot k_{s'} / \sqrt{d})}, \qquad s \le t$$

$q_t \cdot k_s$ multiplies the two rows entry by entry and adds the results, and $d$ is their length. The condition $s \le t$ is the **causal mask**: a position can only look back. That is what lets one 64-character sample train 64 predictions at once without any of them seeing its answer ([an illustrated walk-through](https://jalammar.github.io/illustrated-transformer/), [3Blue1Brown on attention](https://www.3blue1brown.com/lessons/attention)).

go-tiny-gpt has four **layers**, each a round of attention followed by more computation, and four attention **heads** per layer, each a separate attention with its own parameters. Pick a character and a head to see where it looks:

![Animation sweeping across "To be, or not to be: that is the question.": for each position, arcs show where two heads put their weight. Layer 0 head 1 reaches a few characters back; layer 1 head 2 sends a thick arc to the first character at every position, carrying 40 to 80% of its weight.](../figures/11-attention.svg)

Measured over the held-out text, most heads look 2 to 5 characters back on average, about what spelling a word needs. One is different: layer 1, head 2 puts 12.6 times its fair share of attention on newlines and looks about 10 characters back. In a play, the start of a line is where a speaker's name or a verse line begins, so a head that finds it is useful. In the sentence above, which has no newline, it settles on the first character instead ([per-head measurements](https://github.com/ashwingopalsamy/go-tiny-gpt#what-the-attention-heads-do)).

## What each part is worth

To see what a part does, remove it and train again. Each row below trains the model for 800 steps with one part removed, three times with different random starts, and reports the average ([the runs](https://github.com/ashwingopalsamy/go-tiny-gpt#what-each-piece-is-worth)). Three parts appear here that this post has not covered:

- **Position embeddings** tell the model where each character sits.
- **LayerNorm** rescales each position's numbers between layers, which keeps training stable.
- **Residual connections** add each layer's output to its input instead of replacing it, so the signal and its gradient reach every layer directly.

| Variant | Loss at step 800 | Change |
|---|---|---|
| Full model, 4 heads per layer | 2.123 | |
| One head instead of four | 2.090 | −0.03 |
| No position embeddings | 2.230 | +0.11 |
| No LayerNorm | 2.418 | +0.30 |
| No attention | 2.491 | +0.37 |
| No residual connections | 3.348 | +1.23 |

Without attention the model scores 2.491, the same as counting pairs (2.482). That is the point of attention in one number: take it away and each position sees only its own character. Without residual connections it falls to 3.348, the score of predicting letter frequencies with no context at all. One head beating four held on all three seeds, but only at 800 steps of this small model.

## The big models are this, scaled up

The models behind an API have billions of parameters, pieces of words for tokens, and far longer contexts. They start the same way: trained to lower cross-entropy loss with backpropagation, over very large amounts of text ([how models are trained, not programmed](https://www.anthropic.com/research/tracing-thoughts-language-model)).

Then they are trained further on conversations and on examples of using tools. This is **post-training**, and it is where chat and tool calls come from. When a model "calls a tool", it is still doing what go-tiny-gpt does: writing the next token, again and again. The tokens it writes happen to form a request in a format it was trained on, and the software around it turns that text into a call to your code.

So the client I was worried about is a function that writes probable text, run in a loop, with no memory except the text it is handed. [Part 2](02-a-tool-call-is-an-untrusted-request.md) takes that client and treats it the way a backend engineer treats any other: as a request from a client you don't control.

## Run it yourself

```bash
git clone https://github.com/ashwingopalsamy/llms-for-backend
cd llms-for-backend/code && go test ./autograd/ ./bigram/ ./attention/ -v
```

[go-tiny-gpt's README](https://github.com/ashwingopalsamy/go-tiny-gpt) explains every layer and has the commands that train it, sample from it and produce each measurement above.
