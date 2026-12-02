// Shared helpers for figure blocks (plot, chart, venn): scales, ticks and the categorical palette.

// Categorical slots, stepped for the dark surface and validated as an ordered set (blue, orange, aqua, yellow).
export const SERIES = ['#3987e5', '#d95926', '#199e70', '#c98500'];

/** "Nice" tick values covering [min, max] with about `count` steps. */
export function niceTicks(min, max, count = 6) {
  if (!(max > min)) return [min];
  const raw = (max - min) / count;
  const mag = 10 ** Math.floor(Math.log10(raw));
  const step = [1, 2, 2.5, 5, 10].map((m) => m * mag).find((s) => s >= raw) ?? 10 * mag;
  const out = [];
  for (let v = Math.ceil(min / step) * step; v <= max + step * 1e-9; v += step) out.push(+v.toFixed(10));
  return out;
}

export function fmt(v) {
  if (!Number.isFinite(v)) return '';
  const a = Math.abs(v);
  if (a !== 0 && (a >= 1e5 || a < 1e-3)) return v.toExponential(1);
  return String(+v.toFixed(3));
}

export const scale = (d0, d1, r0, r1) => (v) => r0 + ((v - d0) / (d1 - d0)) * (r1 - r0);

let n = 0;
export const uid = (p) => `${p}${++n}`;
