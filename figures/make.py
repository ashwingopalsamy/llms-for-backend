#!/usr/bin/env python3
"""Draws every figure in the series as a static SVG from the numbers in
figures/data and the exact outputs of the Go code. Standard library only.

    python3 figures/make.py

One palette, one type scale, one grid. Categorical colours are slots 1-3 of
a palette checked for colour-blind separation; every series is also labelled
directly, so no figure depends on colour alone.
"""
import csv
import json
import math
import os

HERE = os.path.dirname(os.path.abspath(__file__))
DATA = os.path.join(HERE, "data")

INK, BODY, MUTED, FAINT, GRID, WASH, BG = "#1a1c1e", "#3b3f43", "#6e7378", "#9aa0a6", "#e3e6e9", "#f1f3f5", "#ffffff"
TINT, MID = "#dbe7fa", "#a9c4ef"
AMBER_TINT, GREEN_TINT = "#f6ead2", "#dcf1e6"
BLUE, ORANGE, AQUA = "#2f6fd6", "#c98a1b", "#2f9e6a"
FONT = "Geist, 'Geist Variable', ui-sans-serif, system-ui, sans-serif"
MONO = "'Geist Mono', ui-monospace, Menlo, monospace"


def fit(size, width):
    """Scale type so the smallest text is at least 11px when the figure is shown 680px wide."""
    k = max(1.0, width / 680 * 11.2 / 12)
    return round(max(size * k, 11.2 * width / 680), 1)


def esc(s):
    return str(s).replace("&", "&amp;").replace("<", "&lt;").replace(">", "&gt;")


class SVG:
    def __init__(self, w, h, title, subtitle=""):
        self.w, self.h, self.parts = w, h, []
        self.text(24, 34, title, size=17, weight=560)
        if subtitle:
            self.text(24, 56, subtitle, size=13, fill=MUTED)

    def text(self, x, y, s, size=13, fill=INK, anchor="start", weight=400, mono=False, extra=""):
        fam = MONO if mono else FONT
        size = fit(size, self.w)
        self.parts.append(
            f'<text x="{x:.1f}" y="{y:.1f}" font-family="{fam}" font-size="{size}" '
            f'font-weight="{weight}" fill="{fill}" text-anchor="{anchor}" {extra}>{esc(s)}</text>')

    def line(self, x1, y1, x2, y2, stroke=GRID, width=1.5, dash=""):
        d = f' stroke-dasharray="{dash}"' if dash else ""
        self.parts.append(f'<line x1="{x1:.1f}" y1="{y1:.1f}" x2="{x2:.1f}" y2="{y2:.1f}" stroke="{stroke}" stroke-width="{width}"{d}/>')

    def rect(self, x, y, w, h, fill, r=4, stroke="none", sw=0, opacity=1):
        self.parts.append(f'<rect x="{x:.1f}" y="{y:.1f}" width="{max(w,0):.1f}" height="{max(h,0):.1f}" rx="{r}" fill="{fill}" stroke="{stroke}" stroke-width="{sw}" opacity="{opacity}"/>')

    def path(self, d, stroke, width=1.5, fill="none", dash=""):
        ds = f' stroke-dasharray="{dash}"' if dash else ""
        self.parts.append(f'<path d="{d}" fill="{fill}" stroke="{stroke}" stroke-width="{width}" stroke-linejoin="round" stroke-linecap="round"{ds}/>')

    def circle(self, x, y, r, fill, stroke=BG, sw=1.5):
        self.parts.append(f'<circle cx="{x:.1f}" cy="{y:.1f}" r="{r}" fill="{fill}" stroke="{stroke}" stroke-width="{sw}"/>')

    def arrow(self, x1, y1, x2, y2, stroke=MUTED, width=1.5, dash=""):
        ang = math.atan2(y2 - y1, x2 - x1)
        self.line(x1, y1, x2 - 6 * math.cos(ang), y2 - 6 * math.sin(ang), stroke, width, dash)
        p = [(x2, y2), (x2 - 9 * math.cos(ang - 0.45), y2 - 9 * math.sin(ang - 0.45)),
             (x2 - 9 * math.cos(ang + 0.45), y2 - 9 * math.sin(ang + 0.45))]
        self.parts.append('<path d="M%.1f %.1f L%.1f %.1f L%.1f %.1f Z" fill="%s"/>' % (*p[0], *p[1], *p[2], stroke))

    def save(self, name, desc):
        body = "\n".join(self.parts)
        svg = (f'<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 {self.w} {self.h}" width="{self.w}" height="{self.h}" role="img" aria-label="{esc(desc)}">\n'
               f'<title>{esc(desc)}</title>\n<rect width="{self.w}" height="{self.h}" fill="{BG}"/>\n{body}\n</svg>\n')
        with open(os.path.join(HERE, name), "w") as f:
            f.write(svg)


