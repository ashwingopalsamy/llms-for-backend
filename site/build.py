#!/usr/bin/env python3
"""Builds the reading pages for the series: one HTML page per post plus an index.

    pip install markdown pygments
    python3 site/build.py            # writes site/out/, fonts loaded from site/assets
    python3 site/build.py --inline   # one self-contained file per page (fonts inlined)

Figures are inlined from figures/*.svg with their palette mapped to the page's
colour variables, so they follow the light/dark theme and the time-of-day accent.
Figures 10 (temperature) and 15 (backprop) are replaced by interactive versions.
"""
import base64
import csv
import io
import glob
import html
import json
import os
import re
import sys

import markdown
from pygments import highlight
from pygments.formatters import HtmlFormatter
from pygments.lexers import get_lexer_by_name, TextLexer

HERE = os.path.dirname(os.path.abspath(__file__))
REPO = os.path.dirname(HERE)
TPL = os.path.join(HERE, "templates")
WTPL = os.path.join(TPL, "widgets")

# Figures that the reading pages replace with an interactive widget (figure number -> widget).
# The static SVG stays the figure on GitHub and in the PNG export.
WIDGETS = {"03": "losscurve", "08": "policies", "09": "tokens", "10": "temp", "11": "attention",
           "13": "horizon", "15": "step", "16": "validator"}
OUT = os.environ.get("SITE_OUT") or os.path.join(HERE, "out")
BLOB = "https://github.com/ashwingopalsamy/llms-for-backend/blob/main/"

# Static figure palette (figures/make.py, figures/animate.py) -> page variables.
COLORS = {
    "#1a1c1e": "var(--ink)", "#3b3f43": "var(--body)", "#6e7378": "var(--mut)",
    "#9aa0a6": "var(--faint)", "#e3e6e9": "var(--rule)", "#f1f3f5": "var(--wash)",
    "#ffffff": "var(--card)", "#2f6fd6": "var(--sky)", "#dbe7fa": "var(--skyw)",
    "#a9c4ef": "var(--skym)", "#c98a1b": "var(--alt)", "#f6ead2": "var(--altw)",
    "#2f9e6a": "var(--green)", "#dcf1e6": "var(--greenw)",
}


def read(*p):
    with open(os.path.join(*p), encoding="utf-8") as f:
        return f.read()


def restyle_svg(path, ns):
    s = read(path)
    s = re.sub(r"<\?xml[^>]*>", "", s)
    for k, v in COLORS.items():
        s = re.sub(re.escape(k), v, s, flags=re.I)
    # namespace keyframes, animation classes and ids so several figures can share a page
    s = re.sub(r"\bk(\d+)\b", rf"{ns}k\1", s)
    s = re.sub(r'id="([^"]+)"', rf'id="{ns}\1"', s)
    s = re.sub(r'aria-labelledby="([^"]+)"', lambda m: 'aria-labelledby="' + " ".join(ns + x for x in m.group(1).split()) + '"', s)
    s = re.sub(r"url\(#([^)]+)\)", rf"url(#{ns}\1)", s)
    s = re.sub(r'href="#([^"]+)"', rf'href="#{ns}\1"', s)
    s = re.sub(r"<svg ", '<svg class="fig" ', s, count=1)
    s = re.sub(r'<rect width="\d+" height="\d+" fill="var\(--card\)"\s*/>', "", s)
    return s


def data(rel):
    """A repository data file as a JS literal: JSON as is, CSV as an array of row objects."""
    text = read(REPO, rel)
    if rel.endswith(".json"):
        return json.dumps(json.loads(text), separators=(",", ":"))
    rows = []
    for r in csv.DictReader(io.StringIO(text)):
        row = {}
        for k, v in r.items():
            try:
                row[k] = float(v) if v not in ("", None) else None
            except ValueError:
                row[k] = v
        rows.append(row)
    return json.dumps(rows, separators=(",", ":"))


def widget(name):
    s = read(WTPL, name + ".html")
    return re.sub(r"__DATA\(([^)]+)\)__", lambda m: data(m.group(1)), s)


