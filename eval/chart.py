#!/usr/bin/env python3
"""Draw the README's chart from the results, once for GitHub's light theme and once for its dark one.

usage: chart.py    writes docs/results-light.svg and docs/results-dark.svg
"""
import json
import os

HERE = os.path.dirname(os.path.abspath(__file__))
THEMES = {'light': {'text': '#191919', 'quiet': '#666666', 'without': '#949494', 'kindly': '#257de0', 'line': '#d0d0d0'},
          'dark': {'text': '#efefef', 'quiet': '#9c9c9c', 'without': '#6e7681', 'kindly': '#338ced', 'line': '#3d444d'}}
WIDTH, LEFT, SCALE, BAR, ROW, PANEL = 640, 132, 4.4, 20, 28, 112


def shares():
    """The two measures: a title, which way is better, and the share without and with kindly."""
    def load(name):
        return json.load(open(f'{HERE}/results/{name}.json'))
    reviews, came_back = load('review'), load('corrections')['the mistake came back']
    caught = {r['review']: r['caught'] / reviews['asked'] for r in reviews['reviews'] if r['comments per pull request'] == 'all'}
    return [('Reviewer requests the AI caught', 'higher is better', caught['plain'], caught['kindly']),
            ('Corrected mistakes that came back', 'lower is better', *(came_back[arm]['repeated'] / came_back[arm]['sessions'] for arm in ('without', 'kindly')))]


def bar(x, y, width):
    """Square at the baseline, rounded at the end."""
    r = min(4, width / 2)
    return f'M{x} {y}h{width - r:.1f}a{r} {r} 0 0 1 {r} {r}v{BAR - 2 * r}a{r} {r} 0 0 1 -{r} {r}h-{width - r:.1f}z'


def draw(theme, measures):
    height = PANEL * len(measures) - 12
    said = '. '.join(f'{title}: {without:.0%} without kindly, {kindly:.0%} with kindly' for title, _, without, kindly in measures)
    out = [f'<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 {WIDTH} {height}" width="{WIDTH}" height="{height}" role="img" aria-label="{said}." '
           'font-family="-apple-system, BlinkMacSystemFont, \'Segoe UI\', \'Noto Sans\', Helvetica, Arial, sans-serif" font-size="15">']
    for n, (title, better, without, kindly) in enumerate(measures):
        top = n * PANEL
        out.append(f'<text x="0" y="{top + 18}" fill="{theme["text"]}" font-size="17" font-weight="600">{title}<tspan dx="10" fill="{theme["quiet"]}" font-size="14" font-weight="400">{better}</tspan></text>')
        for m, (name, share) in enumerate((('Without kindly', without), ('With kindly', kindly))):
            y, width = top + 34 + m * ROW, share * 100 * SCALE
            weight = '600' if m else '400'
            out.append(f'<text x="{LEFT - 12}" y="{y + 15}" fill="{theme["text"]}" text-anchor="end" font-weight="{weight}">{name}</text>')
            out.append(f'<path d="{bar(LEFT, y, width)}" fill="{theme["kindly" if m else "without"]}"/>')
            out.append(f'<text x="{LEFT + width + 8:.1f}" y="{y + 15}" fill="{theme["text"]}" font-weight="{weight}">{share:.0%}</text>')
        out.append(f'<path d="M{LEFT - .5} {top + 30}v{ROW + BAR + 8}" stroke="{theme["line"]}"/>')
    return '\n'.join([*out, '</svg>', ''])


if __name__ == '__main__':
    for name, theme in THEMES.items():
        with open(f'{HERE}/../docs/results-{name}.svg', 'w') as f:
            f.write(draw(theme, shares()))
