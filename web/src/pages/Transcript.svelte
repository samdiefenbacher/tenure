<script>
  import { onMount } from 'svelte';
  import { api } from '../lib/api.js';
  import { link } from '../lib/router.svelte.js';
  import { letterColor, fmtPct, fmtGpa } from '../lib/grades.js';

  let t = $state(null);
  let error = $state('');

  onMount(async () => {
    try {
      t = await api.get('/api/transcript');
    } catch (e) {
      error = e.message;
    }
  });

  const status = (g) => (g.final ? 'Final' : g.percent != null ? 'In progress' : 'Not started');
  const groups = $derived(
    t
      ? [
          ['Completed', t.courses.filter((c) => c.grade.final)],
          ['In progress', t.courses.filter((c) => !c.grade.final && c.grade.percent != null)],
          ['Not graded yet', t.courses.filter((c) => !c.grade.final && c.grade.percent == null)],
        ].filter(([, rows]) => rows.length)
      : [],
  );
</script>

<div class="mx-auto max-w-4xl px-4 py-8 sm:px-8 sm:py-12">
  <h1 class="font-display text-[3rem] leading-tight">Transcript</h1>
  <p class="mt-2 text-[var(--muted)]">Every course is graded from its quizzes (40%), midterm (25%) and final exam (35%), first attempts only. Your GPA covers finished courses, weighted by credits.</p>

  {#if error}
    <div class="mt-8 text-[var(--bad)]">{error}</div>
  {:else if !t}
    <div class="skeleton mt-8 h-28"></div>
    <div class="skeleton mt-4 h-64"></div>
  {:else}
    <dl class="mt-8 grid grid-cols-3 rounded-2xl border border-[var(--border)] px-6 py-5 sm:divide-x sm:divide-[var(--border)]">
      {#each [['GPA', fmtGpa(t.gpa), 'finished courses'], ['Current GPA', fmtGpa(t.currentGpa), 'including in progress'], ['Credits earned', t.credits, `${t.courses.filter((c) => c.grade.final && c.grade.forCredit).length} courses completed`]] as [label, value, sub]}
        <div class="sm:px-6 sm:first:pl-0">
          <dt class="text-xs text-[var(--faint)]">{label}</dt>
          <dd class="mt-1 font-display text-[2.6rem] leading-none tabular-nums">{value}</dd>
          <div class="mt-1.5 text-xs text-[var(--faint)]">{sub}</div>
        </div>
      {/each}
    </dl>

    {#each groups as [label, rows]}
      <h2 class="mb-3 mt-10 text-sm font-medium text-[var(--muted)]">{label}</h2>
      <div class="overflow-hidden rounded-xl border border-[var(--border)]">
        {#each rows as c, i}
          <a href="/courses/{c.id}" use:link class="flex items-center gap-4 px-4 py-3.5 transition-colors hover:bg-white/[0.04] {i ? 'border-t border-[var(--border)]' : ''}">
            <span class="w-6 text-center text-lg">{c.emoji}</span>
            <span class="min-w-0 flex-1">
              <span class="block truncate text-[15px]">{c.title}</span>
              <span class="mt-0.5 block text-xs text-[var(--faint)]">
                {c.subject || 'Course'} · <span class="capitalize">{c.level}</span> · {c.grade.forCredit ? `${c.grade.credits} cr` : 'not for credit'} · {c.grade.taken}/{c.grade.total} graded
              </span>
            </span>
            <span class="hidden text-xs text-[var(--faint)] sm:block">{status(c.grade)}</span>
            <span class="w-16 text-right text-sm tabular-nums text-[var(--muted)]">{c.grade.percent != null ? fmtPct(c.grade.percent) : ''}</span>
            <span class="w-10 text-right font-display text-2xl {letterColor(c.grade.letter)}">{c.grade.letter || '—'}</span>
          </a>
        {/each}
      </div>
    {:else}
      <div class="mt-10 rounded-2xl border border-dashed border-[var(--border-strong)] p-10 text-center text-sm text-[var(--faint)]">No courses yet.</div>
    {/each}
  {/if}
</div>