def show(c):
    return {"\n": "⏎", " ": "␣"}.get(c, c)


# 1. What the model outputs: a distribution over the next character.
def next_letter():
    rows = json.load(open(os.path.join(DATA, "nexttok.json")))
    r = next(x for x in rows if x["prompt"].endswith("to b"))
    top = r["top"][:7]
    s = SVG(720, 330, "What a language model returns: odds for the next character",
            "go-tiny-gpt (809,856 parameters, trained on Shakespeare) after the prompt below")
    s.text(24, 88, "To be, or not to b▮", size=15, mono=True)
    x0, y0, bw, gap, hmax = 60, 290, 62, 18, 170
    rest = 1 - sum(t["P"] for t in top)
    cols = [(t["P"], show(t["C"]), True) for t in top] + [(rest, "58 others", False)]
    s.line(x0 - 10, y0, x0 + len(cols) * (bw + gap) - gap + 10, y0, GRID)
    for i, (pv, label, mono) in enumerate(cols):
        x = x0 + i * (bw + gap)
        h = max(2, hmax * pv / top[0]["P"])
        s.rect(x, y0 - h, bw, h, BLUE if i == 0 else ("#a9c4ef" if mono else "#e3e6e9"), r=4)
        s.text(x + bw / 2, y0 - h - 8, f"{pv*100:.1f}%", size=13, anchor="middle", weight=500 if i == 0 else 400,
               fill=INK if mono else MUTED)
        s.text(x + bw / 2, y0 + 22, label, size=16 if mono else 12, anchor="middle", mono=mono, fill=INK if mono else MUTED)
    s.save("01-next-letter.svg", "Bar chart: after 'To be, or not to b', the model gives 'e' 76.9 percent")


# 2. Loss ladder: what each idea buys, in nats per character.
def loss_ladder():
    rungs = [
        ("Guess uniformly among 65 characters", 4.174, FAINT),
        ("Tiny GPT with attention removed (800 steps)", 2.491, ORANGE),
        ("Bigram counts: next char from this char only", 2.482, FAINT),
        ("Tiny GPT, step 1,000", 2.025, MID),
        ("Tiny GPT, step 3,000", 1.746, MID),
        ("Tiny GPT, step 6,000", 1.589, BLUE),
    ]
    s = SVG(760, 395, "Validation loss: lower means less surprised by the next character",
            "Nats per character on held-out Shakespeare, from the go-tiny-gpt run logs")
    x0, x1, top, rh = 330, 720, 90, 40
    scale = lambda v: x0 + (x1 - x0) * v / 4.4
    for v in [0, 1, 2, 3, 4]:
        s.line(scale(v), top - 10, scale(v), top + rh * len(rungs), GRID)
        s.text(scale(v), top + rh * len(rungs) + 18, f"{v}", size=12, fill=MUTED, anchor="middle")
    for i, (label, v, col) in enumerate(rungs):
        y = top + i * rh
        s.text(x0 - 12, y + 18, label, size=13, anchor="end")
        s.rect(x0, y + 6, scale(v) - x0, 18, col, r=4)
        s.text(scale(v) + 8, y + 20, f"{v:.3f}", size=13, weight=500)
    s.text(x0, top + rh * len(rungs) + 40, "nats per character  (probability of the true next character ≈ e^−loss)", size=12, fill=MUTED)
    s.save("02-loss-ladder.svg", "Loss ladder from 4.174 for uniform guessing to 1.589 for the trained tiny GPT")


