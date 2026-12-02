<script>
  // Coordinate-plane figure: function graphs, parametric curves, shaded areas, points and vectors.
  import Figure from './Figure.svelte';
  import { compileFn } from '../../lib/mathcheck.js';
  import { md } from '../../lib/markdown.js';
  import { SERIES, niceTicks, fmt, scale, uid } from '../../lib/figures.js';

  let { block } = $props();
  const id = uid('plot');
  const N = 600;
  const M = { l: 40, r: 18, t: 14, b: 30 };

  const fns = $derived(
    (block.functions ?? []).map((f, i) => {
      const color = SERIES[i] ?? '#8f8f8f';
      try {
        if (f.x && f.y) return { ...f, color, px: compileFn(f.x, 't'), py: compileFn(f.y, 't') };
        return { ...f, color, f: compileFn(f.expr ?? f.y ?? '') };
      } catch {
        return null;
      }
    }).filter(Boolean),
  );

  const xr = $derived(validRange(block.x) ?? [-5, 5]);
  const yr = $derived.by(() => {
    const given = validRange(block.y);
    if (given) return given;
    const ys = [];
    for (const f of fns) {
      if (!f.f) continue;
      const [a, b] = f.domain ?? xr;
      for (let i = 0; i <= 200; i++) ys.push(f.f(a + ((b - a) * i) / 200));
    }
    for (const p of block.points ?? []) ys.push(+p.y);
    for (const s of block.segments ?? []) ys.push(+s.from?.[1], +s.to?.[1]);
    const ok = ys.filter(Number.isFinite).sort((a, b) => a - b);
    if (!ok.length) return [-5, 5];
    // ignore the extreme 2% so an asymptote doesn't flatten everything else
    let lo = ok[Math.floor(ok.length * 0.02)], hi = ok[Math.ceil(ok.length * 0.98) - 1];
    lo = Math.min(lo, 0);
    hi = Math.max(hi, 0);
    const pad = (hi - lo || 2) * 0.1;
    return [lo - pad, hi + pad];
  });

  function validRange(r) {
    return Array.isArray(r) && r.length === 2 && Number.isFinite(+r[0]) && Number.isFinite(+r[1]) && +r[1] > +r[0] ? [+r[0], +r[1]] : null;
  }

  // Plot area size; equalAspect keeps one unit the same length on both axes.
  const dims = $derived.by(() => {
    let w = 600, h = 360;
    if (block.equalAspect) {
      const ratio = (yr[1] - yr[0]) / (xr[1] - xr[0]);
      h = w * ratio;
      if (h > 480) (h = 480), (w = h / ratio);
      if (h < 200) (h = 200), (w = Math.min(600, h / ratio));
    }
    return { w, h };
  });
  const W = $derived(dims.w + M.l + M.r);
  const H = $derived(dims.h + M.t + M.b);
  const sx = $derived(scale(xr[0], xr[1], M.l, M.l + dims.w));
  const sy = $derived(scale(yr[0], yr[1], M.t + dims.h, M.t));
  const xticks = $derived(niceTicks(xr[0], xr[1], Math.max(4, Math.round(dims.w / 70))));
  const yticks = $derived(niceTicks(yr[0], yr[1], Math.max(4, Math.round(dims.h / 55))));
  const ax = $derived(yr[0] <= 0 && yr[1] >= 0 ? sy(0) : M.t + dims.h); // where the x-axis sits
  const ay = $derived(xr[0] <= 0 && xr[1] >= 0 ? sx(0) : M.l);

  function path(pts) {
    const span = yr[1] - yr[0];
    let d = '', pen = false, prev = null;
    for (const [x, y] of pts) {
      if (!Number.isFinite(x) || !Number.isFinite(y) || Math.abs(y - yr[0]) > 20 * span) {
        pen = false;
        prev = null;
        continue;
      }
      // a huge jump between neighbours is an asymptote, not a steep line
      if (prev && Math.abs(y - prev[1]) > 1.5 * span) pen = false;
      d += `${pen ? 'L' : 'M'}${sx(x).toFixed(2)},${sy(y).toFixed(2)}`;
      pen = true;
      prev = [x, y];
    }
    return d;
  }

  function curve(f) {
    const pts = [];
    if (f.px) {
      const [a, b] = validRange(f.t) ?? [0, 2 * Math.PI];
      for (let i = 0; i <= N; i++) {
        const t = a + ((b - a) * i) / N;
        pts.push([f.px(t), f.py(t)]);
      }
    } else {
      const [a, b] = validRange(f.domain) ?? xr;
      for (let i = 0; i <= N; i++) {
        const x = a + ((b - a) * i) / N;
        pts.push([x, f.f(x)]);
      }
    }
    return path(pts);
  }

  const areas = $derived(
    (block.areas ?? []).map((a, i) => {
      try {
        const top = compileFn(a.expr);
        const low = compileFn(a.lower ?? '0');
        const [from, to] = [+a.from, +a.to];
        if (!(to > from)) return null;
        const up = [], down = [];
        for (let k = 0; k <= 200; k++) {
          const x = from + ((to - from) * k) / 200;
          const y1 = top(x), y0 = low(x);
          if (!Number.isFinite(y1) || !Number.isFinite(y0)) continue;
          up.push(`${sx(x).toFixed(2)},${sy(y1).toFixed(2)}`);
          down.unshift(`${sx(x).toFixed(2)},${sy(y0).toFixed(2)}`);
        }
        const fnIdx = fns.findIndex((f) => f.expr === a.expr);
        return { d: 'M' + [...up, ...down].join('L') + 'Z', color: fns[fnIdx]?.color ?? SERIES[i] ?? SERIES[0], label: a.label, cx: sx((from + to) / 2), cy: sy((top((from + to) / 2) + low((from + to) / 2)) / 2) };
      } catch {
        return null;
      }
    }).filter(Boolean),
  );

  const legendItems = $derived(fns.filter((f) => f.label));

  // Hover: a crosshair with each graph's value at x.
  let svgEl = $state();
  let hover = $state(null);
  function onmove(e) {
    const explicit = fns.filter((f) => f.f);
    if (!explicit.length || !svgEl) return;
    const pt = svgEl.createSVGPoint();
    pt.x = e.clientX;
    pt.y = e.clientY;
    const p = pt.matrixTransform(svgEl.getScreenCTM().inverse());
    if (p.x < M.l || p.x > M.l + dims.w) return (hover = null);
    const x = xr[0] + ((p.x - M.l) / dims.w) * (xr[1] - xr[0]);
    const rect = svgEl.getBoundingClientRect();
    hover = {
      px: p.x,
      left: ((p.x / W) * rect.width),
      x,
      rows: explicit
        .filter((f) => { const [a, b] = validRange(f.domain) ?? xr; return x >= a && x <= b; })
        .map((f) => ({ color: f.color, label: f.label, y: f.f(x) }))
        .filter((r) => Number.isFinite(r.y)),
    };
  }
