<script>
  // Venn diagram of 2 or 3 sets inside a universe, with elements written in their regions and chosen regions shaded.
  import Figure from './Figure.svelte';
  import { SERIES, uid } from '../../lib/figures.js';

  let { block } = $props();
  const id = uid('venn');
  const sets = $derived((block.sets ?? []).slice(0, 3).map(String));
  const three = $derived(sets.length === 3);

  // Geometry in a 400×300 box. Region spots are keyed by a bitmask of the sets they're inside (bit i = sets[i]).
  const G = {
    2: { circles: [[150, 150, 100], [250, 150, 100]], spots: { 1: [95, 150], 2: [305, 150], 3: [200, 150] }, labels: [[78, 52], [322, 52]] },
    3: { circles: [[165, 118, 85], [235, 118, 85], [200, 185, 85]], spots: { 1: [123, 98], 2: [277, 98], 4: [200, 238], 3: [200, 82], 5: [154, 172], 6: [246, 172], 7: [200, 142] }, labels: [[92, 36], [308, 36], [292, 272]] },
  };
  const g = $derived(G[three ? 3 : 2]);

  function mask(key) {
    const k = String(key).trim();
    if (/^(none|outside|neither|complement|u|universe)$/i.test(k) || k === '') return 0;
    let m = 0;
    for (const part of k.split(/\s*[&∩,]\s*/)) {
      const i = sets.indexOf(part);
      if (i < 0) return -1;
      m |= 1 << i;
    }
    return m;
  }

  const regions = $derived(Object.entries(block.regions ?? {}).map(([k, els]) => ({ m: mask(k), els: (els ?? []).map(String) })).filter((r) => r.m >= 0 && r.els.length));
  const shaded = $derived((block.shade ?? []).map(mask).filter((m) => m >= 0));
  const outside = $derived(regions.filter((r) => r.m === 0).flatMap((r) => r.els));

  // wrap a region's elements into short lines
  function lines(els) {
    const per = els.join(', ').length > 14 ? (three ? 2 : 3) : 99;
    const out = [];
    for (let i = 0; i < els.length; i += per) out.push(els.slice(i, i + per).join(', '));
    return out;
  }
</script>

<Figure {block}>
  {#if sets.length >= 2}
    <svg viewBox="0 0 400 300" class="mx-auto block h-auto w-full max-w-[480px]" role="img" aria-label={block.title || `Venn diagram of ${sets.join(', ')}`}>
      <defs>
        {#each g.circles as [x, y, r], i}<clipPath id="{id}-c{i}"><circle cx={x} cy={y} {r} /></clipPath>{/each}
        {#each shaded as m}
          <mask id="{id}-m{m}">
            <rect x="0" y="0" width="400" height="300" fill="white" />
            {#each g.circles as [x, y, r], i}{#if !(m & (1 << i))}<circle cx={x} cy={y} {r} fill="black" />{/if}{/each}
          </mask>
        {/each}
      </defs>

      <rect x="12" y="8" width="376" height="284" rx="10" fill="none" stroke="rgb(255 255 255 / 0.3)" />
      {#if block.universe}<text x="24" y="28" fill="var(--muted)" font-size="14" font-style="italic">{block.universe}</text>{/if}

      <!-- shaded regions: inside every included circle, outside every excluded one -->
      {#each shaded as m}
        {@const inc = g.circles.map((_, i) => i).filter((i) => m & (1 << i))}
        {#snippet nest(k)}
          {#if k < inc.length}
            <g clip-path="url(#{id}-c{inc[k]})">{@render nest(k + 1)}</g>
          {:else}
            <rect x="12" y="8" width="376" height="284" rx="10" fill={SERIES[0]} fill-opacity="0.38" mask="url(#{id}-m{m})" />
          {/if}
        {/snippet}
        {@render nest(0)}
      {/each}

      {#each g.circles as [x, y, r], i}
        <circle cx={x} cy={y} {r} fill="none" stroke="var(--text)" stroke-opacity="0.75" stroke-width="1.75" />
        <text x={g.labels[i][0]} y={g.labels[i][1]} text-anchor="middle" fill="var(--text)" font-size="16" font-style="italic" font-weight="500">{sets[i]}</text>
      {/each}

      <g fill="var(--text)" font-size="13" font-family="var(--font-mono)" text-anchor="middle">
        {#each regions.filter((r) => r.m > 0 && g.spots[r.m]) as r}
          {@const ls = lines(r.els)}
          {#each ls as l, j}<text x={g.spots[r.m][0]} y={g.spots[r.m][1] + 4 + (j - (ls.length - 1) / 2) * 16}>{l}</text>{/each}
        {/each}
        {#if outside.length}
          <text x="28" y="280" text-anchor="start">{outside.join(', ')}</text>
        {/if}
      </g>
    </svg>
  {/if}
</Figure>