# 3. Training curve against the bigram baseline.
def loss_curve():
    pts = []
    with open(os.path.join(DATA, "tiny-gpt-shakespeare.csv")) as f:
        for row in csv.DictReader(f):
            if row["val_loss"]:
                pts.append((int(row["step"]), float(row["val_loss"])))
    s = SVG(720, 340, "Training: validation loss by step",
            "One run, seed 1337, 6,000 steps on a 4-core CPU in 51 minutes")
    x0, x1, y0, y1 = 70, 680, 290, 80
    X = lambda st: x0 + (x1 - x0) * st / 6000
    Y = lambda v: y0 - (y0 - y1) * (v - 1.4) / (4.4 - 1.4)
    for v in [1.5, 2.0, 2.5, 3.0, 3.5, 4.0]:
        s.line(x0, Y(v), x1, Y(v), GRID)
        s.text(x0 - 8, Y(v) + 4, f"{v:.1f}", size=12, fill=MUTED, anchor="end")
    for st in [0, 2000, 4000, 6000]:
        s.text(X(st), y0 + 20, f"{st:,}", size=12, fill=MUTED, anchor="middle")
    s.line(x0, Y(2.482), x1, Y(2.482), MUTED, 1.5, "5 4")
    s.text(x1, Y(2.482) - 8, "bigram counts 2.482", size=12, fill=MUTED, anchor="end")
    d = "M" + " L".join(f"{X(st):.1f} {Y(v):.1f}" for st, v in pts)
    s.path(d, BLUE, 1.5)
    st, v = pts[-1]
    s.circle(X(st), Y(v), 5, BLUE)
    s.text(X(st) - 4, Y(v) - 16, f"{v:.3f}", size=13, anchor="end", weight=500, fill=BLUE)
    s.text(x0, y0 + 40, "step", size=12, fill=MUTED)
    s.save("03-loss-curve.svg", "Validation loss falls from 4.2 to 1.589 over 6,000 steps, crossing the bigram baseline early")


# 4. Two attention heads on the same line.
def attention():
    d = json.load(open(os.path.join(DATA, "attn.json")))
    prompt = d["prompt"]
    n = len(prompt)
    cell = 9
    s = SVG(860, 600, "Two attention heads reading the same line",
            "Row = the character doing the reading, column = the character it reads. Darker = more weight. Each row sums to 1.")
    for k, (key, label, sub) in enumerate([
            ("L0H1", "Layer 0, head 1", "local: mostly the last few characters"),
            ("L1H2", "Layer 1, head 2", "line starts; with no newline here, the first character")]):
        ox, oy = 60 + k * 410, 136
        s.text(ox, oy - 36, label, size=14, weight=500)
        s.text(ox, oy - 12, sub, size=12, fill=MUTED)
        m = d[key]
        for t in range(n):
            for j, w in enumerate(m[t]):
                if w < 0.02:
                    continue
                a = min(1.0, w ** 0.6)
                s.rect(ox + j * cell, oy + t * cell, cell - 1, cell - 1, BLUE, r=1, opacity=round(a, 3))
        s.rect(ox - 1, oy - 1, n * cell + 1, n * cell + 1, "none", r=2, stroke=GRID, sw=1.5)
        for t in range(0, n, 10):
            s.text(ox - 6, oy + t * cell + 8, str(t), size=11, anchor="end", fill=MUTED, mono=True)
            s.text(ox + t * cell + 4, oy + n * cell + 18, str(t), size=11, anchor="middle", fill=MUTED, mono=True)
    s.text(60, 556, "Positions 0 to 41 are the characters of: " + prompt, size=12, fill=MUTED)
    s.text(60, 582, "Upper triangle is empty by construction: the causal mask stops a position from reading the future.", size=12, fill=MUTED)
    s.save("04-attention-heads.svg", "Two attention heatmaps: a local diagonal band, and a line-start head that settles on the first character when the line has no newline")