</script>

<Figure {block}>
  {#snippet legend()}
    {#if legendItems.length}
      <div class="mb-3 flex flex-wrap gap-x-5 gap-y-1.5 text-sm">
        {#each legendItems as f}
          <span class="flex items-center gap-2 text-[var(--muted)]">
            <svg width="18" height="8" aria-hidden="true"><line x1="1" y1="4" x2="17" y2="4" stroke={f.color} stroke-width="2.5" stroke-dasharray={f.dashed ? '4 3' : ''} stroke-linecap="round" /></svg>
            <span class="prose prose-sm">{@html md(f.label)}</span>
          </span>
        {/each}
      </div>
    {/if}
  {/snippet}

  <svg bind:this={svgEl} viewBox="0 0 {W} {H}" class="mx-auto block h-auto w-full" style="max-width:{W}px" role="img" aria-label={block.title || 'Graph'}
    onpointermove={onmove} onpointerleave={() => (hover = null)}>
    <defs>
      <clipPath id="{id}-clip"><rect x={M.l} y={M.t} width={dims.w} height={dims.h} /></clipPath>
      {#each SERIES as c, i}
        <marker id="{id}-arrow{i}" viewBox="0 0 10 10" refX="9" refY="5" markerWidth="7" markerHeight="7" orient="auto-start-reverse"><path d="M0,0 L10,5 L0,10 z" fill={c} /></marker>
      {/each}
    </defs>

    <!-- grid -->
    <g stroke="rgb(255 255 255 / 0.06)" stroke-width="1">
      {#each xticks as t}<line x1={sx(t)} x2={sx(t)} y1={M.t} y2={M.t + dims.h} />{/each}
      {#each yticks as t}<line x1={M.l} x2={M.l + dims.w} y1={sy(t)} y2={sy(t)} />{/each}
    </g>
    <!-- axes -->
    <g stroke="rgb(255 255 255 / 0.35)" stroke-width="1.25">
      <line x1={M.l} x2={M.l + dims.w} y1={ax} y2={ax} />
      <line x1={ay} x2={ay} y1={M.t} y2={M.t + dims.h} />
    </g>
    <g fill="var(--faint)" font-size="11" font-family="var(--font-mono)">
      {#each xticks as t}{#if Math.abs(t) > 1e-9 || ay === M.l}<text x={sx(t)} y={Math.min(ax + 15, M.t + dims.h + 18)} text-anchor="middle">{fmt(t)}</text>{/if}{/each}
      {#each yticks as t}{#if Math.abs(t) > 1e-9 || ax === M.t + dims.h}<text x={Math.max(ay - 6, M.l - 6)} y={sy(t) + 4} text-anchor="end">{fmt(t)}</text>{/if}{/each}
    </g>
    {#if block.xLabel}<text x={M.l + dims.w} y={ax - 7} text-anchor="end" fill="var(--muted)" font-size="12" font-style="italic">{block.xLabel}</text>{/if}
    {#if block.yLabel}<text x={ay + 7} y={M.t + 11} fill="var(--muted)" font-size="12" font-style="italic">{block.yLabel}</text>{/if}

    <g clip-path="url(#{id}-clip)">
      {#each areas as a}<path d={a.d} fill={a.color} fill-opacity="0.22" />{/each}
      {#each fns as f}
        <path d={curve(f)} fill="none" stroke={f.color} stroke-width="2.25" stroke-linejoin="round" stroke-linecap="round" stroke-dasharray={f.dashed ? '6 5' : ''} />
      {/each}
      {#each block.segments ?? [] as s, i}
        {#if s.from && s.to}
          <line x1={sx(+s.from[0])} y1={sy(+s.from[1])} x2={sx(+s.to[0])} y2={sy(+s.to[1])} stroke={SERIES[i % SERIES.length]} stroke-width="2"
            stroke-dasharray={s.dashed ? '5 4' : ''} marker-end={s.arrow ? `url(#${id}-arrow${i % SERIES.length})` : ''} />
        {/if}
      {/each}
      {#each block.points ?? [] as p}
        <circle cx={sx(+p.x)} cy={sy(+p.y)} r="4.5" fill={p.open ? 'var(--elevated)' : 'var(--text)'} stroke={p.open ? 'var(--text)' : 'var(--elevated)'} stroke-width="2" />
      {/each}
    </g>

    <!-- labels (HTML so they can hold math) -->
    {#each block.segments ?? [] as s}
      {#if s.label && s.from && s.to}
        <foreignObject x={sx((+s.from[0] + +s.to[0]) / 2) + 6} y={sy((+s.from[1] + +s.to[1]) / 2) - 26} width="160" height="30">
          <div class="prose prose-sm fig-label">{@html md(s.label)}</div>
        </foreignObject>
      {/if}
    {/each}
    {#each block.points ?? [] as p}
      {#if p.label}
        <foreignObject x={sx(+p.x) + 7} y={sy(+p.y) - 28} width="160" height="30">
          <div class="prose prose-sm fig-label">{@html md(p.label)}</div>
        </foreignObject>
      {/if}
    {/each}
    {#each areas as a}
      {#if a.label}
        <foreignObject x={a.cx - 80} y={a.cy - 14} width="160" height="30">
          <div class="prose prose-sm fig-label text-center">{@html md(a.label)}</div>
        </foreignObject>
      {/if}
    {/each}

    {#if hover}
      <line x1={hover.px} x2={hover.px} y1={M.t} y2={M.t + dims.h} stroke="rgb(255 255 255 / 0.25)" stroke-dasharray="3 3" pointer-events="none" />
      {#each hover.rows as r}
        {#if r.y >= yr[0] && r.y <= yr[1]}<circle cx={hover.px} cy={sy(r.y)} r="4" fill={r.color} stroke="var(--elevated)" stroke-width="2" pointer-events="none" />{/if}
      {/each}
    {/if}
    <rect x={M.l} y={M.t} width={dims.w} height={dims.h} fill="transparent" />
  </svg>

  {#if hover?.rows.length}
    <div class="fig-tip" style="left:{hover.left}px">
      <div class="font-mono text-[var(--faint)]">x = {fmt(hover.x)}</div>
      {#each hover.rows as r}
        <div class="flex items-center gap-2"><span class="h-2 w-2 rounded-full" style="background:{r.color}"></span><span class="font-mono">{fmt(r.y)}</span></div>
      {/each}
    </div>
  {/if}
</Figure>
