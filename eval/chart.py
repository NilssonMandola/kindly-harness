#!/usr/bin/env python3
"""Draw the README's chart from the results, once for GitHub's light theme and once for its dark one.

usage: chart.py    writes docs/results-light.svg and docs/results-dark.svg
"""
import json
import os

HERE = os.path.dirname(os.path.abspath(__file__))
THEMES = {'light': {'text': '#191919', 'quiet': '#666666', 'without': '#949494', 'kindly': '#257de0', 'line': '#d0d0d0'},
          'dark': {'text': '#efefef', 'quiet': '#9c9c9c', 'without': '#6e7681', 'kindly': '#338ced', 'line': '#3d444d'}}
WIDTH, LEFT, SCALE, BAR, ROW, PANEL = 640, 132, 4.4, 20, 28, 136


def shares():
    """The measures: what they come to, what the bars show, and the share without and with kindly."""
    def load(name):
        return json.load(open(f'{HERE}/results/{name}.json'))
    def caught(name):
        result = load(name)
        return {r['review']: r['caught'] / result['asked'] for r in result['reviews'] if r['comments per pull request'] == 'all'}
    smaller, larger, came_back = caught('review'), caught('review-stronger'), load('corrections')['the mistake came back']
    back = {arm: came_back[arm]['repeated'] / came_back[arm]['sessions'] for arm in ('without', 'kindly')}
    return [(f"{smaller['kindly'] / smaller['plain'] - 1:.0%} more reviewer requests caught", 'Share of the changes reviewers asked for that the AI found', smaller['plain'], smaller['kindly']),
            (f"{larger['kindly'] / larger['plain'] - 1:.0%} more with a larger model", 'The same share, with a larger model for both reviews', larger['plain'], larger['kindly']),
            (f"Corrected mistakes come back {back['without'] / back['kindly']:.1f} times as often without kindly", 'Share of new sessions that made the corrected mistake again', back['without'], back['kindly'])]


def bar(x, y, width):
    """Square at the baseline, rounded at the end."""
    r = min(4, width / 2)
    return f'M{x} {y}h{width - r:.1f}a{r} {r} 0 0 1 {r} {r}v{BAR - 2 * r}a{r} {r} 0 0 1 -{r} {r}h-{width - r:.1f}z'


def draw(theme, measures):
    height = PANEL * len(measures) - 12
    said = '. '.join(f'{headline}. {title}: {without:.0%} without kindly, {kindly:.0%} with kindly' for headline, title, without, kindly in measures)
    out = [f'<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 {WIDTH} {height}" width="{WIDTH}" height="{height}" role="img" aria-label="{said}." '
           'font-family="-apple-system, BlinkMacSystemFont, \'Segoe UI\', \'Noto Sans\', Helvetica, Arial, sans-serif" font-size="15">']
    for n, (headline, title, without, kindly) in enumerate(measures):
        top = n * PANEL
        out.append(f'<text x="0" y="{top + 18}" fill="{theme["text"]}" font-size="19" font-weight="600">{headline}</text>')
        out.append(f'<text x="0" y="{top + 40}" fill="{theme["quiet"]}" font-size="14">{title}</text>')
        for m, (name, share) in enumerate((('Without kindly', without), ('With kindly', kindly))):
            y, width = top + 54 + m * ROW, share * 100 * SCALE
            weight = '600' if m else '400'
            out.append(f'<text x="{LEFT - 12}" y="{y + 15}" fill="{theme["text"]}" text-anchor="end" font-weight="{weight}">{name}</text>')
            out.append(f'<path d="{bar(LEFT, y, width)}" fill="{theme["kindly" if m else "without"]}"/>')
            out.append(f'<text x="{LEFT + width + 8:.1f}" y="{y + 15}" fill="{theme["text"]}" font-weight="{weight}">{share:.0%}</text>')
        out.append(f'<path d="M{LEFT - .5} {top + 50}v{ROW + BAR + 8}" stroke="{theme["line"]}"/>')
    return '\n'.join([*out, '</svg>', ''])


if __name__ == '__main__':
    for name, theme in THEMES.items():
        with open(f'{HERE}/../docs/results-{name}.svg', 'w') as f:
            f.write(draw(theme, shares()))
