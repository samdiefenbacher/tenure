import { test } from 'node:test';
import assert from 'node:assert/strict';
import { splitSections } from './sections.js';

test('splits at ## headings and keeps the intro', () => {
  const s = splitSections('Intro paragraph.\n\n## First\nA\n\n### Sub\nB\n\n## Second\nC');
  assert.deepEqual(
    s.map((x) => x.heading),
    ['', 'First', 'Second'],
  );
  assert.equal(s[0].md, 'Intro paragraph.');
  assert.match(s[1].md, /^## First\nA\n\n### Sub\nB$/);
  assert.equal(s[2].md, '## Second\nC');
});

test('ignores headings inside fenced code', () => {
  const s = splitSections('## Code\n```python\n## not a heading\nx = 1\n```\nafter\n## Next\nz');
  assert.deepEqual(
    s.map((x) => x.heading),
    ['Code', 'Next'],
  );
  assert.match(s[0].md, /## not a heading/);
});

test('no headings means one section; empty input means none', () => {
  assert.equal(splitSections('just text').length, 1);
  assert.equal(splitSections('').length, 0);
  assert.equal(splitSections(undefined).length, 0);
});

test('strips trailing #s from headings', () => {
  assert.equal(splitSections('## Title ##\nx')[0].heading, 'Title');
});
