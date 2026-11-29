<script>
  // The course-wide progress header: completion ring, stats and a per-module segmented timeline.
  import { ArrowRight, Clock, Target, BookOpenCheck, Flame } from '@lucide/svelte';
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

  function modPct(m) {
    return m.lessons.length ? (m.lessons.filter((l) => l.progress === 'completed').length / m.lessons.length) * 100 : 0;
  }
  const fmtTime = (min) => (min >= 60 ? `${Math.floor(min / 60)}h ${min % 60}m` : `${min}m`);
</script>

{#if compact}
  <div class="glass flex items-center gap-4 !rounded-2xl px-4 py-3">
    <Ring value={pct} size={44} stroke={5} />
    <div class="min-w-0 flex-1">
      <a href="/courses/{course.id}" use:link class="block truncate text-sm font-semibold hover:text-[var(--accent)]">{course.emoji} {course.title}</a>
      <div class="mt-1.5 flex gap-1">
        {#each course.modules as m}
          <div class="h-1.5 flex-1 overflow-hidden rounded-full bg-white/10" title="{m.title} — {Math.round(modPct(m))}%">
            <div class="h-full rounded-full bg-gradient-to-r from-[var(--accent)] to-[var(--accent-2)] transition-all duration-700" style="width:{modPct(m)}%"></div>
          </div>
        {/each}
      </div>
    </div>
    <div class="hidden text-right text-xs text-[var(--muted)] sm:block">
      <div class="tabular-nums">{done}/{lessons.length} done</div>
      {#if avg != null}<div class="tabular-nums">avg {Math.round(avg)}%</div>{/if}
    </div>
  </div>
{:else}
  <div class="glass glow-border relative overflow-hidden p-6 sm:p-8">
    <div class="pointer-events-none absolute -right-24 -top-24 h-72 w-72 rounded-full bg-[var(--accent)] opacity-20 blur-[90px]"></div>
    <div class="pointer-events-none absolute -bottom-32 left-1/3 h-72 w-72 rounded-full bg-[var(--accent-2)] opacity-10 blur-[90px]"></div>
    <div class="relative flex flex-col gap-6 md:flex-row md:items-center">
      <Ring value={pct} size={132} stroke={11} sub="complete" />
      <div class="min-w-0 flex-1">
        <div class="grid grid-cols-2 gap-3 sm:grid-cols-4">
          {#each [
            { icon: BookOpenCheck, label: 'Completed', value: `${done} / ${lessons.length}` },
            { icon: Target, label: 'Quiz average', value: avg == null ? '—' : `${Math.round(avg)}%` },
            { icon: Flame, label: 'Assessments', value: `${scored.length} / ${assessments.length}` },
            { icon: Clock, label: 'Time left', value: fmtTime(minutesLeft) },
          ] as s}
            <div class="rounded-xl border border-[var(--border)] bg-black/20 p-3">
              <div class="flex items-center gap-1.5 text-[11px] text-[var(--faint)]"><s.icon size={13} /> {s.label}</div>
              <div class="mt-1 font-display text-xl font-semibold tabular-nums">{s.value}</div>
            </div>
          {/each}
        </div>
        <div class="mt-5">
          <div class="flex gap-1.5">
            {#each course.modules as m, i}
              <div class="group relative flex-1">
                <div class="h-2.5 overflow-hidden rounded-full bg-white/10">
                  <div class="h-full rounded-full bg-gradient-to-r from-[var(--accent)] to-[var(--accent-2)] transition-all duration-1000" style="width:{modPct(m)}%"></div>
                </div>
                <div class="pointer-events-none absolute bottom-full left-1/2 z-10 mb-2 w-max max-w-[220px] -translate-x-1/2 rounded-lg border border-[var(--border)] bg-[#12101d] px-2.5 py-1.5 text-xs opacity-0 shadow-xl transition-opacity group-hover:opacity-100">
                  <div class="font-semibold">Module {i + 1}: {m.title}</div>
                  <div class="text-[var(--muted)]">{Math.round(modPct(m))}% complete</div>
                </div>
              </div>
            {/each}
          </div>
          <div class="mt-2 flex justify-between text-[11px] text-[var(--faint)]"><span>Module 1</span><span>Module {course.modules.length}</span></div>
        </div>
      </div>
      {#if next}
        <a href="/lessons/{next.id}" use:link class="btn btn-primary shrink-0 self-start px-5 py-3 md:self-center">
          {done ? 'Continue' : 'Start course'} <ArrowRight size={17} />
        </a>
      {/if}
    </div>
  </div>
{/if}
