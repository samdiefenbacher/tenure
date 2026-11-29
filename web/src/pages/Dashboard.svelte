<script>
  import { onMount } from 'svelte';
  import { Plus, ArrowRight, Code, Sigma, Key, BookOpen, Flask, ListChecks, Exam, Clock, ArrowCounterClockwise } from 'phosphor-svelte';
  import { api } from '../lib/api.js';
  import { app } from '../lib/state.svelte.js';
  import { link } from '../lib/router.svelte.js';
  import { letterColor, fmtGpa } from '../lib/grades.js';

  let dash = $state(null);
  let upNext = $state(null); // { course, lesson, pct }
  const tz = Intl.DateTimeFormat().resolvedOptions().timeZone;
  const KIND = { lesson: ['Lesson', BookOpen], lab: ['Lab', Flask], quiz: ['Quiz', ListChecks], exam: ['Exam', Exam], review: ['Review', ArrowCounterClockwise] };

  onMount(async () => {
    dash = await api.get(`/api/dashboard?tz=${encodeURIComponent(tz)}`);
  });

  // The most recently touched course that still has something left to do.
  $effect(() => {
    const c = app.courses.find((c) => c.status === 'ready' && c.completedCount < c.lessonCount);
    if (!c) return void (upNext = null);
    api.get(`/api/courses/${c.id}`).then((full) => {
      const lessons = full.modules.flatMap((m, mi) => m.lessons.map((l) => ({ ...l, moduleNo: mi + 1, moduleTitle: m.title })));
      const lesson = lessons.find((l) => l.progress !== 'completed');
      upNext = lesson ? { course: full, lesson, pct: (lessons.filter((l) => l.progress === 'completed').length / lessons.length) * 100 } : null;
    });
  });

  const greeting = (() => {
    const h = new Date().getHours();
    return h < 5 ? 'Late night' : h < 12 ? 'Good morning' : h < 18 ? 'Good afternoon' : 'Good evening';
  })();

  const courses = $derived(app.courses.filter((c) => c.status !== 'error'));
  const noKeys = $derived(!app.meta.providers?.claude && !app.meta.providers?.openai);

  const heat = $derived.by(() => {
    const counts = Object.fromEntries((dash?.heatmap ?? []).map((d) => [d.day, d.count]));
    const days = [];
    const today = new Date();
    const start = new Date(today);
    start.setDate(today.getDate() - (19 * 7 + today.getDay()));
    for (let d = new Date(start); d <= today; d.setDate(d.getDate() + 1)) {
      const key = d.toLocaleDateString('en-CA');
      days.push({ key, count: counts[key] ?? 0 });
    }
    return days;
  });
  const shade = (n) => ['rgb(255 255 255 / .05)', 'rgb(90 209 154 / .3)', 'rgb(90 209 154 / .5)', 'rgb(90 209 154 / .75)', 'rgb(90 209 154)'][n === 0 ? 0 : n < 3 ? 1 : n < 6 ? 2 : n < 10 ? 3 : 4];
  const ago = (t) => {
    const s = (Date.now() - new Date(t)) / 1000;
    return s < 60 ? 'now' : s < 3600 ? `${Math.floor(s / 60)}m` : s < 86400 ? `${Math.floor(s / 3600)}h` : `${Math.floor(s / 86400)}d`;
  };
  const activityLabel = { course_created: 'Created', lesson_completed: 'Completed', attempt: 'Scored', practice_solved: 'Solved', review_created: 'Review for' };
</script>

