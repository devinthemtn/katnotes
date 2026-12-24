import { test } from 'node:test';
import assert from 'node:assert/strict';
import { Marked } from 'marked';
import { toggleInline, toggleLines, wrapCallout, wrapCode, type Edit, type Inline } from './format.ts';
import { calloutExtension, setCallouts } from './callouts.ts';
import { highlightExtension } from './highlight.ts';

const md = (s: string) => new Marked(calloutExtension, highlightExtension).parse(s, { async: false, gfm: true }) as string;

// "a [b] c": the ‹ › mark the selection, before and after.
const parse = (s: string) => {
  const from = s.indexOf('‹'), to = s.indexOf('›') - 1;
  return { t: s.replace(/[‹›]/g, ''), from, to };
};
const show = (t: string, e: Edit | null) => {
  if (!e) return null;
  const out = t.slice(0, e.from) + e.insert + t.slice(e.to);
  assert.ok(e.selStart >= 0 && e.selEnd >= e.selStart && e.selEnd <= out.length, JSON.stringify(e));
  return out.slice(0, e.selStart) + '‹' + out.slice(e.selStart, e.selEnd) + '›' + out.slice(e.selEnd);
};
const inline = (s: string, k: Inline) => { const { t, from, to } = parse(s); return show(t, toggleInline(t, from, to, k)); };
const lines = (s: string, k: 'quote' | 'bullet' | 'number') => { const { t, from, to } = parse(s); return show(t, toggleLines(t, from, to, k)); };
const callout = (s: string, type: string) => { const { t, from, to } = parse(s); return show(t, wrapCallout(t, from, to, type)); };
const code = (s: string) => { const { t, from, to } = parse(s); return show(t, wrapCode(t, from, to)); };

test('inline: on, off, on again', () => {
  for (const [k, o, c] of [['highlight', '{{', '}}'], ['bold', '**', '**'], ['italic', '*', '*'], ['strike', '~~', '~~'], ['code', '`', '`']] as const) {
    const on = `a ${o}‹b c›${c} d`;
    assert.equal(inline('a ‹b c› d', k), on);
    assert.equal(inline(on, k), 'a ‹b c› d');
    assert.equal(inline(`a ‹${o}b c${c}› d`, k), 'a ‹b c› d');
    assert.equal(inline('‹b›', k), `${o}‹b›${c}`);
  }
});

test('inline: spaces at the ends stay outside', () => {
  assert.equal(inline('a‹ b ›c', 'bold'), 'a **‹b›** c');
  assert.equal(inline('a‹  ›c', 'bold'), null);
});

test('bold is not italic', () => {
  assert.equal(inline('**‹x›**', 'italic'), '***‹x›***');
  assert.equal(inline('***‹x›***', 'italic'), '**‹x›**');
  assert.equal(inline('***‹x›***', 'bold'), '*‹x›*');
  assert.equal(inline('*‹x›*', 'bold'), '***‹x›***');
  assert.equal(inline('‹**x**›', 'italic'), '*‹**x**›*');
});

test('inline: markers nest and come off from any depth', () => {
  assert.equal(inline('{{**‹x›**}}', 'highlight'), '**‹x›**');
  assert.equal(inline('‹{{**x**}}›', 'bold'), '{{‹x›}}');
  assert.equal(inline('`‹x›`', 'bold'), '**‹`x`›**');
  assert.equal(inline('**`‹x›`**', 'bold'), '`‹x›`');
  assert.equal(inline('‹**x**›', 'code'), '**`‹x›`**');
});

test('inline: spans inside are merged, not nested', () => {
  assert.equal(inline('‹**a** and **b**›', 'bold'), '**‹a and b›**');
  assert.equal(inline('‹say *a* 2 * 3›', 'italic'), '*‹say a 2 * 3›*');
});

test('highlight refuses braces', () => {
  assert.equal(inline('‹a {b} c›', 'highlight'), null);
  assert.equal(inline('‹{{a}} b›', 'highlight'), null);
});

test('code with backticks gets longer ones', () => {
  assert.equal(inline('‹a`b›', 'code'), '`` ‹a`b› ``');
  assert.equal(inline('`` ‹a`b› ``', 'code'), '‹a`b›');
  assert.equal(inline('‹`` a`b ``›', 'code'), '‹a`b›');
});

