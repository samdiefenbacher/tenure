<script>
  // Renders a lesson's block list. In assessment mode (quiz/exam) questions are graded together on submit.
  import { ArrowCounterClockwise, CircleNotch, Lightbulb, PaperPlaneRight, Trophy } from 'phosphor-svelte';
  import Markdown from '../Markdown.svelte';
  import Callout from './Callout.svelte';
  import Flashcards from './Flashcards.svelte';
  import MCQ from './MCQ.svelte';
  import MathQ from './MathQ.svelte';
  import ShortQ from './ShortQ.svelte';
  import CodeQ from './CodeQ.svelte';
  import Ring from '../Ring.svelte';
  import SectionPanel from '../SectionPanel.svelte';
  import { splitSections } from '../../lib/sections.js';

  // threads / notes: per-section "Ask about this" threads and Sam's notes. Asking isn't offered on graded quizzes/exams.
  let { content, ctx, assessment = false, onsubmitted, onsolved, onreview, threads = null, onthread, notes = null, onnotes } = $props();
  let sectionEls = $state({});
  const threadFor = (anchor) => threads?.find((t) => t.anchor === anchor) ?? null;
  const notesFor = (anchor) => notes?.filter((n) => n.anchor === anchor) ?? [];
  const sectioned = $derived(!!onnotes && !!ctx?.lessonId);
  let reviewing = $state(false);
  const blocks = $derived(content?.blocks ?? []);
  const QUESTION = { mcq: MCQ, math: MathQ, short: ShortQ, code: CodeQ };

  let refs = $state({});
  let submitting = $state(false);
  let final = $state(null);
  let attemptKey = $state(0);

  const questionIdx = $derived.by(() => {
    const m = {};
    let n = 0;
    blocks.forEach((b, i) => {
      if (QUESTION[b.type]) m[i] = n++;
    });
    return m;
  });
  const totalPoints = $derived(blocks.reduce((s, b) => s + (QUESTION[b.type] ? (b.points ?? (b.type === 'code' ? 5 : 1)) : 0), 0));

  async function submit() {
    submitting = true;
    const answers = {};
    let score = 0;
    let max = 0;
    const entries = Object.entries(refs).filter(([, r]) => r);
    const results = await Promise.all(entries.map(async ([i, r]) => [i, await r.grade()]));
    for (const [i, res] of results) {
      const b = blocks[i];
      answers[b.id] = { answer: refs[i]?.getAnswer?.(), score: res?.score ?? 0, points: res?.points ?? b.points ?? 1 };
      score += res?.score ?? 0;
      max += res?.points ?? b.points ?? 1;
    }
    final = { score, max, pct: max ? (score / max) * 100 : 0 };
    submitting = false;
    await onsubmitted?.({ score, maxScore: max, answers });
  }

  function retake() {
    final = null;
    refs = {};
    attemptKey++;
    document.querySelector('main')?.scrollTo({ top: 0, behavior: 'smooth' });
  }
</script>

{#key attemptKey}
  <div class="space-y-6">
    {#each blocks as b, i}
      <div data-block={i} data-type={b.type}>
        {#if b.type === 'markdown'}
          {#if sectioned}
            {#each splitSections(b.md) as sec, j}
              {@const anchor = `b${i}s${j}`}
              <div class={j ? 'mt-10' : ''} bind:this={sectionEls[anchor]}>
                <Markdown src={sec.md} />
                <SectionPanel
                  lessonId={ctx.lessonId}
                  {anchor}
                  heading={sec.heading}
                  text={sec.md}
                  sectionEl={sectionEls[anchor]}
                  canAsk={!assessment}
                  thread={threadFor(anchor)}
                  onthread={(t) => onthread?.(anchor, t)}
                  notes={notesFor(anchor)}
                  onnotes={(list) => onnotes?.(anchor, list)}
                />
              </div>
            {/each}
          {:else}
            <Markdown src={b.md} />
          {/if}
        {:else if b.type === 'callout'}
          <Callout block={b} />
        {:else if b.type === 'flashcards'}
          <Flashcards block={b} />
        {:else if QUESTION[b.type]}
          {@const Q = QUESTION[b.type]}
          <Q bind:this={refs[i]} block={b} {ctx} {assessment} locked={!!final} index={questionIdx[i]} {onsolved} />
        {/if}
      </div>
    {/each}
  </div>
{/key}

{#if content?.keyTakeaways?.length}
  <section class="glass mt-8 p-6" data-block={blocks.length} data-type="takeaways">
    <div class="label mb-3">Key takeaways</div>
    <ul class="space-y-2">
      {#each content.keyTakeaways as t}
        <li class="flex gap-3 text-[15px] text-[#dedcf0]"><span class="mt-2 h-1.5 w-1.5 shrink-0 rounded-full bg-[var(--accent)]"></span><Markdown src={t} class="prose-sm" /></li>
      {/each}
    </ul>
  </section>
{/if}

{#if assessment}
  <div class="sticky bottom-4 z-10 mt-10">
    <div class="glass flex flex-wrap items-center gap-4 p-4 shadow-2xl">
      {#if final}
        <Ring value={final.pct} size={64} stroke={6} />
        <div class="flex-1">
          <div class="flex items-center gap-2 text-lg font-medium">
            {#if final.pct >= 70}<Trophy size={18} class="text-amber-300" /> Passed{:else}Keep going — 70% to pass{/if}
          </div>
          <div class="text-sm text-[var(--muted)]">{+final.score.toFixed(2)} / {final.max} points · scroll up for feedback on every question</div>
        </div>
        {#if final.pct < 100 && onreview}
          <button class="btn" disabled={reviewing} onclick={async () => ((reviewing = true), await onreview(), (reviewing = false))}>
            {#if reviewing}<CircleNotch size={15} class="spin" />{:else}<Lightbulb size={15} />{/if} Review what I missed
          </button>
        {/if}
        <button class="btn" onclick={retake}><ArrowCounterClockwise size={15} /> Retake</button>
      {:else}
        <div class="flex-1 text-sm text-[var(--muted)]">{Object.keys(questionIdx).length} questions · {totalPoints} points · 70% to pass</div>
        <button class="btn btn-primary" onclick={submit} disabled={submitting}>
          {#if submitting}<CircleNotch size={16} class="spin" /> Grading…{:else}<PaperPlaneRight size={16} /> Submit for grading{/if}
        </button>
      {/if}
    </div>
  </div>
{/if}