<div class="mx-auto max-w-5xl px-4 py-8 sm:px-8 sm:py-14">
  <header>
    <div class="text-sm text-[var(--faint)]">{new Date().toLocaleDateString(undefined, { weekday: 'long', month: 'long', day: 'numeric' })}</div>
    <h1 class="mt-1 font-display text-[3rem] leading-tight sm:text-[3.5rem]">{greeting}, Sam.</h1>
  </header>

  {#if noKeys}
    <a href="/settings" use:link class="mt-6 flex items-center gap-3 rounded-xl border border-[var(--border)] bg-white/[0.02] px-4 py-3 text-sm transition-colors hover:bg-white/[0.04]">
      <Key size={18} class="text-[var(--warn)]" />
      <span class="flex-1 text-[var(--muted)]">Connect Claude or OpenAI to generate courses and use the tutor.</span>
      <span class="flex items-center gap-1">Add keys <ArrowRight size={13} /></span>
    </a>
  {/if}

  <!-- Up next -->
  {#if upNext}
    {@const [kindLabel, KindIcon] = KIND[upNext.lesson.kind] ?? KIND.lesson}
    <a href="/lessons/{upNext.lesson.id}" use:link class="group mt-8 block overflow-hidden rounded-2xl border border-[var(--border)] bg-white/[0.025] transition-colors hover:border-[var(--border-strong)]">
      <div class="flex flex-col gap-5 p-6 sm:flex-row sm:items-center sm:p-7">
        <div class="min-w-0 flex-1">
          <div class="text-xs font-medium text-[var(--brand)]">Up next</div>
          <div class="mt-2 font-display text-[2.1rem] leading-tight">{upNext.lesson.title}</div>
          <div class="mt-2 flex flex-wrap items-center gap-x-3 gap-y-1 text-sm text-[var(--faint)]">
            <span>{upNext.course.emoji} {upNext.course.title}</span>
            <span>Module {upNext.lesson.moduleNo}</span>
            <span class="flex items-center gap-1"><KindIcon size={14} /> {kindLabel}</span>
            <span class="flex items-center gap-1"><Clock size={14} /> {upNext.lesson.minutes} min</span>
            {#if upNext.lesson.readPct > 0}<span class="text-[var(--brand)]">{Math.round(upNext.lesson.readPct)}% read</span>{/if}
          </div>
        </div>
        <span class="btn btn-primary self-start px-5 sm:self-center">{upNext.lesson.readPct > 0 ? 'Resume' : 'Start'} <ArrowRight size={15} weight="bold" class="transition-transform group-hover:translate-x-0.5" /></span>
      </div>
      <div class="h-1 bg-white/[0.05]"><div class="h-full bg-[var(--brand)] transition-all duration-700" style="width:{upNext.pct}%"></div></div>
    </a>
  {/if}

  <!-- Stats -->
  <dl class="mt-6 grid grid-cols-2 gap-y-5 rounded-2xl border border-[var(--border)] px-6 py-5 sm:grid-cols-4 sm:divide-x sm:divide-[var(--border)]">
    {#each [
      ['Day streak', dash?.streakDays ?? '—'],
      ['Lessons done', dash?.lessonsCompleted ?? '—'],
      ['GPA', dash ? (dash.gpa != null ? fmtGpa(dash.gpa) : dash.currentGpa != null ? fmtGpa(dash.currentGpa) : '—') : '—', '/transcript',
        dash?.gpa != null ? `${dash.credits} credits earned` : dash?.currentGpa != null ? 'current, in progress' : 'after your first quiz'],
      ['Problems solved', dash?.practiceSolved ?? '—'],
    ] as [label, value, href, sub]}
      <div class="sm:px-6 sm:first:pl-0">
        <dt class="text-xs text-[var(--faint)]">{#if href}<a {href} use:link class="hover:text-[var(--muted)]">{label} →</a>{:else}{label}{/if}</dt>
        <dd class="mt-1 font-display text-[2.4rem] leading-none tabular-nums">{value}</dd>
        {#if sub}<div class="mt-1 text-xs text-[var(--faint)]">{sub}</div>{/if}
      </div>
    {/each}
  </dl>

  <!-- Courses -->
  <section class="mt-12">
    <div class="mb-4 flex items-baseline justify-between">
      <h2 class="font-display text-3xl">Your courses</h2>
      <a href="/new" use:link class="btn btn-ghost btn-sm text-[var(--muted)]"><Plus size={15} /> New course</a>
    </div>
    {#if courses.length}
      <div class="grid gap-3 sm:grid-cols-2 lg:grid-cols-3">
        {#each courses as c (c.id)}
          {@const pct = c.lessonCount ? (c.completedCount / c.lessonCount) * 100 : 0}
          <a href="/courses/{c.id}" use:link class="group flex flex-col rounded-2xl border border-[var(--border)] bg-white/[0.02] p-5 transition-colors hover:border-[var(--border-strong)] hover:bg-white/[0.035]">
            <div class="flex items-start justify-between">
              <div class="text-2xl">{c.emoji}</div>
              {#if c.grade?.letter}<div class="text-right"><div class="font-display text-2xl leading-none {letterColor(c.grade.letter)}">{c.grade.letter}</div><div class="mt-1 text-[10px] text-[var(--faint)]">{c.grade.final ? 'final' : 'current'}</div></div>{/if}
            </div>
            <div class="mt-4 line-clamp-2 text-[15px] font-medium leading-snug">{c.title}</div>
            <div class="mt-1 text-xs text-[var(--faint)]">{c.subject || 'Course'} · <span class="capitalize">{c.level}</span></div>
            <div class="mt-auto pt-5">
              <div class="flex items-center justify-between text-xs text-[var(--faint)]">
                <span>{c.status === 'generating' ? 'Generating…' : `${c.completedCount} of ${c.lessonCount}`}</span>
                <span class="tabular-nums">{Math.round(pct)}%</span>
              </div>
              <div class="mt-2 h-1 overflow-hidden rounded-full bg-white/[0.08]"><div class="h-full rounded-full bg-[var(--brand)]" style="width:{pct}%"></div></div>
            </div>
          </a>
        {/each}
      </div>
    {:else}
      <a href="/new" use:link class="flex flex-col items-center rounded-2xl border border-dashed border-[var(--border-strong)] p-12 text-center hover:bg-white/[0.02]">
        <div class="font-display text-3xl">Create your first course</div>
        <div class="mt-2 text-sm text-[var(--muted)]">Describe anything, from quantum mechanics to system design interviews.</div>
      </a>
    {/if}
  </section>

  <!-- Activity + labs -->
  <section class="mt-12 grid gap-3 lg:grid-cols-[1fr_300px]">
    <div class="rounded-2xl border border-[var(--border)] p-5">
      <div class="mb-4 flex items-baseline justify-between">
        <h2 class="text-sm font-medium">Activity</h2>
        <span class="text-xs text-[var(--faint)]">last 20 weeks</span>
      </div>
      <div class="grid grid-flow-col grid-rows-7 gap-[3px] overflow-x-auto">
        {#each heat as d}
          <div class="h-[11px] w-[11px] rounded-[2px]" title="{d.key}: {d.count}" style="background:{shade(d.count)}"></div>
        {/each}
      </div>
      <div class="mt-6 space-y-2.5">
        {#each (dash?.recent ?? []).slice(0, 6) as a}
          <div class="flex items-baseline gap-3 text-sm">
            <span class="w-8 shrink-0 text-right text-xs tabular-nums text-[var(--faint)]">{ago(a.createdAt)}</span>
            <span class="truncate"><span class="text-[var(--faint)]">{activityLabel[a.kind] ?? a.kind}</span> {a.label}</span>
          </div>
        {:else}
          <div class="text-sm text-[var(--faint)]">Your learning history will show up here.</div>
        {/each}
      </div>
    </div>
    <div class="grid gap-3">
      {#each [['/code', Code, 'Code Lab', 'Interview problems with a real test runner'], ['/math', Sigma, 'Math Lab', 'Problem sets with symbolic answer checking']] as [href, Icon, title, desc]}
        <a {href} use:link class="group flex flex-col rounded-2xl border border-[var(--border)] p-5 transition-colors hover:border-[var(--border-strong)] hover:bg-white/[0.02]">
          <Icon size={22} class="text-[var(--muted)]" />
          <div class="mt-auto pt-6">
            <div class="flex items-center gap-1.5 font-medium">{title} <ArrowRight size={14} class="text-[var(--faint)] transition-transform group-hover:translate-x-0.5" /></div>
            <div class="mt-0.5 text-sm text-[var(--faint)]">{desc}</div>
          </div>
        </a>
      {/each}
    </div>
  </section>
</div>
