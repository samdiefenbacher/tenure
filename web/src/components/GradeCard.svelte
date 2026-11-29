<script>
  // Course grade: letter, percentage, weighted categories and every graded quiz/exam.
  import { CaretDown, GraduationCap } from 'phosphor-svelte';
  import { link } from '../lib/router.svelte.js';
  import { letterColor, fmtPct, CATEGORY_LABEL } from '../lib/grades.js';

  let { grade } = $props();
  let open = $state(false);
</script>

{#if grade && grade.total > 0}
  <section class="overflow-hidden rounded-2xl border border-[var(--border)] bg-white/[0.02]">
    <button class="flex w-full items-center gap-5 p-5 text-left" onclick={() => (open = !open)} aria-expanded={open}>
      <div class="w-16 shrink-0 text-center font-display text-[3.2rem] leading-none {letterColor(grade.letter)}">{grade.letter || '—'}</div>
      <div class="min-w-0 flex-1">
        <div class="flex flex-wrap items-baseline gap-x-2 text-sm">
          <span class="font-medium">{grade.final ? 'Final grade' : grade.percent != null ? 'Current grade' : 'Not graded yet'}</span>
          {#if grade.percent != null}<span class="tabular-nums text-[var(--muted)]">{fmtPct(grade.percent)}</span>{/if}
        </div>
        <div class="mt-1 text-xs text-[var(--faint)]">
          {grade.taken} of {grade.total} graded {grade.total === 1 ? 'item' : 'items'} taken · {grade.forCredit ? `${grade.credits} ${grade.credits === 1 ? 'credit' : 'credits'}` : 'not for credit'}
          {#if grade.forCredit && !grade.final && grade.percent != null} · counts toward GPA when every quiz and exam is taken{/if}
        </div>
        <div class="mt-3 flex flex-wrap gap-x-5 gap-y-1 text-xs">
          {#each grade.categories as c}
            <span class="text-[var(--faint)]">{c.label} <span class="text-[var(--muted)]">{c.weight}%</span>
              <span class="ml-1 tabular-nums text-[var(--text)]">{c.score != null ? fmtPct(c.score) : '—'}</span></span>
          {/each}
        </div>
      </div>
      <CaretDown size={16} class="shrink-0 text-[var(--faint)] transition-transform {open ? 'rotate-180' : ''}" />
    </button>
    {#if open}
      <div class="border-t border-[var(--border)] px-5 py-3">
        {#each grade.items as it}
          <a href="/lessons/{it.lessonId}" use:link class="flex items-center gap-3 rounded-lg px-2 py-2 text-sm hover:bg-white/[0.04]">
            <span class="w-16 shrink-0 text-xs text-[var(--faint)]">{CATEGORY_LABEL[it.category]}</span>
            <span class="min-w-0 flex-1 truncate">{it.title}</span>
            {#if it.best != null && it.score != null && it.best > it.score + 0.05}
              <span class="text-xs tabular-nums text-[var(--faint)]" title="Best retake (practice, not graded)">best {Math.round(it.best)}%</span>
            {/if}
            <span class="w-14 text-right tabular-nums {it.score == null ? 'text-[var(--faint)]' : it.score >= 70 ? '' : 'text-[var(--warn)]'}">{it.score == null ? 'not taken' : fmtPct(it.score)}</span>
          </a>
        {/each}
        <p class="mt-2 flex items-start gap-1.5 px-2 text-xs text-[var(--faint)]">
          <GraduationCap size={14} class="mt-px shrink-0" /> Your first attempt at each quiz and exam is the graded one. Retakes are practice: they count toward progress, not the grade.
        </p>
      </div>
    {/if}
  </section>
{/if}
