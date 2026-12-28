---
title: "What AI already does to backend work, by the evidence"
series: "LLMs for backend engineers"
part: 4
---

# What AI already does to backend work, by the evidence

I started this series to understand the client calling my payment APIs. Understanding it raised a second question I can't avoid as someone who writes backend code for a living: how much of my own work can this thing already do?

Opinions on that are everywhere, and most are loud. I wanted measurements, so this part uses only those. A **coding agent** is the agent from [part 2](02-a-tool-call-is-an-untrusted-request.md) with tools for code: it reads files, edits them and runs tests, in a loop. Five questions about coding agents have real data behind them, and each needs a different kind of study:

1. How long a task can a model finish on its own?
2. Does it make developers faster?
3. Do developers trust what it writes?
4. Is it changing who gets hired?
5. What work do people actually hand to it?

They don't all point the same way, and the places where they disagree turned out to be the most useful part.

## How long a task can a model finish on its own?

The usual way to score a model is a **benchmark**: a fixed set of tasks, scored by **pass rate**, the share of tasks a model solves. Once the best models pass most of the set, [the number stops moving](https://openai.com/index/why-we-no-longer-evaluate-swe-bench-verified/).

SWE-bench Verified is a widely cited coding benchmark: 500 real GitHub issues from Python repositories, screened by [93 software developers experienced in Python](https://openai.com/index/introducing-swe-bench-verified/). At its launch in August 2024, the best result was GPT-4o resolving 33.2% of them. The research group Epoch AI later estimated [a 5 to 10% error rate in the benchmark](https://epoch.ai/benchmarks/swe-bench-verified) and labels it "Flawed". A pass rate also says nothing about how big the tasks were, and size is what matters when you decide what to hand over.

METR, a research group that evaluates AI models, measures task length instead:

1. Give a set of tasks to skilled humans and record how long each takes.
2. Give the same tasks to the model and record which it completes.
3. Find the human task length at which the model succeeds half the time.

That length is the model's **50% time horizon** ([METR, March 2025](https://metr.org/blog/2025-03-19-measuring-ai-ability-to-complete-long-tasks/)). A model with a one-hour horizon completes about half of the tasks that take a skilled person an hour, more of the shorter ones and fewer of the longer ones.

It works like p50 latency, the median: one point that summarizes a distribution, and [it says nothing about the tail](https://brooker.co.za/blog/2021/04/19/latency/). A 50% success rate is a coin flip, so the horizon shows the trend in capability, not which tasks you can hand over today.

The horizon has grown steadily for seven years. The chart plots every model in METR's published data file for its Time Horizon 1.1 (TH1.1) task suite, the set of tasks its measurements use. The file was [last updated on 2026-09-08](https://metr.org/time%2Dhorizons/) and METR says it "is no longer actively updated". The values come from the [data file](https://metr.org/assets/benchmark_results_1_1.yaml).

Each value comes with a **95% interval**: the range that METR's statistics say contains the true value with 95% confidence. The vertical axis is logarithmic: each step up multiplies the task length by the same factor, so a quantity that doubles at a steady pace draws a straight line.

![Animated chart of METR's 50% time horizon for 26 models, from METR's TH1.1 data file (last updated 2026-09-08). Horizontal axis: model release date, February 2019 to April 2026. Vertical axis: task length in human minutes on a log scale, from 1 second to 40 hours. Points appear in release order with their 95% confidence intervals: GPT-2 at 0.05 minutes (February 2019), GPT-4 at 3.99 minutes (March 2023), Claude 3.7 Sonnet at 60.39 minutes (February 2025), GPT-5 at 203.01 minutes (August 2025), Claude Opus 4.6 at 718.81 minutes (February 2026) and Claude Mythos Preview (early) at 1044.78 minutes (April 2026). The points lie close to a straight line, which on a log scale means a steady doubling time.](../figures/13-time-horizon.svg)

The straight line is my least-squares fit to all 26 points, the line that minimizes the squared distances to the points, with every point counted equally. It doubles every 177 days. METR's own fit, below, leaves out the Mythos point and comes to 188.

A few rows from the [file](https://metr.org/assets/benchmark_results_1_1.yaml):

| Model | Release date | 50% horizon (minutes) | 95% interval (minutes) |
|---|---|---|---|
| GPT-2 | 2019-02-14 | 0.05 | 0.01 to 0.14 |
| GPT-4 | 2023-03-14 | 3.99 | 1.93 to 8.00 |
| Claude 3.7 Sonnet | 2025-02-24 | 60.39 | 33.01 to 104.23 |
| GPT-5 | 2025-08-07 | 203.01 | 112.64 to 405.55 |
| Claude Opus 4.6 | 2026-02-05 | 718.81 | 316.69 to 3633.79 |
| Claude Mythos Preview (early) | 2026-04-07 | 1044.78 | 508.88 to 3304.26 |

GPT-2's 0.05 minutes is three seconds. Claude Mythos Preview's 1044.78 minutes is about 17 and a half hours. The intervals on the newest rows are wide: Claude Opus 4.6 could be anywhere from about 5 hours to about 60. The suite has few tasks long enough to pin those models down.

The file also carries METR's fitted **doubling times**, the days it takes the horizon to double: [187.778 days](https://metr.org/assets/benchmark_results_1_1.yaml) over the whole period, and 128.744 days (95% interval 104.428 to 158.012) from 2023 on. A comment in the file says the fit "excludes points with central estimate p50 > 16 hrs", so the Mythos point is drawn on the chart and left out of that fit.

These numbers moved as the method changed. METR's [March 2025 post](https://metr.org/blog/2025-03-19-measuring-ai-ability-to-complete-long-tasks/) reported "a doubling time of around 7 months" over six years, with Claude 3.7 Sonnet at "approximately one hour". In [January 2026](https://metr.org/blog/2026-1-29-time-horizon-1-1) METR grew the suite from 170 to 228 tasks and the long tasks (8 hours or more for a human) from 14 to 31. The whole-period doubling stayed at 196 days. Since 2023 it was 131 days, and since 2024, 89 days. Some per-model values in that post differ from the later file: Claude Opus 4.5 is 320 minutes in the post and 292.99 in the file. The chart uses the file.

Late in 2026 the old tasks ran out. In its [Q4 2026 update](https://metr.org/blog/2026-11-20-q4-2026-capability-update/), dated 2026-11-20, METR wrote: "Within a year, models had saturated the TH1.1 suite, which includes tasks up to 30 hours." It built a new suite, TH2, and reported:

- "Current public frontier models have an estimated time horizon of up to 27 hours on the verifiable subset of our TH2 tasks."
- Time horizons "are doubling roughly every 3.61 months (95% CI 2.08-4.94), or 110 days", "similar to the previous TH1.1 doubling trend of 105 days."
- On the TH2 verifiable tasks alone, the doubling time is 1.65 months, which "could be taken as evidence of an acceleration", though METR says "we are not sure what the cause" is.

The 105 days in that post and the 128.744 days in the data file are fits over different windows, so they don't contradict each other. METR's per-model TH2 values are only in its figures, which I could not extract, so my chart stops at the TH1.1 file.

The headline figure is on the **verifiable** subset: tasks where success can be checked automatically. METR also writes that it is "uncertain about the comparability of our baseliners to AI R&D lab employees". The baseliners are the humans whose times define each task's length, so those times carry their own error.

## Does it make developers faster?

A time horizon measures the model alone, on tasks built to be measured. Whether a person with the model gets their work done sooner is a different question. A **randomized controlled trial** (RCT) measures people: it assigns participants at random to work with the tool or without it, then compares the two groups. Random assignment makes the groups alike on average, so a difference in outcome can be credited to the tool. **Uplift** is that difference: how much faster, or slower, people work with the tool.

| Study | Who | Task | Tool | Result |
|---|---|---|---|---|
| [Peng et al.](https://arxiv.org/abs/2302.06590), February 2023 | 95 professional programmers recruited on Upwork, 45 with the tool and 50 without | Implement an HTTP server in JavaScript as quickly as possible | AI autocomplete | 55.8% faster (95% interval 21 to 89%) |
| [METR](https://metr.org/blog/2025-07-10-early-2025-ai-experienced-os-dev-study/), July 2025 | 16 experienced developers from large open-source repositories | 246 real issues in their own repositories | Mainly an AI code editor with Claude 3.5/3.7 Sonnet | 19% longer with AI |
| [METR](https://metr.org/blog/2026-02-24-uplift-update/), February 2026 | 57 developers, 143 repositories, 800+ tasks | Real tasks in their own repositories | Agentic coding tools | Best-guess values showing a speedup; METR calls it "very weak evidence" |

The [first study](https://arxiv.org/abs/2302.06590) favors the tool about as much as a setup can: one self-contained task on new code, [the same for every participant](https://github.blog/news-insights/research/research-quantifying-github-copilots-impact-on-developer-productivity-and-happiness/), with an obvious finish line. The group with the tool averaged 71.17 minutes and the group without it 160.89 minutes. Success rate rose 7 percentage points, a difference too small to rule out chance.

The [METR 2025 study](https://metr.org/blog/2025-07-10-early-2025-ai-experienced-os-dev-study/) is the opposite case: repositories averaging "22k+ stars and 1M+ lines of code", worked on by the people who maintain them. Before starting, the developers expected AI to speed them up by 24%. Afterwards, "they still believed AI had sped them up by 20%." The clock said they took 19% longer. METR limits the claim: "We do not claim that our developers or repositories represent a majority or plurality of software development work", and AI may still help "less experienced developers, or for developers working in an unfamiliar codebase."

The [February 2026 follow-up](https://metr.org/blog/2026-02-24-uplift-update/) changed the design. Returning developers took about 18% less time with AI and newly recruited ones about 4% less. Both 95% intervals include zero, so the data are also consistent with no speedup at all. METR calls the data "an unreliable signal" because developers increasingly declined to work without AI: between 30 and 50% of them withheld some tasks from the study. The pay also dropped from $150 to $50 an hour. METR's own reading is only "very weak evidence" that developers were more sped up in early 2026 than in early 2025.

The newest measurements, from November 2026, still give no clean number. In a [pilot](https://metr.org/notes/2026-11-30-measuring-ai-uplift-on-a-fixed-research-task/), METR randomly assigned developers to one of two models for an 8-hour optimization task, and 14 completed it. Those with the newer model matched the older model's 8-hour result in about 4.4 hours, a 1.81x speedup with a 95% interval of 0.98 to 3.70x, so not statistically significant. There was no group without AI. In its [assessment of AI R&D at Anthropic](https://metr.org/blog/2026-11-05-anthropic-ai-rd-acceleration-assessment), METR reports staff estimating about 12x uplift from the most capable internal model in Slack polls, and calls those self-reports "only very loose evidence".

The three studies disagree for reasons you can see in the table:

- **Task.** A fresh HTTP server has no history. An issue in a million-line repository comes with conventions and hidden constraints.
- **People.** Freelancers on a set task, against maintainers in [code they know better than any tool does](https://simonwillison.net/2025/Jul/12/ai-open-source-productivity/).
- **Tool.** A 2022-era autocomplete, against chat-and-edit tools in early 2025, against agents in 2026.

And one finding holds across all of them: what developers believe about their speed is a poor guide to their speed.

## Do developers trust what it writes?

If people misjudge their own speed, what they report is still worth knowing, because it decides how they use the tools. Stack Overflow's annual survey is the largest regular sample of developers I found. A survey records what people say, not what they do. The [2025 survey](https://survey.stackoverflow.co/2025/ai):

| Question (2025) | Answer | Responses |
|---|---|---|
| Use AI tools in your development process, or plan to | 84% | 33,662 |
| Use them daily | 47.1% (50.6% of professional developers) | |
| Trust the accuracy of the output, highly or somewhat | 3.1% + 29.6%, about 33% | 33,244 |
| Distrust it, somewhat or highly | 26.1% + 19.6%, about 46% | |
| Top frustration: "AI solutions that are almost right, but not quite" | 66% | 31,476 |
| "Debugging AI-generated code is more time-consuming" | 45.2% | |
| Use AI agents daily at work | 14.1% | 31,877 |
| No plans to use AI agents | 37.9% | |

Almost-right code passes a quick review, which makes the top frustration the row that matters most. The 2026 survey dropped the frustration and debugging questions, so these 2025 figures are the latest for those rows.

The [2026 survey](https://stackoverflow.blog/2026/10/06/the-results-of-the-2026-developer-survey-are-here/) had more than 30,000 respondents. Among those who use AI coding assistants or agents, 73% use them daily, and 66% of AI users use coding agents. That 73% is a share of AI users, while 2025's 47.1% was a share of everyone who answered, so the two can't be compared directly.

The trust question changed too. It now asks how much you trust the output "as part of your workflow", with new answers ([n = 14,304](https://survey.stackoverflow.co/2026/ai)). The most common answer, at 48.0%, is "I trust it when I can easily verify the output". 12.3% do not trust it for most work tasks, and 6.6% trust it for many tasks including important work decisions. Because the wording and answers differ, 2025 and 2026 trust can't be charted as a trend. In 2026, trust is conditional on verification.

## Is it changing who gets hired?

This is the question behind most of the loud opinions. The most careful employment study I found is "Canaries in the Coal Mine?" by Brynjolfsson, Chandar and Chen at Stanford, revised on [2026-08-12](https://digitaleconomy.stanford.edu/news/canariesaug26/). It uses payroll records from the processor ADP, covering "between 3.5 and 5 million employees per month", and compares workers by age and by how exposed their occupation is to AI.

Its headline finding: employment of workers aged 22 to 25 in the most AI-exposed occupations "now stands 19% below" where it would be had it kept pace with less-exposed peers ([paper](https://digitaleconomy.stanford.edu/app/uploads/2026/08/Canaries_August2026.pdf)). The gap was 15% at the July 2025 data and 19% as of June 2026. In levels, 22 to 25 year-olds in the two most exposed fifths of occupations fell about 11% from November 2022 to June 2026, while those in the three least exposed fifths grew about 10%. Experienced workers show no comparable gap.

The authors write that it "operates primarily through reduced hiring of young workers rather than increased separations" (people leaving jobs), that declines "are concentrated in occupations where AI usage primarily substitutes for human tasks", and that "adjustment is occurring through employment rather than base compensation" (pay). They also write: "We find no evidence of widespread, economy-wide job displacement."

The revision's limits: the results are descriptive, meaning the authors report differences and make no causal claim. The gaps shrink when education is accounted for. Some of the differences in trend started before generative AI. The divergence persists after excluding tech firms and computer occupations.

I looked for a software-developer employment figure in the current version of the paper and didn't find one. Software developers appear only in a footnote on pay, where young workers' compensation "grew somewhat faster than for older workers", possibly from "composition effects" (a change in who makes up the group).

Job postings give a second view. Indeed's index of US software development postings, with 1 February 2020 set to 100, stood at [81.94523 on 2026-12-04](https://fred.stlouisfed.org/series/IHLIDXUSTPSOFTDEVE), about 18% below the pre-pandemic level. Postings are not hires, and the fall began before ChatGPT, during the 2022 interest-rate rises, so this series can't be read as an AI effect on its own. I did not read the series' 2022 peak value.

## What work do people actually hand to it?

The last question is the most practical for a backend engineer: of all the work out there, which part are people giving to agents? The Anthropic Economic Index classifies real conversations with Claude by task. Its [software development study](https://www.anthropic.com/research/impact-software-development) took 500,000 coding interactions from 6 to 13 April 2025:

- 79% of conversations with Anthropic's command-line coding agent were classified as automation, where the AI does the task, against 49% on Claude.ai.
- By language, JavaScript and TypeScript were 31%, HTML and CSS 28%, Python 14% and SQL 6%.
- The top tasks were "UI/UX Component Development" at 12% and "Web & Mobile App Development" at 8%.
- Startup work was 32.9% of the coding agent's conversations.

So in April 2025, the work people handed to an agent outright was mostly web front-end. The [March 2026 report](https://www.anthropic.com/research/economic-index-march-2026-report), from a million conversations each on Claude.ai and the API in February 2026, says "Coding remains the most common use on our platforms": computer and mathematical tasks were 35% of Claude.ai conversations, and that category's share of API traffic rose 14% from August 2025 to February 2026. It also reports that automation on the API "fell sharply" from November 2025 to February 2026. The exact shares are in figures I could not extract.

The newest data shows agents doing more than writing code. In the [June 2026 report](https://www.anthropic.com/research/economic-index-june-2026-report), Claude Code sessions were rated more autonomous than chat for 26 of 31 kinds of output, and 54% of them ran on Anthropic's largest model, against 10% of chat conversations. The [December 2026 data release](https://www.anthropic.com/research/economic-index-data-release-december-2026) says the share of Claude Code sessions spent fixing, building or configuring software fell from 56% in May 2026 to 45% in October, while sessions producing documents, reports and analysis rose from 19% to 23%.

These are one vendor's users, classified by task. They show what people asked for. They say nothing about whether the result was correct or shipped, and the newest breakdown by programming language is still the one from April 2025.

## What I take from it

Put the five answers side by side and one pattern stands out. The large speedup was on a self-contained task with a clear finish, and METR's newest horizons are on the verifiable subset of its tasks. The measured slowdown was on large, mature repositories, worked on by people who know their unwritten rules. Most backend services that move money look like the second case: old, large, and full of constraints that live in reconciliation reports (comparisons of the service's ledger against the bank's records) and in people's heads.

I expect agents to take over backend work in the order that it [becomes checkable](https://simonwillison.net/2025/Nov/16/andrej-karpathy/). A service with tests that state the rules that must always hold, replayable inputs and a ledger that can be reconciled is one an agent can [iterate on against real feedback](https://www.anthropic.com/engineering/building-effective-agents) and a reviewer can trust. Where correctness lives in a senior engineer's memory, an agent will be "almost right". The effort that makes a codebase safe for agents is [the effort that makes it safe for new hires](https://simonwillison.net/2025/Oct/07/vibe-engineering/).

"Almost right" costs more in the backend. A front-end mistake is usually visible on screen. A backend mistake, such as a retry that applies a payment twice, is often silent until reconciliation. Agents were mostly doing front-end work in 2025, so the evidence about backend work is thinner than the headlines suggest.

The labor-market signal is about hiring, and it is early: fewer young people hired into exposed occupations, measured descriptively, with no software-developer figure in the current paper. That is a reason to take the entry path into backend work seriously, and too weak to support claims that engineering jobs are disappearing.

That is where things stand today. [Part 5](05-where-this-is-heading-and-what-to-learn.md) asks where the curves point next, what to worry about, which opportunities AI has already taken and which are opening, and what I would learn now as a backend engineer.
