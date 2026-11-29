// Splits lesson markdown into its "##" sections so each one can carry an "Ask about this" thread.
// Headings inside fenced code blocks (e.g. Python "## comments") are not section breaks.

/** @returns {{ heading: string, md: string }[]} */
export function splitSections(md) {
  const lines = String(md ?? '').split('\n');
  const out = [];
  let cur = { heading: '', lines: [] };
  let fence = null;
  for (const line of lines) {
    const f = line.match(/^\s*(`{3,}|~{3,})/);
    if (f) {
      if (!fence) fence = f[1][0];
      else if (f[1][0] === fence) fence = null;
    }
    const h = !fence && line.match(/^##\s+(.+?)\s*#*\s*$/);
    if (h) {
      if (cur.lines.join('').trim()) out.push(cur);
      cur = { heading: h[1].trim(), lines: [] };
    }
    cur.lines.push(line);
  }
  if (cur.lines.join('').trim()) out.push(cur);
  return out.map((s) => ({ heading: s.heading, md: s.lines.join('\n').trim() }));
}
