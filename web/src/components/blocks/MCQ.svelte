<script>
  import { Check, X } from 'phosphor-svelte';
  import Markdown from '../Markdown.svelte';
  import QuestionShell from './QuestionShell.svelte';

  let { block, assessment = false, locked = false, index = 0 } = $props();
  let selected = $state([]);
  let result = $state(null);
  const multi = $derived(block.multi || (block.answer?.length ?? 0) > 1);
  const points = $derived(block.points ?? 1);

  function toggle(i) {
    if (locked || (result && !assessment)) return;
    if (multi) selected = selected.includes(i) ? selected.filter((x) => x !== i) : [...selected, i];
    else selected = [i];
  }

  export function grade() {
    const want = [...(block.answer ?? [])].sort().join(',');
    const got = [...selected].sort().join(',');
    const correct = want === got;
    result = { correct, score: correct ? points : 0, points };
    return result;
  }
  export function getAnswer() {
    return selected;
  }
  export function restore(saved) {
    selected = Array.isArray(saved?.answer) ? saved.answer : [];
    result = { correct: saved.score >= saved.points, score: saved.score, points: saved.points };
  }
  export function reset() {
    selected = [];
    result = null;
  }

  function optState(i) {
    if (!result) return selected.includes(i) ? 'sel' : '';
    const isAns = block.answer?.includes(i);
    if (isAns) return 'good';
    if (selected.includes(i)) return 'bad';
    return '';
  }
</script>

<QuestionShell {block} {index} {result} kind={multi ? 'Select all that apply' : 'Multiple choice'}>
  <Markdown src={block.question} />
  <div class="mt-4 grid gap-2">
    {#each block.options ?? [] as opt, i}
      {@const st = optState(i)}
      <button
        class="group flex items-start gap-3 rounded-xl border px-4 py-3 text-left transition-all
        {st === 'sel' ? 'border-[rgb(255_255_255/0.6)] bg-[var(--accent-soft)]' : ''}
        {st === 'good' ? 'border-emerald-400/50 bg-emerald-400/10' : ''}
        {st === 'bad' ? 'border-rose-400/50 bg-rose-400/10' : ''}
        {st === '' ? 'border-[var(--border)] bg-black/20 hover:border-[var(--border-strong)] hover:bg-white/[0.04]' : ''}"
        onclick={() => toggle(i)}
        disabled={locked}
      >
        <span
          class="mt-0.5 grid h-6 w-6 shrink-0 place-items-center border text-[11px] font-semibold transition-all {multi ? 'rounded-md' : 'rounded-full'}
          {st === 'sel' ? 'border-[var(--accent)] bg-[var(--accent)] text-black' : 'border-[var(--border-strong)] text-[var(--muted)]'}
          {st === 'good' ? '!border-emerald-400 !bg-emerald-400 !text-black' : ''} {st === 'bad' ? '!border-rose-400 !bg-rose-400 !text-black' : ''}"
        >
          {#if st === 'good'}<Check size={14} />{:else if st === 'bad'}<X size={14} />{:else}{String.fromCharCode(65 + i)}{/if}
        </span>
        <Markdown src={opt} class="prose-sm flex-1" />
      </button>
    {/each}
  </div>

  {#snippet actions()}
    {#if !assessment}
      {#if result}
        <button class="btn btn-sm" onclick={reset}>Try again</button>
      {:else}
        <button class="btn btn-primary btn-sm" disabled={!selected.length} onclick={grade}>Check answer</button>
      {/if}
    {/if}
  {/snippet}

  {#snippet feedback()}
    {#if result && block.explanation}<Markdown src={block.explanation} class="prose-sm" />{/if}
  {/snippet}
</QuestionShell>
