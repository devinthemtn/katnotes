import { test } from 'node:test';
import assert from 'node:assert/strict';
import { SLASH, calloutItems, expandSlash, matchSlash } from './slash.ts';
import { setCallouts } from './callouts.ts';

const cmd = (name: string) => SLASH.find((c) => c.name === name)!;

test('/callout and /cc leave a bare "/" for the type picker', () => {
  assert.deepEqual(expandSlash('/callout', 8, cmd('callout')), { line: '/', col: 1 });
  assert.deepEqual(expandSlash('text /cc', 8, cmd('cc')), { line: 'text /', col: 6 });
  assert.deepEqual(expandSlash('/cal', 4, cmd('callout')), { line: '/', col: 1 });
});

test('picking a callout type', () => {
  setCallouts({ idea: { color: 'teal' } });
  const items = calloutItems();
  const note = items.find((c) => c.name === 'note')!;
  assert.deepEqual(expandSlash('/', 1, note), { line: '> [!NOTE]\n> ', col: 12 });
  const warn = matchSlash('wa', items)[0];
  assert.equal(warn.name, 'warning');
  assert.equal(warn.desc(), '⚠️ Warning');
  const r = expandSlash('Back up first /wa', 17, warn)!;
  assert.equal(r.line, '> [!WARNING]\n> Back up first');
  assert.equal(r.col, r.line.length);
  const idea = items.find((c) => c.name === 'idea')!;
  assert.equal(expandSlash('/id', 3, idea)!.line, '> [!idea]\n> ');
  setCallouts({});
});
