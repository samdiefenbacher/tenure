<script>
  import { Eye, Lightbulb } from 'phosphor-svelte';
  import Markdown from '../Markdown.svelte';
  import MathInput from '../MathInput.svelte';
  import QuestionShell from './QuestionShell.svelte';
  import { checkEquivalent, toTex } from '../../lib/mathcheck.js';
  import { md } from '../../lib/markdown.js';

  let { block, assessment = false, locked = false, index = 0 } = $props();
  let value = $state('');
  let result = $state(null);
  let hintsShown = $state(0);
  let showSolution = $state(false);
  let error = $state('');
  const points = $derived(block.points ?? 1);

  export function grade() {
    error = '';
    if (!value.trim()) {
      result = { correct: false, score: 0, points };
      return result;
    }
    const r = checkEquivalent(value, block.answer);
    if (r.error && !assessment) {
      error = r.error;
      return null;
    }
    result = { correct: r.ok, score: r.ok ? points : 0, points };
    return result;
  }
  export function getAnswer() {
    return value;
  }
  export function restore(saved) {
    value = typeof saved?.answer === 'string' ? saved.answer : '';
    result = { correct: saved.score >= saved.points, score: saved.score, points: saved.points };
  }
</script>

<QuestionShell {block} {index} {result} kind="Math">
  <Markdown src={block.question} />
  <div class="mt-4">
    <MathInput bind:value disabled={locked || (!!result?.correct && !assessment)} onenter={() => !assessment && grade()} />
    {#if error}<div class="mt-2 text-sm text-[var(--warn)]">{error}</div>{/if}
  </div>

  {#if !assessment && hintsShown > 0}
    <div class="mt-4 space-y-2">
      {#each (block.hints ?? []).slice(0, hintsShown) as h, i}
        <div class="flex gap-2 rounded-xl border border-amber-300/20 bg-amber-300/[0.05] p-3 text-sm">
          <Lightbulb size={16} class="mt-0.5 shrink-0 text-amber-300" />
          <Markdown src={h} class="prose-sm" />
        </div>
      {/each}
    </div>
  {/if}

  {#snippet actions()}
    {#if !assessment}
      <button class="btn btn-primary btn-sm" disabled={!value.trim() || result?.correct} onclick={grade}>Check</button>
      {#if (block.hints?.length ?? 0) > hintsShown && !result?.correct}
        <button class="btn btn-sm" onclick={() => hintsShown++}><Lightbulb size={14} /> Hint {hintsShown + 1}/{block.hints.length}</button>
      {/if}
      {#if block.solution}
        <button class="btn btn-ghost btn-sm" onclick={() => (showSolution = !showSolution)}><Eye size={14} /> {showSolution ? 'Hide' : 'Show'} solution</button>
      {/if}
    {/if}
  {/snippet}

  {#snippet feedback()}
    {#if !result.correct}
      <div class="prose prose-sm">Expected: {@html md(`$${toTex(block.answer)}$`)}</div>
    {/if}
    {#if block.solution && (assessment || result.correct)}<Markdown src={block.solution} class="prose-sm mt-2" />{/if}
  {/snippet}
</QuestionShell>

{#if showSolution && !assessment && block.solution}
  <div class="glass mt-2 p-5"><div class="label mb-2">Worked solution</div><Markdown src={block.solution} /></div>
{/if}