test('inline over lines: each line, after its lead', () => {
  const src = '‹- one\n\n- [ ] two {due:2026-01-02}\n> 1. three\n## four›';
  const on = '- {{‹one}}\n\n- [ ] {{two}} {due:2026-01-02}\n> 1. {{three}}\n## {{four›}}';
  assert.equal(inline(src, 'highlight'), on);
  assert.equal(inline(on, 'highlight'), '- ‹one\n\n- [ ] two {due:2026-01-02}\n> 1. three\n## four›');
  assert.equal(inline('a **‹b**\n**c›** d', 'bold'), 'a ‹b\nc› d');
  // Partly formatted: the rest is added.
  assert.equal(inline('‹**a**\nb›', 'bold'), '**‹a**\n**b›**');
  // Syntax-only lines are left alone.
  assert.equal(inline('‹> [!NOTE]\n> hi›', 'bold'), '> [!NOTE]\n> **‹hi›**');
});

test('quote', () => {
  assert.equal(lines('x\na‹b\n\nc›d\ny', 'quote'), 'x\n‹> ab\n>\n> cd›\n\ny');
  assert.equal(lines('‹> ab\n>\n> cd›', 'quote'), '‹ab\n\ncd›');
  assert.equal(lines('‹> [!NOTE]\n> hi›', 'quote'), '‹hi›');
  assert.equal(lines('‹> [!NOTE] Title\n> hi›', 'quote'), '‹Title\nhi›');
  assert.equal(lines('‹a\n›b', 'quote'), '‹> a›\n\nb');
});

test('lists', () => {
  assert.equal(lines('‹a\n\n  b›', 'bullet'), '‹- a\n\n  - b›');
  assert.equal(lines('‹- a\n* b›', 'bullet'), '‹a\nb›');
  assert.equal(lines('‹- a\n- b›', 'number'), '‹1. a\n2. b›');
  assert.equal(lines('‹1. a\n2. b›', 'bullet'), '‹- a\n- b›');
  assert.equal(lines('‹1. a\n2) b›', 'number'), '‹a\nb›');
  assert.equal(lines('‹a\n   b\n   c\nd\n   e›', 'number'), '‹1. a\n   1. b\n   2. c\n2. d\n   1. e›');
  assert.equal(lines('‹- [ ] a\n- [x] b›', 'number'), '‹1. [ ] a\n2. [x] b›');
  assert.equal(lines('‹> a\n> b›', 'bullet'), '‹> - a\n> - b›');
  assert.equal(lines('‹**a**›', 'bullet'), '‹- **a**›');
  assert.equal(lines('‹\n\n›', 'bullet'), null);
});

test('callout', () => {
  setCallouts({ idea: { color: 'teal' } });
  assert.equal(callout('‹one\n\ntwo›', 'warning'), '‹> [!WARNING]\n> one\n>\n> two›');
  assert.equal(callout('a\n‹b›\nc', 'idea'), 'a\n\n‹> [!idea]\n> b›\n\nc');
  assert.equal(callout('a\n\n‹b\n›\nc', 'note'), 'a\n\n‹> [!NOTE]\n> b›\n\nc');
  for (const type of ['tip', 'idea']) {
    const html = md(callout('a\n‹- b\n- c›\nd', type)!.replace(/[‹›]/g, ''));
    assert.match(html, new RegExp(`<p>a</p>\\n<div class="callout callout-${type}">[^]*<li>b</li>[^]*</div>\\n<p>d</p>`));
  }
  setCallouts({});
});

test('code block', () => {
  assert.equal(code('x\n‹a\n  b›\ny'), 'x\n‹```\na\n  b\n```›\ny');
  assert.equal(code('‹```\na\n```›'), '‹````\n```\na\n```\n````›');
});

test('results render', () => {
  assert.equal(md('a {{**b**}}'), '<p>a <mark class="hl">{{<strong>b</strong>}}</mark></p>\n');
  assert.match(md(inline('‹a`b›', 'code')!.replace(/[‹›]/g, '')), /<code>a`b<\/code>/);
  assert.match(md(inline('- [ ] ‹x›', 'highlight')!.replace(/[‹›]/g, '')), /<mark class="hl">\{\{x\}\}<\/mark>/);
});
