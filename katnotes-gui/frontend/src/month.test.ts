import { test } from 'node:test';
import assert from 'node:assert/strict';
import { shiftMonth, monthLabel, weeks, shiftDay, dayIn } from './month.ts';

test('shiftMonth crosses years', () => {
  assert.equal(shiftMonth('2026-12', 1), '2027-01');
  assert.equal(shiftMonth('2026-01', -1), '2025-12');
  assert.equal(shiftMonth('2026-05', -17), '2024-12');
  assert.equal(shiftMonth('2026-05', 0), '2026-05');
});

test('monthLabel', () => assert.equal(monthLabel('2026-12'), 'December 2026'));

test('weeks pads both ends to rows of 7', () => {
  const w = weeks(2, Array.from({ length: 31 }, (_, i) => i + 1));
  assert.equal(w.length, 5);
  assert.deepEqual(w[0], [null, null, 1, 2, 3, 4, 5]);
  assert.deepEqual(w[4], [27, 28, 29, 30, 31, null, null]);
  assert.equal(weeks(0, Array(28).fill(1)).length, 4);
});

test('shiftDay and dayIn', () => {
  assert.equal(shiftDay('2026-12-31', 1), '2027-01-01');
  assert.equal(shiftDay('2028-03-01', -1), '2028-02-29');
  assert.equal(dayIn('2026-02', '2026-01-31'), '2026-02-28');
  assert.equal(dayIn('2026-03', '2026-02-05'), '2026-03-05');
});
