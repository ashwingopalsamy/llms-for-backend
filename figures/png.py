#!/usr/bin/env python3
"""Renders every SVG here to png/ at 2x, for platforms that won't take SVG
(Substack, LinkedIn). Needs: pip install cairosvg"""
import os
import cairosvg

HERE = os.path.dirname(os.path.abspath(__file__))
os.makedirs(os.path.join(HERE, "png"), exist_ok=True)
for f in sorted(os.listdir(HERE)):
    if f.endswith(".svg"):
        cairosvg.svg2png(url=os.path.join(HERE, f), write_to=os.path.join(HERE, "png", f[:-4] + ".png"), scale=2)
print("ok")