# 5. Autograd graph for y = a*a + a at a = 3.
def autograd():
    s = SVG(720, 300, "Backpropagation on y = a·a + a, at a = 3",
            "Forward values in black, gradients dy/d(node) in blue. a is used twice, so its two gradients add.")
    def node(x, y, name, val, grad, op=None):
        s.rect(x - 52, y - 30, 104, 60, BG, r=6, stroke=INK, sw=1.5)
        s.text(x, y - 6, f"{name} = {val}", size=14, anchor="middle", weight=500)
        s.text(x, y + 16, f"grad {grad}", size=13, anchor="middle", fill=BLUE)
        if op:
            s.text(x, y - 38, op, size=12, anchor="middle", fill=MUTED)
    node(110, 170, "a", 3, "6 + 1 = 7")
    node(360, 110, "m", 9, 1, "m = a·a")
    node(600, 170, "y", 12, 1, "y = m + a")
    s.arrow(162, 160, 308, 118, INK)
    s.arrow(162, 172, 308, 128, INK)
    s.arrow(412, 120, 548, 160, INK)
    s.arrow(162, 190, 548, 185, INK)
    s.text(235, 120, "×2 uses", size=12, fill=MUTED, anchor="middle")
    s.text(470, 128, "∂y/∂m = 1", size=12, fill=BLUE)
    s.text(355, 205, "∂y/∂a direct = 1", size=12, fill=BLUE, anchor="middle")
    s.text(235, 104, "∂m/∂a = 2a = 6", size=12, fill=BLUE, anchor="middle")
    s.text(24, 270, "Check by hand: dy/da = 2a + 1 = 7. A finite difference (y(3+h) − y(3−h)) / 2h gives the same.", size=12, fill=MUTED)
    s.save("05-autograd.svg", "Computation graph for y equals a times a plus a with forward values and gradients")


# 6. The agent loop and where trust changes.
def agent_loop():
    s = SVG(780, 360, "An agent loop is a request handler with an untrusted client",
            "The model only writes text. Everything that touches money happens on the runtime side of the line.")
    s.rect(30, 80, 250, 250, "#dbe7fa", r=6)
    s.text(48, 106, "Model (untrusted output)", size=13, weight=500, fill=BLUE)
    s.rect(330, 80, 420, 250, "#f1f3f5", r=6)
    s.text(348, 106, "Runtime (your code, your rules)", size=13, weight=500)
    s.line(305, 72, 305, 340, ORANGE, 1.5, "6 5")
    s.text(305, 352, "trust boundary", size=12, fill=ORANGE, anchor="middle")
    boxes = [
        (60, 140, 190, "next-token sampling"),
        (60, 230, 190, "emits a tool call as text"),
        (360, 230, 170, "parse + strict decode"),
        (560, 230, 170, "validate, authorize"),
        (560, 140, 170, "derive key, execute"),
        (360, 140, 170, "result or error as text"),
    ]
    for x, y, w, t in boxes:
        s.rect(x, y, w, 44, BG, r=6, stroke="#9aa0a6", sw=1.5)
        s.text(x + w / 2, y + 27, t, size=13, anchor="middle")
    # one clockwise loop, no crossings: model emits -> runtime checks -> result back to the model
    s.arrow(155, 184, 155, 228, MUTED)
    s.arrow(250, 252, 358, 252, INK, 1.5)
    s.arrow(530, 252, 558, 252, MUTED)
    s.arrow(645, 230, 645, 186, MUTED)
    s.arrow(560, 162, 532, 162, MUTED)
    s.arrow(360, 162, 252, 162, BLUE, 1.5, "4 4")
    s.save("06-agent-loop.svg", "Agent loop diagram with the model on one side of a trust boundary and the runtime on the other")


