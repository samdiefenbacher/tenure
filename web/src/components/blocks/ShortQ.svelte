<script>
  import { CircleNotch, Eye, Sparkle } from 'phosphor-svelte';
  import Markdown from '../Markdown.svelte';
  import QuestionShell from './QuestionShell.svelte';
  import { api } from '../../lib/api.js';
  import { app, toast } from '../../lib/state.svelte.js';

  let { block, ctx, assessment = false, locked = false, index = 0 } = $props();
  let value = $state('');
  let result = $state(null);
  let busy = $state(false);
  let showRef = $state(false);
  const points = $derived(block.points ?? 1);

  export async function grade() {
    if (!value.trim()) {
      result = { correct: false, score: 0, points, feedback: 'No answer given.' };
      return result;
    }
    busy = true;
    try {
      const r = await api.post('/api/grade', { ...ctx, blockId: block.id, answer: value, provider: app.provider });
      result = { correct: r.score >= r.points * 0.9, score: r.score, points: r.points, feedback: r.feedback };
    } catch (e) {
      toast(e.message, 'error');
      result = assessment ? { correct: false, score: 0, points, feedback: 'Grading failed: ' + e.message } : null;
    } finally {
      busy = false;
    }
    return result;
  }
  export function getAnswer() {
    return value;
  }
  export function restore(saved) {
    value = typeof saved?.answer === 'string' ? saved.answer : '';
    result = { correct: saved.score >= saved.points * 0.9, score: saved.score, points: saved.points, feedback: saved.feedback || '' };
  }
</script>

<QuestionShell {block} {index} {result} kind="Free response · AI graded">
  <Markdown src={block.question} />
  <textarea
    class="input mt-4 min-h-[140px] font-[inherit] leading-relaxed"
    bind:value
    placeholder="Write your answer. Markdown and $LaTeX$ welcome."
    disabled={locked || busy}
  ></textarea>

  {#snippet actions()}
    {#if busy}
      <span class="flex items-center gap-2 text-sm text-[var(--accent)]"><CircleNotch size={15} class="spin" /> Grading…</span>
    {:else if !assessment}
      <button class="btn btn-primary btn-sm" disabled={!value.trim()} onclick={grade}><Sparkle size={14} /> Grade with AI</button>
      {#if block.reference}<button class="btn btn-ghost btn-sm" onclick={() => (showRef = !showRef)}><Eye size={14} /> Model answer</button>{/if}
    {/if}
  {/snippet}

  {#snippet feedback()}
    {#if result.feedback}<Markdown src={result.feedback} class="prose-sm" />{/if}
    {#if assessment && block.reference}
      <details class="mt-2 text-sm"><summary class="cursor-pointer text-[var(--muted)]">Model answer</summary><Markdown src={block.reference} class="prose-sm mt-2" /></details>
    {/if}
  {/snippet}
</QuestionShell>

{#if showRef && !assessment}
  <div class="glass mt-2 p-5"><div class="label mb-2">Model answer</div><Markdown src={block.reference} /></div>
{/if}