def posts():
    out = []
    for p in sorted(glob.glob(os.path.join(REPO, "posts", "0*.md"))):
        name = os.path.basename(p)
        n = int(name[:2])
        src = read(p)
        title = re.search(r"^# (.+)$", src, re.M).group(1)
        out.append(dict(path=p, name=name, n=n, title=title, src=src, slug=f"part-{n}.html"))
    return out


def link_fix(url, by_name):
    if url.startswith(("http", "#", "mailto:")):
        return url
    base = url.split("#")[0]
    frag = url[len(base):]
    leaf = base.split("/")[-1]
    if leaf in by_name:
        return by_name[leaf] + frag
    rel = os.path.normpath(os.path.join("posts", base)).replace(os.sep, "/")
    return BLOB + rel + frag


def render(post, all_posts, fonts):
    by_name = {p["name"]: p["slug"] for p in all_posts}
    src = re.sub(r"^---.*?---\n", "", post["src"], flags=re.S)
    src = re.sub(r"^# .+\n", "", src, count=1, flags=re.M)
    src = re.sub(r"^\*LLMs for backend engineers, part \d of \d\*\n", "", src, flags=re.M)

    maths = []

    def keep(m):
        maths.append(m.group(0))
        return f"MATH{len(maths) - 1}X"
    # code first, so dollar signs inside code are left alone
    blocks = []

    def keepblock(m):
        lang = m.group(1) or ""
        try:
            lexer = get_lexer_by_name(lang) if lang else TextLexer()
        except Exception:
            lexer = TextLexer()
        code = highlight(m.group(2), lexer, HtmlFormatter(nowrap=True)).rstrip("\n")
        label = f'<span class="lang">{html.escape(lang)}</span>' if lang else ""
        blocks.append(f'<div class="cb rv">{label}<button class="btn cp">Copy</button><pre><code>{code}</code></pre></div>')
        return f"\n\nBLOCK{len(blocks) - 1}X\n\n"
    src = re.sub(r"^```(\w*)\n(.*?)^```\s*$", keepblock, src, flags=re.S | re.M)
    codes = []

    def keepcode(m):
        codes.append(m.group(0))
        return f"CODE{len(codes) - 1}X"
    src = re.sub(r"```.*?```", keepcode, src, flags=re.S)
    src = re.sub(r"`[^`\n]+`", keepcode, src)
    src = re.sub(r"\$\$.+?\$\$", keep, src, flags=re.S)
    src = re.sub(r"(?<![\\\w])\$(?=\S)[^$\n]+?(?<=\S)\$(?!\d)", keep, src)
    src = re.sub(r"CODE(\d+)X", lambda m: codes[int(m.group(1))], src)

    src = re.sub(r"^<!-- widget: ([a-z0-9-]+) -->\s*$", lambda m: f"\n\nWIDGET{m.group(1)}X\n\n", src, flags=re.M)
    figs = []

    def fig(m):
        figs.append((m.group(1), m.group(2)))
        return f"\n\nFIG{len(figs) - 1}X\n\n"
    src = re.sub(r"!\[([^\]]*)\]\(([^)]+\.svg)\)", fig, src)

    body = markdown.markdown(src, extensions=["tables", "fenced_code"])

    def figure(m):
        alt, path = figs[int(m.group(1))]
        name = path.split("/")[-1]
        num = name[:2]
        if num in WIDGETS:
            return widget(WIDGETS[num])
        svg = restyle_svg(os.path.join(REPO, "figures", name), "f" + num)
        return f'<figure class="rv">{svg}</figure>'
    body = re.sub(r"<p>FIG(\d+)X</p>", figure, body)
    body = re.sub(r"<p>WIDGET([a-z0-9-]+)X</p>", lambda m: widget(m.group(1)), body)
    body = re.sub(r"<p>BLOCK(\d+)X</p>", lambda m: blocks[int(m.group(1))], body)
    body = re.sub(r"MATH(\d+)X", lambda m: html.escape(maths[int(m.group(1))], quote=False), body)
    body = re.sub(r'href="([^"]+)"', lambda m: f'href="{html.escape(link_fix(html.unescape(m.group(1)), by_name))}"', body)

    toc = []

    def h2(m):
        text = re.sub("<[^>]+>", "", m.group(1))
        sid = re.sub(r"[^a-z0-9]+", "-", html.unescape(text).lower()).strip("-")[:48]
        toc.append((sid, text))
        return f'<h2 id="{sid}"><a class="an" href="#{sid}" aria-label="Link to this section">#</a>{m.group(1)}</h2>'
    body = re.sub(r"<h2>(.+?)</h2>", h2, body)
    body = body.replace("<p>", '<p class="rv">')
    body = body.replace("<table>", '<div class="tw rv"><table>').replace("</table>", "</table></div>")

    n, total = post["n"], len(all_posts)
    prev = next((p for p in all_posts if p["n"] == n - 1), None)
    nxt = next((p for p in all_posts if p["n"] == n + 1), None)
    pager = '<nav class="pager" aria-label="Series">'
    pager += f'<a class="pg prev" href="{prev["slug"]}"><span>Part {prev["n"]}</span>{html.escape(prev["title"])}</a>' if prev else '<a class="pg prev" href="index.html"><span>Series</span>All six parts</a>'
    pager += f'<a class="pg next" href="{nxt["slug"]}"><span>Part {nxt["n"]}</span>{html.escape(nxt["title"])}</a>' if nxt else '<a class="pg next" href="index.html"><span>Series</span>All six parts</a>'
    pager += "</nav>"

    page = read(TPL, "page.html")
    rep = {
        "__TITLE__": html.escape(post["title"]),
        "__KICK__": f"Part {n} of {total}",
        "__BODY__": body + pager,
        "__TOC__": "".join(f'<a href="#{i}">{t}</a>' for i, t in toc),
        "__FONTS__": fonts,
    }
    for k, v in rep.items():
        page = page.replace(k, v)
    return page


