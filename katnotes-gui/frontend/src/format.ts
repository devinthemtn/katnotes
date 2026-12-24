// Formatting for the editor's right-click menu: each function takes the note
// text and a selection [from,to) and returns the edit to make, or null when
// there is nothing it can do. Everything here is plain text, no DOM.
import { calloutMarker } from './callouts.ts';

// Replace text[from,to) with insert, then select [selStart,selEnd) of the result.
export type Edit = { from: number; to: number; insert: string; selStart: number; selEnd: number };

export type Inline = 'highlight' | 'bold' | 'italic' | 'strike' | 'code';
export type Lines = 'quote' | 'bullet' | 'number';

const MARKS: Record<Exclude<Inline, 'code'>, [string, string]> = {
  highlight: ['{{', '}}'],
  bold: ['**', '**'],
  italic: ['*', '*'],
  strike: ['~~', '~~'],
};

// What comes before a line's text: indent, quotes, a bullet or number with
// an optional task box, or a heading's #s.
const LEAD = /^\s*(?:>\s*)*(?:(?:[-*+]|\d+[.)])\s+(?:\[[ xX]\]\s+)?|\[[ xX]\]\s+|#{1,6}\s+)?/;
const TASK = /^\s*(?:>\s*)*(?:(?:[-*+]|\d+[.)])\s+)?\[[ xX]\]\s/;
const TASK_META = /\s*\{[^{}]*\}\s*$/;
// Lines that are syntax only: a callout's [!type], a code fence, a rule.
const NO_TEXT = /^\s*(?:>\s*)*(?:\[![A-Za-z0-9-]+\]|```|~~~|(?:-\s*){3,}$|(?:\*\s*){3,}$|(?:_\s*){3,}$)/;

// One pair of markers around some text: [a,a+open) and [b,b+close).
type Layer = { kind: Inline; a: number; b: number; open: number; close: number };

const runAt = (t: string, i: number, step: 1 | -1, ch: string) => {
  let n = 0;
  while (t[i + n * step] === ch) n++;
  return n;
};
const longestRun = (s: string) => Math.max(0, ...(s.match(/`+/g) ?? []).map((r) => r.length));

// The markers directly around text[a,b), innermost first.
function layersAround(t: string, a: number, b: number): Layer[] {
  const out: Layer[] = [];
  const add = (kind: Inline, n: number) => {
    a -= n;
    out.push({ kind, a, b, open: n, close: n });
    b += n;
  };
  for (;;) {
    const ch = t[a - 1];
    if (ch === '{' && t.slice(a - 2, a) === '{{' && t.slice(b, b + 2) === '}}') add('highlight', 2);
    else if (ch === '~' && t.slice(a - 2, a) === '~~' && t.slice(b, b + 2) === '~~') add('strike', 2);
    else if (ch === '`') {
      const n = runAt(t, a - 1, -1, '`');
      if (runAt(t, b, 1, '`') !== n) return out;
      add('code', n);
    } else if (ch === ' ' && t[a - 2] === '`' && t[b] === ' ' && t[b + 1] === '`' && t.slice(a, b).includes('`')) {
      // `` a`b `` : the spaces belong to the markers.
      const n = runAt(t, a - 2, -1, '`');
      if (runAt(t, b + 1, 1, '`') !== n) return out;
      add('code', n + 1);
    } else if (ch === '*') {
      const n = Math.min(runAt(t, a - 1, -1, '*'), runAt(t, b, 1, '*'));
      if (n === 1 || n >= 3) add('italic', 1);
      if (n >= 2) add('bold', 2);
      if (!n) return out;
    } else return out;
  }
}

