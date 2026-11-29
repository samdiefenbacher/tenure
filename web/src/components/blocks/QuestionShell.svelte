<script>
  import { CircleCheck, CircleX, CircleDot } from '@lucide/svelte';
  let { block, index = 0, result = null, kind = 'Question', children, actions, feedback } = $props();
  const pts = $derived(block.points ?? 1);
  const status = $derived(!result ? null : result.correct ? 'good' : result.score > 0 ? 'partial' : 'bad');
</script>

<section
  class="glass relative overflow-hidden p-5 transition-all duration-500 sm:p-6
  {status === 'good' ? 'shadow-[0_0_0_1px_rgb(52_211_153/0.4),0_20px_60px_-30px_rgb(52_211_153/0.6)]' : ''}
  {status === 'bad' ? 'shadow-[0_0_0_1px_rgb(251_113_133/0.4)]' : ''}
  {status === 'partial' ? 'shadow-[0_0_0_1px_rgb(251_191_36/0.4)]' : ''}"
>
  <div class="pointer-events-none absolute -right-20 -top-20 h-48 w-48 rounded-full bg-[var(--accent)] opacity-[0.07] blur-3xl"></div>
  <header class="mb-3 flex items-center gap-2">
    <span class="chip chip-accent">Q{index + 1}</span>
    <span class="label">{kind}</span>
    <span class="ml-auto text-xs tabular-nums text-[var(--faint)]">
      {#if result}{+result.score.toFixed(2)} / {pts} pts{:else}{pts} pt{pts === 1 ? '' : 's'}{/if}
    </span>
  </header>

  {@render children()}

  {#if result}
    <div
      class="rise mt-5 rounded-xl border p-4
      {status === 'good' ? 'border-emerald-400/30 bg-emerald-400/[0.06]' : status === 'partial' ? 'border-amber-400/30 bg-amber-400/[0.06]' : 'border-rose-400/30 bg-rose-400/[0.06]'}"
    >
      <div class="mb-1 flex items-center gap-2 text-sm font-semibold">
        {#if status === 'good'}<CircleCheck size={17} class="text-emerald-400" /> Correct
        {:else if status === 'partial'}<CircleDot size={17} class="text-amber-400" /> Partial credit
        {:else}<CircleX size={17} class="text-rose-400" /> Not quite{/if}
      </div>
      {@render feedback?.()}
    </div>
  {/if}

  {#if actions}
    <div class="mt-4 flex flex-wrap items-center gap-2">{@render actions()}</div>
  {/if}
</section>