# 7. The ambiguous write as a sequence diagram.
def ambiguous_write():
    s = SVG(760, 380, "The dangerous outcome: the write committed, the answer was lost",
            "Same shape as an ISO 8583 authorization with no response: the sender cannot tell what happened.")
    cols = [(120, "Agent runtime"), (380, "Network"), (640, "Ledger")]
    for x, name in cols:
        s.rect(x - 70, 76, 140, 34, "#f1f3f5", r=6)
        s.text(x, 98, name, size=13, anchor="middle", weight=500)
        s.line(x, 110, x, 350, "#9aa0a6", 1.5, "3 4")
    s.arrow(120, 140, 636, 140, INK, 1.5)
    s.text(378, 132, "apply_payment(entry, INV-104, 1250.00 EUR)", size=12, anchor="middle", mono=True)
    s.rect(600, 160, 80, 40, "#dcf1e6", r=6, stroke=AQUA, sw=1.5)
    s.text(640, 185, "COMMIT", size=12, anchor="middle", weight=500)
    s.arrow(636, 225, 400, 225, INK, 1.5)
    s.text(518, 217, "200 applied", size=12, anchor="middle", mono=True)
    s.line(372, 217, 388, 233, ORANGE, 1.5)
    s.line(388, 217, 372, 233, ORANGE, 1.5)
    s.arrow(380, 262, 124, 262, ORANGE, 1.5, "6 4")
    s.text(252, 254, "UPSTREAM_TIMEOUT", size=12, anchor="middle", mono=True, fill=ORANGE)
    s.text(140, 300, "retry?  →  second entry", size=13, anchor="start")
    s.text(140, 324, "give up?  →  report a failure", size=13, anchor="start")
    s.text(140, 348, "that is not true", size=13, anchor="start")
    s.save("07-ambiguous-write.svg", "Sequence diagram where the ledger commits but the response is lost and the runtime sees a timeout")


# 8. How often a payment lands twice, by policy and model habit. Exact
# numbers from Example_recallSweep in code/idempotency.
def double_vs_recall():
    recall = [0, 0.25, 0.5, 0.75, 1]
    series = [
        ("no key", BLUE, [0.2348, 0.2386, 0.2424, 0.2462, 0.2500]),
        ("key per tool call", ORANGE, [0.0, 0.0110, 0.0221, 0.0333, 0.0444]),
        ("key from the intent", AQUA, [0, 0, 0, 0, 0]),
    ]
    s = SVG(760, 380, "Payments applied twice, out of 100",
            "Exact values. 15% of attempts rejected, 25% of the rest lose their response; 3 attempts per tool call.")
    x0, x1, y0, y1 = 80, 560, 320, 90
    X = lambda r: x0 + (x1 - x0) * r
    Y = lambda v: y0 - (y0 - y1) * v / 0.30
    for v in [0, 0.1, 0.2, 0.3]:
        s.line(x0, Y(v), x1, Y(v), GRID)
        s.text(x0 - 10, Y(v) + 4, f"{v*100:.0f}", size=12, fill=MUTED, anchor="end")
    for r in recall:
        s.text(X(r), y0 + 20, f"{r:.0%}", size=12, fill=MUTED, anchor="middle")
    s.text(x0, y0 + 44, "how often the model calls the tool again after an error", size=12, fill=MUTED)
    for name, col, vals in series:
        d = "M" + " L".join(f"{X(r):.1f} {Y(v):.1f}" for r, v in zip(recall, vals))
        s.path(d, col, 1.5)
        for r, v in zip(recall, vals):
            s.circle(X(r), Y(v), 4.5, col)
        s.text(x1 + 14, Y(vals[-1]) + 4, f"{name}  {vals[-1]*100:.1f}", size=13, weight=500)
    s.save("08-double-vs-recall.svg", "Line chart: no key duplicates about 24 percent, key per call grows to 4.4 percent, intent key stays at 0")


if __name__ == "__main__":
    for fn in [next_letter, loss_ladder, loss_curve, attention, autograd, agent_loop, ambiguous_write, double_vs_recall]:
        fn()
    print("ok")