// Shrink text[a,b) past markers that wrap all of it.
function core(t: string, a: number, b: number): [number, number] {
  for (;;) {
    const s = t.slice(a, b);
    let n = 0;
    if (/^\{\{[^{}]+\}\}$/.test(s) || /^~~(?:(?!~~)[^])+~~$/.test(s)) n = 2;
    else if (s[0] === '`') {
      const r = runAt(s, 0, 1, '`');
      const inner = s.slice(r, -r);
      if (s.length > 2 * r && s.endsWith('`'.repeat(r)) && !(inner.match(/`+/g) ?? []).some((x) => x.length === r)) {
        n = r + (/^ .*`.* $/s.test(inner) ? 1 : 0);
      }
    } else if (s[0] === '*') {
      const r = Math.min(runAt(s, 0, 1, '*'), runAt(s, s.length - 1, -1, '*'), 3);
      if (s.length > 2 * r && r) {
        const inner = s.slice(r, -r);
        const runs = (inner.match(/\*+/g) ?? []).map((x) => x.length);
        // "**a** and **b**" isn't one bold span.
        if (!runs.some((x) => x >= r || (r === 3 && x > 0))) n = r;
      }
    }
    if (!n) return [a, b];
    a += n;
    b -= n;
  }
}

const OPENERS = /(?:\{\{|\*+|~~|`+)+$/;
const mirror = (s: string) => [...s].reverse().join('').replace(/\{/g, '}');

// A selection over several lines can take a line's closing markers but not
// its opening ones, or the other way round: leave out the odd ones.
function evenOut(t: string, a: number, b: number): [number, number] {
  const before = t.slice(t.lastIndexOf('\n', a - 1) + 1, a).match(OPENERS)?.[0];
  if (before && t.slice(a, b).endsWith(mirror(before)) && b - a > before.length) return [a, b - before.length];
  const inside = t.slice(a, b).match(/^(?:\{\{|\*+|~~|`+)+/)?.[0];
  if (inside && t.startsWith(mirror(inside), b) && b - a > inside.length) return [a + inside.length, b];
  return [a, b];
}

// Drop `kind` markers inside s, so wrapping all of it doesn't nest them.
function unmark(s: string, kind: Inline): string {
  switch (kind) {
    case 'bold': return s.replace(/\*\*([^\s*](?:[^*\n]*[^\s*])?)\*\*/g, '$1');
    case 'italic': return s.replace(/(^|[^*])\*([^\s*](?:[^*\n]*[^\s*])?)\*(?!\*)/g, '$1$2');
    case 'strike': return s.replace(/~~([^\s~](?:[^~\n]*[^\s~])?)~~/g, '$1');
  }
  return s;
}

// The stretches of text in the selection to format: one per line, without
// the line's lead, a task's trailing {…} block, or spaces at the ends.
function segments(t: string, from: number, to: number): [number, number][] {
  const out: [number, number][] = [];
  for (let ls = t.lastIndexOf('\n', from - 1) + 1; ls < to; ) {
    let le = t.indexOf('\n', ls);
    if (le < 0) le = t.length;
    const line = t.slice(ls, le);
    if (!NO_TEXT.test(line)) {
      let end = le;
      if (TASK.test(line)) end -= line.match(TASK_META)?.[0].length ?? 0;
      let a = Math.max(from, ls + line.match(LEAD)![0].length);
      let b = Math.min(to, end);
      while (a < b && /\s/.test(t[a])) a++;
      while (b > a && /\s/.test(t[b - 1])) b--;
      if (a < b) out.push([a, b]);
    }
    ls = le + 1;
  }
  return out;
}

// toggleInline wraps the selected text in kind's markers, line by line, or
// removes them when all of it has them already.
export function toggleInline(t: string, from: number, to: number, kind: Inline): Edit | null {
  const segs = segments(t, from, to).map((seg) => {
    const [a, b] = evenOut(t, ...seg);
    const [ca, cb] = core(t, a, b);
    const layers = layersAround(t, ca, cb);
    return { a, b, ca, cb, layers, has: layers.find((l) => l.kind === kind) };
  });
  if (!segs.length) return null;
  const off = segs.every((s) => s.has);

  // Pieces to replace, in order. The selection ends up on the text between.
  const cuts: { at: number; end: number; put: string }[] = [];
  let first = -1, last = -1; // selection, as offsets in t
  for (const s of segs) {
    let { a, b } = s;
    if (s.has) {
      const l = s.has;
      a = s.ca;
      b = s.cb;
      if (off) cuts.push({ at: l.a, end: l.a + l.open, put: '' }, { at: l.b, end: l.b + l.close, put: '' });
    } else {
      if (kind === 'code') {
        // Markdown inside code is literal, so the ticks go innermost.
        a = s.ca;
        b = s.cb;
      } else {
        // ...and other markers go outside code.
        const code = s.layers.find((l) => l.kind === 'code');
        if (code && code.a < a) { a = code.a; b = code.b + code.close; }
      }
      const text = t.slice(a, b);
      if (kind === 'highlight' && /[{}]/.test(text)) return null; // {{ }} can't hold braces
      let [open, close] = kind === 'code' ? ['', ''] : MARKS[kind];
      if (kind === 'code') {
        const n = longestRun(text);
        open = '`'.repeat(n + 1) + (n ? ' ' : '');
        close = (n ? ' ' : '') + '`'.repeat(n + 1);
      }
      const inner = unmark(text, kind);
      cuts.push({ at: a, end: a, put: open });
      if (inner !== text) cuts.push({ at: a, end: b, put: inner });
      cuts.push({ at: b, end: b, put: close });
    }
    if (first < 0) first = a;
    last = b;
  }

  const lo = Math.min(first, ...cuts.map((c) => c.at));
  const hi = Math.max(last, ...cuts.map((c) => c.end));
  let insert = '', pos = lo, selStart = -1, selEnd = -1;
  const copy = (to: number) => {
    if (selStart < 0 && first >= pos && first < to) selStart = lo + insert.length + first - pos;
    if (last > pos && last <= to) selEnd = lo + insert.length + last - pos;
    insert += t.slice(pos, to);
    pos = to;
  };
  for (const c of cuts) {
    copy(c.at);
    if (c.end > c.at && c.put && selStart < 0 && c.at === first) selStart = lo + insert.length;
    insert += c.put;
    pos = c.end;
    if (c.at < last && c.end === last && c.put) selEnd = lo + insert.length;
  }
  copy(hi);
  return { from: lo, to: hi, insert, selStart, selEnd };
}

// The whole lines the selection touches, without blank ones at either end.
function lineRange(t: string, from: number, to: number): { from: number; to: number; lines: string[] } | null {
  // A selection ending at the start of a line doesn't take that line.
  if (to > from && t[to - 1] === '\n') to--;
  let a = t.lastIndexOf('\n', from - 1) + 1;
  let b = t.indexOf('\n', to);
  if (b < 0) b = t.length;
  const lines = t.slice(a, b).split('\n');
  while (lines.length && !lines[0].trim()) a += lines.shift()!.length + 1;
  while (lines.length && !lines[lines.length - 1].trim()) b -= lines.pop()!.length + 1;
  return lines.length ? { from: a, to: b, lines } : null;
}

// Put `lines` in place of r. blank adds an empty line where the block would
// run into the text next to it.
function putLines(t: string, r: { from: number; to: number }, lines: string[], blank = { before: false, after: false }): Edit {
  const body = lines.join('\n');
  const prev = r.from > 0 ? t.slice(t.lastIndexOf('\n', r.from - 2) + 1, r.from - 1) : '';
  const nextEnd = t.indexOf('\n', r.to + 1);
  const next = r.to < t.length ? t.slice(r.to + 1, nextEnd < 0 ? undefined : nextEnd) : '';
  const pre = blank.before && prev.trim() ? '\n' : '';
  const post = blank.after && next.trim() ? '\n' : '';
  const start = r.from + pre.length;
  return { from: r.from, to: r.to, insert: pre + body + post, selStart: start, selEnd: start + body.length };
}

const quoteLine = (l: string) => (l.trim() ? '> ' + l : '>');
const ITEM = /^(\s*(?:>\s*)*)([-*+]|\d+[.)])\s+/;

