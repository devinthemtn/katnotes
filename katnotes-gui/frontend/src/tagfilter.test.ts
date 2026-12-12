import { test } from 'node:test';
import assert from 'node:assert/strict';
import { matchesTag, tagNeedle } from './tagfilter.ts';

test('needle drops # and case', () => {
  assert.equal(tagNeedle('  #Work '), 'work');
  assert.equal(tagNeedle('##a'), 'a');
  assert.equal(tagNeedle(''), '');
});

test('matches substrings in any field', () => {
  assert.ok(matchesTag('', 'anything'));
  assert.ok(matchesTag('#', 'anything'));
  assert.ok(matchesTag('ork', 'work'));
  assert.ok(matchesTag('#WO', 'work'));
  assert.ok(matchesTag('proj', 'saved', 'project/x'));
  assert.ok(!matchesTag('home', 'work'));
  assert.ok(!matchesTag('x', 'a', 'b'));
});
