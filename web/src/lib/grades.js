// Display helpers for course grades and GPA (the grading itself happens on the server, store/grades.go).

/** Text color for a letter grade. */
export function letterColor(letter) {
  if (!letter) return 'text-[var(--faint)]';
  if (letter.startsWith('A')) return 'text-[var(--brand)]';
  if (letter.startsWith('B')) return 'text-[#8fc7ff]';
  if (letter.startsWith('C')) return 'text-[var(--warn)]';
  return 'text-[var(--bad)]';
}

export const fmtPct = (v) => (v == null ? '—' : `${Math.round(v * 10) / 10}%`);
export const fmtGpa = (v) => (v == null ? '—' : v.toFixed(2));

export const CATEGORY_LABEL = { quiz: 'Quiz', midterm: 'Midterm', final: 'Final' };