// toggleLines makes the selected lines a quote or a list, or plain again
// when they all are one already.
export function toggleLines(t: string, from: number, to: number, kind: Lines): Edit | null {
  const r = lineRange(t, from, to);
  if (!r) return null;
  const full = r.lines.filter((l) => l.trim());
  if (kind === 'quote') {
    if (!full.every((l) => /^\s*>/.test(l))) return putLines(t, r, r.lines.map(quoteLine), { before: false, after: true });
    const out = r.lines.map((l) => l.replace(/^(\s*)> ?/, '$1'));
    // A callout's own line goes too; a custom title stays as text.
    const m = out[0].match(/^\s*\[![A-Za-z0-9-]+\]\s*(.*)$/);
    if (m) out.splice(0, 1, ...(m[1] || out.length === 1 ? [m[1]] : []));
    return putLines(t, r, out);
  }
  const is = (l: string) => {
    const m = l.match(ITEM);
    return !!m && /\d/.test(m[2]) === (kind === 'number');
  };
  if (full.every(is)) return putLines(t, r, r.lines.map((l) => l.replace(ITEM, '$1')));
  const counts = new Map<number, number>(); // per indent, for nested numbers
  return putLines(t, r, r.lines.map((l) => {
    if (!l.trim()) return l;
    const lead = l.match(/^\s*(?:>\s*)*/)![0];
    for (const k of counts.keys()) if (k > lead.length) counts.delete(k);
    const n = (counts.get(lead.length) ?? 0) + 1;
    counts.set(lead.length, n);
    return lead + (kind === 'number' ? `${n}. ` : '- ') + l.replace(ITEM, '$1').slice(lead.length);
  }));
}

// wrapCallout puts the selected lines in a "> [!type]" callout.
export function wrapCallout(t: string, from: number, to: number, type: string): Edit | null {
  const r = lineRange(t, from, to);
  return r && putLines(t, r, [`> [!${calloutMarker(type)}]`, ...r.lines.map(quoteLine)], { before: true, after: true });
}

// wrapCode puts the selected lines in a fenced code block.
export function wrapCode(t: string, from: number, to: number): Edit | null {
  const r = lineRange(t, from, to);
  if (!r) return null;
  const fence = '`'.repeat(Math.max(3, longestRun(r.lines.join('\n')) + 1));
  return putLines(t, r, [fence, ...r.lines, fence]);
}