def index(all_posts, fonts):
    items = "".join(
        f'<a class="item rv" href="{p["slug"]}"><span class="no">{p["n"]:02d}</span><span class="tt">{html.escape(p["title"])}</span><span class="ar" aria-hidden="true">→</span></a>'
        for p in all_posts)
    intro = ('<p class="rv">A series for backend engineers who are new to language models. It starts from what a model computes, '
             'then treats its tool calls as untrusted requests, keys the writes that move money, reads the evidence on what AI '
             'already does to backend work, and ends with a policy layer for an agent that can pay. Every number comes from tested '
             'Go code in the repository or a linked primary source.</p>')
    page = read(TPL, "page.html")
    rep = {"__TITLE__": "LLMs for backend engineers", "__KICK__": f"{len(all_posts)} parts",
           "__BODY__": intro + f'<div class="items">{items}</div>', "__TOC__": "", "__FONTS__": fonts,
           }
    for k, v in rep.items():
        page = page.replace(k, v)
    return page.replace("<title>LLMs for backend engineers · LLMs for backend engineers</title>", "<title>LLMs for backend engineers</title>")


def main():
    inline = "--inline" in sys.argv
    os.makedirs(OUT, exist_ok=True)
    if inline:
        def b64(f):
            return base64.b64encode(open(os.path.join(HERE, "assets", f), "rb").read()).decode()
        fonts = (f'@font-face{{font-family:"Geist Variable";src:url(data:font/woff2;base64,{b64("Geist-Variable.woff2")}) format("woff2");font-weight:100 900;font-display:swap}}'
                 f'@font-face{{font-family:"Geist Mono Variable";src:url(data:font/woff2;base64,{b64("GeistMono-Variable.woff2")}) format("woff2");font-weight:100 900;font-display:swap}}')
    else:
        fonts = ('@font-face{font-family:"Geist Variable";src:url(../assets/Geist-Variable.woff2) format("woff2");font-weight:100 900;font-display:swap}'
                 '@font-face{font-family:"Geist Mono Variable";src:url(../assets/GeistMono-Variable.woff2) format("woff2");font-weight:100 900;font-display:swap}')
    ps = posts()
    for p in ps:
        with open(os.path.join(OUT, p["slug"]), "w", encoding="utf-8") as f:
            f.write(render(p, ps, fonts))
    with open(os.path.join(OUT, "index.html"), "w", encoding="utf-8") as f:
        f.write(index(ps, fonts))
    print(f"wrote {len(ps) + 1} pages to {os.path.relpath(OUT, REPO)}")


if __name__ == "__main__":
    main()
