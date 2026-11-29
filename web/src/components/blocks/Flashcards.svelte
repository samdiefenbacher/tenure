<script>
  import { ChevronLeft, ChevronRight, Shuffle, Layers } from '@lucide/svelte';
  import Markdown from '../Markdown.svelte';
  let { block } = $props();
  let cards = $state([...(block.cards ?? [])]);
  let i = $state(0);
  let flipped = $state(false);

  const go = (d) => {
    flipped = false;
    setTimeout(() => (i = (i + d + cards.length) % cards.length), 120);
  };
  const shuffle = () => {
    cards = [...cards].sort(() => Math.random() - 0.5);
    i = 0;
    flipped = false;
  };
</script>

{#if cards.length}
  <section class="glass p-5 sm:p-6">
    <header class="mb-4 flex items-center gap-2">
      <Layers size={16} class="text-[var(--accent)]" />
      <span class="label">Flashcards</span>
      <span class="ml-auto text-xs tabular-nums text-[var(--faint)]">{i + 1} / {cards.length}</span>
    </header>
    <button class="group block w-full [perspective:1400px]" onclick={() => (flipped = !flipped)} aria-label="Flip card">
      <div class="relative min-h-[190px] transition-transform duration-500 [transform-style:preserve-3d] {flipped ? '[transform:rotateY(180deg)]' : ''}">
        <div class="absolute inset-0 grid place-items-center rounded-2xl border border-[var(--border-strong)] bg-gradient-to-br from-white/[0.07] to-white/[0.02] p-6 [backface-visibility:hidden]">
          <Markdown src={cards[i].front} class="text-center text-lg" />
          <span class="absolute bottom-3 text-[11px] text-[var(--faint)]">click to flip</span>
        </div>
        <div class="absolute inset-0 grid place-items-center rounded-2xl border border-[hsl(var(--hue)_90%_70%/0.35)] bg-[var(--accent-soft)] p-6 [backface-visibility:hidden] [transform:rotateY(180deg)]">
          <Markdown src={cards[i].back} class="text-center" />
        </div>
      </div>
    </button>
    <div class="mt-4 flex justify-center gap-2">
      <button class="btn btn-sm" onclick={() => go(-1)} aria-label="Previous"><ChevronLeft size={16} /></button>
      <button class="btn btn-sm" onclick={shuffle}><Shuffle size={14} /> Shuffle</button>
      <button class="btn btn-sm" onclick={() => go(1)} aria-label="Next"><ChevronRight size={16} /></button>
    </div>
  </section>
{/if}
