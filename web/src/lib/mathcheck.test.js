// Run with `npm test` (Node's built-in test runner).
import { test } from 'node:test';
import assert from 'node:assert/strict';
import { checkEquivalent, toTex } from './mathcheck.js';

const same = (a, b) => assert.equal(checkEquivalent(a, b).ok, true, `${a} should equal ${b}`);
const diff = (a, b) => assert.equal(checkEquivalent(a, b).ok, false, `${a} should not equal ${b}`);

test('accepts algebraically equivalent forms', () => {
  same('2x+2', '2*(x+1)');
  same('x*2 + 2', '2x+2');
  same('(x+1)^2', 'x^2 + 2x + 1');
  same('sin(x)^2 + cos(x)^2', '1');
  same('e^(2x)', 'exp(2*x)');
  same('1/2', '0.5');
  same('sqrt(2)/2', '1/sqrt(2)');
  same('pi/4', '0.7853981633974483');
});

test('rejects different expressions', () => {
  diff('2x+1', '2x+2');
  diff('x^2', 'x^3');
  diff('3', '4');
  diff('sin(x)', 'cos(x)');
});

test('normalizes unicode and "x =" prefixes', () => {
  same('x = 3', '3');
  same('2·x', '2*x');
  same('√(4)', '2');
  same('π', 'pi');
  same('3 − 1', '2');
  same('ln(e)', '1');
});

test('implicit multiplication of single-letter variables', () => {
  same('xy', 'x*y');
  same('2ab', '2*a*b');
});

test('reports unreadable input instead of throwing', () => {
  const r = checkEquivalent('2x+', '2x');
  assert.equal(r.ok, false);
  assert.ok(r.error);
  assert.equal(checkEquivalent('', '1').ok, false);
});

test('toTex renders an answer key', () => {
  assert.match(toTex('sqrt(2)/2'), /sqrt/);
  assert.equal(toTex('***'), '***');
});
