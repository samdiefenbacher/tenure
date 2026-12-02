// Symbolic-equivalence checking by numeric sampling with math.js.
import { create, all } from 'mathjs';

const math = create(all, {});
const VARS = new Set(['x', 'y', 'z', 't', 'n', 'a', 'b', 'c', 'k', 'r', 'u', 'v', 'w', 's', 'm', 'p', 'q']);
const CONSTS = new Set(['pi', 'e', 'i', 'Infinity', 'phi', 'tau']);

function normalize(src) {
  let s = String(src ?? '').trim();
  if (!s) return '';
  s = s
    .replace(/[⋅·×∙]/g, '*')
    .replace(/÷/g, '/')
    .replace(/−/g, '-')
    .replace(/π/g, 'pi')
    .replace(/√\s*\(/g, 'sqrt(')
    .replace(/√\s*([0-9a-z]+)/gi, 'sqrt($1)')
    .replace(/\bln\s*\(/g, 'log(')
    .replace(/\bln\s+([0-9a-z]+)/gi, 'log($1)')
    .replace(/\\left|\\right/g, '')
    .replace(/\$/g, '');
  // "x = 3" / "y = 2x+1" → keep the right-hand side
  if (s.includes('=') && !s.includes('==')) s = s.split('=').pop();
  return s.trim();
}

function parse(src) {
  const node = math.parse(normalize(src));
  // Split multi-letter symbols made of single-letter variables ("xy" → x*y).
  return node.transform((n) => {
    if (n.isSymbolNode && n.name.length > 1 && !CONSTS.has(n.name) && !(n.name in math) && /^[a-z]+$/.test(n.name)) {
      const parts = n.name.split('').map((c) => new math.SymbolNode(c));
      return parts.reduce((acc, p) => new math.OperatorNode('*', 'multiply', [acc, p]));
    }
    return n;
  });
}

function symbols(node) {
  const out = new Set();
  node.traverse((n, path, parent) => {
    if (n.isSymbolNode && !(parent && parent.isFunctionNode && parent.fn === n) && !CONSTS.has(n.name) && !(n.name in math)) {
      out.add(n.name);
    }
  });
  return out;
}

function toNumber(v) {
  if (typeof v === 'number') return v;
  if (v && typeof v.toNumber === 'function') {
    try {
      return v.toNumber();
    } catch {
      return NaN;
    }
  }
  if (v && v.isComplex) return Math.abs(v.im) < 1e-12 ? v.re : NaN;
  return NaN;
}

function close(a, b) {
  const tol = 1e-6 * Math.max(1, Math.abs(a), Math.abs(b));
  return Math.abs(a - b) <= tol;
}

/** Returns { ok: boolean, error?: string } */
export function checkEquivalent(student, expected) {
  let s, e;
  try {
    e = parse(expected);
  } catch (err) {
    return { ok: false, error: 'Answer key could not be parsed: ' + err.message };
  }
  try {
    s = parse(student);
  } catch (err) {
    return { ok: false, error: "Couldn't read that expression: " + err.message };
  }
  const vars = [...new Set([...symbols(s), ...symbols(e)])];
  const unknown = vars.filter((v) => !VARS.has(v));
  if (unknown.length && !symbols(e).has(unknown[0])) {
    return { ok: false, error: `Unexpected symbol "${unknown[0]}"` };
  }
  const sc = s.compile();
  const ec = e.compile();
  let valid = 0;
  for (let i = 0; i < 40 && valid < 12; i++) {
    const scope = {};
    for (const v of vars) scope[v] = (Math.random() * 4 - 2) * (i < 20 ? 1 : 3) + 0.1;
    let a, b;
    try {
      a = toNumber(sc.evaluate(scope));
      b = toNumber(ec.evaluate(scope));
    } catch {
      continue;
    }
    if (!Number.isFinite(a) || !Number.isFinite(b)) continue;
    if (!close(a, b)) return { ok: false };
    valid++;
    if (vars.length === 0) break;
  }
  if (valid === 0) return { ok: false, error: 'Could not evaluate the expression' };
  return { ok: true };
}

/** Pretty-print an answer key as LaTeX for display. */
export function toTex(expr) {
  try {
    return parse(expr).toTex({ parenthesis: 'auto', implicit: 'hide' });
  } catch {
    return String(expr);
  }
}

/** Compile a plot expression into a numeric function of the given variable (NaN where undefined). */
export function compileFn(expr, variable = 'x') {
  const c = parse(expr).compile();
  return (v) => {
    try {
      return toNumber(c.evaluate({ [variable]: v }));
    } catch {
      return NaN;
    }
  };
}
