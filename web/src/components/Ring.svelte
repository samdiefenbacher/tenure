<script>
  let { value = 0, size = 120, stroke = 10, label = '', sub = '' } = $props();
  const r = $derived((size - stroke) / 2);
  const c = $derived(2 * Math.PI * r);
  const pct = $derived(Math.max(0, Math.min(100, value)));
  const id = `ring-${Math.random().toString(36).slice(2)}`;
</script>

<div class="relative inline-grid place-items-center" style="width:{size}px;height:{size}px">
  <svg width={size} height={size} class="-rotate-90">
    <defs>
      <linearGradient id={id} x1="0" y1="0" x2="1" y2="1">
        <stop offset="0" stop-color="var(--accent)" />
        <stop offset="1" stop-color="var(--accent-2)" />
      </linearGradient>
    </defs>
    <circle cx={size / 2} cy={size / 2} {r} fill="none" stroke="rgb(255 255 255 / 0.08)" stroke-width={stroke} />
    <circle
      cx={size / 2}
      cy={size / 2}
      {r}
      fill="none"
      stroke="url(#{id})"
      stroke-width={stroke}
      stroke-linecap="round"
      stroke-dasharray={c}
      stroke-dashoffset={c * (1 - pct / 100)}
      style="transition: stroke-dashoffset 1.1s cubic-bezier(.2,.8,.2,1); filter: drop-shadow(0 0 8px hsl(var(--hue) 90% 65% / .55))"
    />
  </svg>
  <div class="absolute inset-0 grid place-items-center text-center">
    <div>
      <div class="font-display font-bold leading-none" style="font-size:{size * 0.24}px">{label || `${Math.round(pct)}%`}</div>
      {#if sub}<div class="mt-1 text-[11px] text-[var(--muted)]">{sub}</div>{/if}
    </div>
  </div>
</div>
