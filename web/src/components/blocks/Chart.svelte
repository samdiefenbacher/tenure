<script>
  // Data chart: grouped bars, lines over categories, or a scatter of (x, y) points.
  import Figure from './Figure.svelte';
  import { SERIES, niceTicks, fmt, scale } from '../../lib/figures.js';

  let { block } = $props();
  const M = { l: 52, r: 16, t: 12, b: 40 };
  const Wp = 600, Hp = 280;
  const W = Wp + M.l + M.r, H = Hp + M.t + M.b;

  const kind = $derived(['bar', 'line', 'scatter'].includes(block.kind) ? block.kind : 'bar');
  const series = $derived((block.series ?? []).slice(0, kind === 'scatter' ? 3 : 4).map((s, i) => ({ ...s, color: SERIES[i] })));
  const cats = $derived(block.categories ?? series[0]?.values?.map((_, i) => String(i + 1)) ?? []);

  const ys = $derived(kind === 'scatter' ? series.flatMap((s) => (s.points ?? []).map((p) => +p[1])) : series.flatMap((s) => (s.values ?? []).map(Number)));
  const xs = $derived(kind === 'scatter' ? series.flatMap((s) => (s.points ?? []).map((p) => +p[0])) : []);
  const yDom = $derived(domain(ys, kind === 'bar', kind === 'scatter'));
  const xDom = $derived(domain(xs, false, true));

  function domain(vals, zero, pad) {
    const v = vals.filter(Number.isFinite);
    if (!v.length) return [0, 1];
    let lo = Math.min(...v), hi = Math.max(...v);
    if (pad) {
      const p = (hi - lo || 1) * 0.08; // keep dots off the frame
      (lo -= p), (hi += p);
      return [lo, hi];
    }
    if (zero || lo > 0 && lo < (hi - lo) * 0.5) lo = Math.min(lo, 0);
    if (zero) hi = Math.max(hi, 0);
    if (hi === lo) hi = lo + 1;
    const t = niceTicks(lo, hi, 5);
    const step = t.length > 1 ? t[1] - t[0] : 1;
    return [Math.min(lo, Math.floor(lo / step) * step), Math.max(hi, Math.ceil(hi / step) * step)];
  }

  const sy = $derived(scale(yDom[0], yDom[1], M.t + Hp, M.t));
  const sxs = $derived(scale(xDom[0], xDom[1], M.l, M.l + Wp));
  const yticks = $derived(niceTicks(yDom[0], yDom[1], 5));
  const xticks = $derived(niceTicks(xDom[0], xDom[1], 6));
  const band = $derived(Wp / Math.max(1, cats.length));
  const cx = (i) => M.l + band * (i + 0.5);

  // Bars: 4px rounded data-end, square at the baseline, 2px gap between neighbours.
  function bar(i, j, v) {
    const n = series.length;
    const inner = Math.min(band * 0.72, 56 * n);
    const w = (inner - (n - 1) * 2) / n;
    const x = cx(i) - inner / 2 + j * (w + 2);
    const y0 = sy(Math.max(0, yDom[0])), y1 = sy(v);
    const top = Math.min(y0, y1), h = Math.abs(y1 - y0);
    const r = Math.min(4, w / 2, h);
    if (v >= 0)
      return `M${x},${y0}V${top + r}Q${x},${top} ${x + r},${top}H${x + w - r}Q${x + w},${top} ${x + w},${top + r}V${y0}Z`;
    return `M${x},${y0}V${top + h - r}Q${x},${top + h} ${x + r},${top + h}H${x + w - r}Q${x + w},${top + h} ${x + w},${top + h - r}V${y0}Z`;
  }

  let tip = $state(null);
  let wrap = $state();
  function show(e, html) {
    const r = wrap.getBoundingClientRect();
    tip = { left: e.clientX - r.left, top: e.clientY - r.top, html };
  }
  const esc = (s) => String(s).replace(/[&<>"]/g, (c) => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;' })[c]);
  function catTip(e, i) {
    show(e, `<div class="text-[var(--faint)]">${esc(cats[i])}</div>` + series.map((s) => `<div class="flex items-center gap-2"><span class="h-2 w-2 rounded-full" style="background:${s.color}"></span>${esc(s.name ?? '')} <b class="font-mono ml-auto pl-3">${fmt(+s.values?.[i])}</b></div>`).join(''));
  }
  const rotate = $derived(cats.some((c) => String(c).length * 6.5 > band));
</script>

<Figure {block}>
  {#snippet legend()}
    {#if series.length > 1}
      <div class="mb-3 flex flex-wrap gap-x-5 gap-y-1.5 text-sm text-[var(--muted)]">
        {#each series as s}<span class="flex items-center gap-2"><span class="h-2.5 w-2.5 rounded-sm" style="background:{s.color}"></span>{s.name}</span>{/each}
      </div>
    {/if}
  {/snippet}

  <div bind:this={wrap} class="relative" role="presentation" onpointerleave={() => (tip = null)}>
    <svg viewBox="0 0 {W} {H + (rotate ? 30 : 0)}" class="mx-auto block h-auto w-full" style="max-width:{W}px" role="img" aria-label={block.title || 'Chart'}>
      <g stroke="rgb(255 255 255 / 0.06)">
        {#each yticks as t}<line x1={M.l} x2={M.l + Wp} y1={sy(t)} y2={sy(t)} />{/each}
      </g>
      <g fill="var(--faint)" font-size="11" font-family="var(--font-mono)">
        {#each yticks as t}<text x={M.l - 8} y={sy(t) + 4} text-anchor="end">{fmt(t)}</text>{/each}
        {#if kind === 'scatter'}
          {#each xticks as t}<text x={sxs(t)} y={M.t + Hp + 18} text-anchor="middle">{fmt(t)}</text>{/each}
        {:else}
          {#each cats as c, i}
            {#if rotate}
              <text x={cx(i)} y={M.t + Hp + 14} text-anchor="end" transform="rotate(-35 {cx(i)} {M.t + Hp + 14})" font-family="var(--font-sans)">{c}</text>
            {:else}
              <text x={cx(i)} y={M.t + Hp + 18} text-anchor="middle" font-family="var(--font-sans)">{c}</text>
            {/if}
          {/each}
        {/if}
      </g>
      <line x1={M.l} x2={M.l + Wp} y1={sy(Math.max(0, yDom[0]))} y2={sy(Math.max(0, yDom[0]))} stroke="rgb(255 255 255 / 0.3)" />
      {#if block.yLabel}<text x={14} y={M.t + Hp / 2} transform="rotate(-90 14 {M.t + Hp / 2})" text-anchor="middle" fill="var(--muted)" font-size="12">{block.yLabel}</text>{/if}
      {#if block.xLabel}<text x={M.l + Wp / 2} y={H + (rotate ? 30 : 0) - 4} text-anchor="middle" fill="var(--muted)" font-size="12">{block.xLabel}</text>{/if}

      {#if kind === 'bar'}
        {#each cats as _, i}
          {#each series as s, j}
            {#if Number.isFinite(+s.values?.[i])}<path d={bar(i, j, +s.values[i])} fill={s.color} />{/if}
          {/each}
          <rect x={cx(i) - band / 2} y={M.t} width={band} height={Hp} fill="transparent" role="presentation" onpointermove={(e) => catTip(e, i)} />
        {/each}
      {:else if kind === 'line'}
        {#each series as s}
          <path fill="none" stroke={s.color} stroke-width="2" stroke-linejoin="round"
            d={(s.values ?? []).map((v, i) => `${i ? 'L' : 'M'}${cx(i)},${sy(+v)}`).join('')} />
          {#each s.values ?? [] as v, i}<circle cx={cx(i)} cy={sy(+v)} r="4" fill={s.color} stroke="var(--elevated)" stroke-width="2" />{/each}
        {/each}
        {#each cats as _, i}
          <rect x={cx(i) - band / 2} y={M.t} width={band} height={Hp} fill="transparent" role="presentation" onpointermove={(e) => catTip(e, i)} />
        {/each}
      {:else}
        {#each series as s}
          {#each s.points ?? [] as p}
            <circle cx={sxs(+p[0])} cy={sy(+p[1])} r="4.5" fill={s.color} stroke="var(--elevated)" stroke-width="2" />
            <circle cx={sxs(+p[0])} cy={sy(+p[1])} r="10" fill="transparent" role="presentation"
              onpointermove={(e) => show(e, `${s.name ? `<div class="text-[var(--faint)]">${esc(s.name)}</div>` : ''}<span class="font-mono">(${fmt(+p[0])}, ${fmt(+p[1])})</span>`)} />
          {/each}
        {/each}
      {/if}
    </svg>
    {#if tip}<div class="fig-tip" style="left:{tip.left}px;top:{tip.top}px">{@html tip.html}</div>{/if}
  </div>
</Figure>
