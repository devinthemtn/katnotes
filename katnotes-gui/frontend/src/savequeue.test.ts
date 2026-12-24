import { test } from 'node:test';
import assert from 'node:assert/strict';
import { SaveQueue } from './savequeue.ts';

function gate() {
  let open!: () => void;
  const wait = new Promise<void>((r) => { open = r; });
  return { wait, open };
}

test('typing during a save leaves the note unsaved', async () => {
  const q = new SaveQueue();
  const g = gate();
  const started = gate();
  q.edited();
  const p = q.run(async (upToDate) => { started.open(); await g.wait; return upToDate(); });
  await started.wait;
  q.edited();
  g.open();
  assert.equal(await p, false);
  assert.equal(await q.run(async (upToDate) => upToDate()), true);
});

test('saves run one at a time, in order, even after one fails', async () => {
  const q = new SaveQueue();
  const g = gate();
  const log: string[] = [];
  const a = q.run(async () => { log.push('a'); await g.wait; log.push('a done'); throw new Error('disk full'); });
  const b = q.run(async () => { log.push('b'); });
  await new Promise((r) => setTimeout(r, 5));
  assert.deepEqual(log, ['a']);
  g.open();
  await assert.rejects(a, /disk full/);
  await b;
  assert.deepEqual(log, ['a', 'a done', 'b']);
});
