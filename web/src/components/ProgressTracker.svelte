<script>
  // Course-wide progress: completion ring, key stats and a per-module segmented bar.
  import { ArrowRight } from 'phosphor-svelte';
  import Ring from './Ring.svelte';
  import { link } from '../lib/router.svelte.js';

  let { course, compact = false, currentLessonId = null } = $props();

  const lessons = $derived(course.modules.flatMap((m) => m.lessons));
  const done = $derived(lessons.filter((l) => l.progress === 'completed').length);
  const pct = $derived(lessons.length ? (done / lessons.length) * 100 : 0);
  const minutesLeft = $derived(lessons.filter((l) => l.progress !== 'completed').reduce((s, l) => s + (l.minutes || 0), 0));
  const assessments = $derived(lessons.filter((l) => l.kind === 'quiz' || l.kind === 'exam'));
  const scored = $derived(assessments.filter((l) => l.bestScore != null));
  const avg = $derived(scored.length ? scored.reduce((s, l) => s + l.bestScore, 0) / scored.length : null);
  const next = $derived(lessons.find((l) => l.progress !== 'completed' && l.id !== currentLessonId) ?? null);

  const modPct = (m) => (m.lessons.length ? (m.lessons.filter((l) => l.progress === 'completed').length / m.lessons.length) * 100 : 0);
  const fmtTime = (min) => (min >= 60 ? `${Math.floor(min / 60)}h ${min % 60}m` : `${min}m`);
</script>

{#if compact}
  <div class="flex items-center gap-3 rounded-xl border border-[var(--border)] bg-white/[0.02] px-3.5 py-2.5">
    <Ring value={pct} size={34} stroke={3.5} label=" " />
    <div class="min-w-0 flex-1">
      <a href="/courses/{course.id}" use:link class="block truncate text-sm hover:underline">{course.emoji} {course.title}</a>
      <div class="mt-1.5 flex gap-[3px]">
        {#each course.modules as m}
          <div class="h-1 flex-1 overflow-hidden rounded-full bg-white/10" title="{m.title} — {Math.round(modPct(m))}%">
            <div class="h-full rounded-full bg-[var(--brand)] transition-all duration-700" style="width:{modPct(m)}%"></div>
          </div>
        {/each}
      </div>
    </div>
    <div class="shrink-0 text-xs tabular-nums text-[var(--faint)]">{Math.round(pct)}%</div>
  </div>
{:else}
  <div class="rounded-2xl border border-[var(--border)] bg-white/[0.02] p-5 sm:p-6">
    <div class="flex flex-col gap-6 sm:flex-row sm:items-center">
      <Ring value={pct} size={104} stroke={7} sub="complete" />
      <dl class="grid flex-1 grid-cols-2 gap-y-4 sm:grid-cols-4 sm:divide-x sm:divide-[var(--border)]">
        {#each [
          ['Lessons', `${done}/${lessons.length}`],
          ['Quiz avg', avg == null ? '—' : `${Math.round(avg)}%`],
          ['Assessed', `${scored.length}/${assessments.length}`],
          ['Remaining', fmtTime(minutesLeft)],
        ] as [label, value]}
          <div class="sm:px-5 sm:first:pl-0">
            <dt class="text-xs text-[var(--faint)]">{label}</dt>
            <dd class="mt-0.5 font-display text-[2rem] leading-none tabular-nums">{value}</dd>
          </div>
        {/each}
      </dl>
      {#if next}
        <a href="/lessons/{next.id}" use:link class="btn btn-primary shrink-0 self-start sm:self-center">{done ? 'Continue' : 'Start'} <ArrowRight size={15} weight="bold" /></a>
      {/if}
    </div>
    <div class="mt-6 flex gap-1">
      {#each course.modules as m, i}
        <div class="group relative flex-1">
          <div class="h-1.5 overflow-hidden rounded-full bg-white/[0.08]">
            <div class="h-full rounded-full bg-[var(--brand)] transition-all duration-1000" style="width:{modPct(m)}%"></div>
          </div>
          <div class="pointer-events-none absolute bottom-full left-1/2 z-10 mb-2 w-max max-w-[220px] -translate-x-1/2 rounded-lg border border-[var(--border)] bg-[var(--elevated)] px-2.5 py-1.5 text-xs opacity-0 shadow-xl transition-opacity group-hover:opacity-100">
            <div class="font-medium">{i + 1}. {m.title}</div>
            <div class="text-[var(--muted)]">{Math.round(modPct(m))}% complete</div>
          </div>
        </div>
      {/each}
    </div>
  </div>
{/if}
