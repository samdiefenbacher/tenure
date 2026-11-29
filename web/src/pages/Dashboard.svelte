<script>
  import { onMount } from 'svelte';
  import { Plus, Flame, BookOpenCheck, Target, Trophy, ArrowRight, Sparkles, Code2, Sigma, KeyRound } from '@lucide/svelte';
  import { api } from '../lib/api.js';
  import { app } from '../lib/state.svelte.js';
  import { link } from '../lib/router.svelte.js';
  import Ring from '../components/Ring.svelte';

  let dash = $state(null);
  const tz = Intl.DateTimeFormat().resolvedOptions().timeZone;

  onMount(async () => {
    app.hue = 265;
    dash = await api.get(`/api/dashboard?tz=${encodeURIComponent(tz)}`);
  });

  const greeting = (() => {
    const h = new Date().getHours();
    return h < 5 ? 'Burning the midnight oil' : h < 12 ? 'Good morning' : h < 18 ? 'Good afternoon' : 'Good evening';
  })();

  const inProgress = $derived(app.courses.filter((c) => c.status === 'ready' && c.lessonCount > 0).slice(0, 6));
  const noKeys = $derived(!app.meta.providers?.claude && !app.meta.providers?.openai);

  // 17 weeks × 7 days activity heatmap ending today.
  const heat = $derived.by(() => {
    const counts = Object.fromEntries((dash?.heatmap ?? []).map((d) => [d.day, d.count]));
    const days = [];
    const today = new Date();
    const start = new Date(today);
    start.setDate(today.getDate() - (16 * 7 + today.getDay()));
    for (let d = new Date(start); d <= today; d.setDate(d.getDate() + 1)) {
      const key = d.toLocaleDateString('en-CA');
      days.push({ key, count: counts[key] ?? 0 });
    }
    return days;
  });
  const level = (n) => (n === 0 ? 0 : n < 3 ? 1 : n < 6 ? 2 : n < 10 ? 3 : 4);
  const ago = (t) => {
    const s = (Date.now() - new Date(t)) / 1000;
    return s < 60 ? 'just now' : s < 3600 ? `${Math.floor(s / 60)}m ago` : s < 86400 ? `${Math.floor(s / 3600)}h ago` : `${Math.floor(s / 86400)}d ago`;
  };
  const activityLabel = { course_created: 'Created course', lesson_completed: 'Completed', attempt: 'Scored', practice_solved: 'Practice' };
</script>

<div class="mx-auto max-w-6xl px-4 py-8 sm:px-8 sm:py-12">
  <header class="rise">
    <div class="label">{new Date().toLocaleDateString(undefined, { weekday: 'long', month: 'long', day: 'numeric' })}</div>
    <h1 class="mt-2 font-display text-4xl font-bold sm:text-5xl">{greeting}, <span class="gradient-text">Sam</span>.</h1>
    <p class="mt-3 max-w-xl text-[var(--muted)]">What are we mastering today?</p>
  </header>

  {#if noKeys}
    <a href="/settings" use:link class="rise glass mt-6 flex items-center gap-3 border-amber-300/30 p-4 text-sm">
      <KeyRound size={18} class="text-amber-300" />
      <span class="flex-1">Connect Claude or OpenAI to generate courses and chat with your tutor.</span>
      <span class="text-[var(--accent)]">Add API keys →</span>
    </a>
  {/if}

  <section class="mt-8 grid grid-cols-2 gap-4 lg:grid-cols-4">
    {#each [
      { icon: Flame, label: 'Day streak', value: dash?.streakDays ?? '—', color: '#fb923c' },
      { icon: BookOpenCheck, label: 'Lessons completed', value: dash ? `${dash.lessonsCompleted}` : '—', color: 'var(--accent)' },
      { icon: Target, label: 'Avg. quiz score', value: dash?.avgScore != null ? `${Math.round(dash.avgScore)}%` : '—', color: '#34d399' },
      { icon: Trophy, label: 'Problems solved', value: dash?.practiceSolved ?? '—', color: '#fbbf24' },
    ] as s, i}
      <div class="rise glass p-5" style="animation-delay:{i * 60}ms">
        <div class="flex items-center gap-2 text-xs text-[var(--muted)]"><s.icon size={15} style="color:{s.color}" /> {s.label}</div>
        <div class="mt-2 font-display text-3xl font-bold tabular-nums">{s.value}</div>
      </div>
    {/each}
  </section>

  <section class="mt-10">
    <div class="mb-4 flex items-end justify-between">
      <h2 class="font-display text-xl font-semibold">Continue learning</h2>
      <a href="/new" use:link class="btn btn-sm"><Plus size={14} /> New course</a>
    </div>
    {#if inProgress.length}
      <div class="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
        {#each inProgress as c, i (c.id)}
          {@const pct = c.lessonCount ? (c.completedCount / c.lessonCount) * 100 : 0}
          <a href="/courses/{c.id}" use:link class="rise glass group relative overflow-hidden p-5 transition-transform hover:-translate-y-1" style="--hue:{c.hue};animation-delay:{i * 50}ms">
            <div class="pointer-events-none absolute -right-10 -top-10 h-40 w-40 rounded-full bg-[var(--accent)] opacity-25 blur-3xl transition-opacity group-hover:opacity-40"></div>
            <div class="relative flex items-start gap-4">
              <div class="min-w-0 flex-1">
                <div class="text-3xl">{c.emoji}</div>
                <div class="mt-3 line-clamp-2 font-display text-lg font-semibold leading-snug">{c.title}</div>
                <div class="mt-1 text-xs text-[var(--muted)]">{c.subject || 'Course'} · {c.level}</div>
              </div>
              <Ring value={pct} size={58} stroke={5} />
            </div>
            <div class="relative mt-4 flex items-center justify-between text-xs text-[var(--faint)]">
              <span>{c.completedCount}/{c.lessonCount} lessons</span>
              <ArrowRight size={15} class="text-[var(--accent)] transition-transform group-hover:translate-x-1" />
            </div>
          </a>
        {/each}
      </div>
    {:else}
      <a href="/new" use:link class="glass glow-border group flex flex-col items-center justify-center p-12 text-center">
        <Sparkles size={28} class="text-[var(--accent)]" />
        <div class="mt-3 font-display text-xl font-semibold">Create your first course</div>
        <div class="mt-1 text-sm text-[var(--muted)]">Describe anything — from quantum mechanics to system design interviews.</div>
      </a>
    {/if}
  </section>

  <section class="mt-10 grid gap-4 lg:grid-cols-[1fr_360px]">
    <div class="glass p-5">
      <div class="mb-4 flex items-center justify-between">
        <h2 class="font-display text-lg font-semibold">Activity</h2>
        <span class="text-xs text-[var(--faint)]">last 17 weeks</span>
      </div>
      <div class="grid grid-flow-col grid-rows-7 gap-[3px] overflow-x-auto pb-1">
        {#each heat as d}
          <div
            class="h-[13px] w-[13px] rounded-[3px] transition-colors"
            title="{d.key}: {d.count} activities"
            style="background:{['rgb(255 255 255 / .06)', 'hsl(var(--hue) 70% 40% / .55)', 'hsl(var(--hue) 80% 55% / .7)', 'hsl(var(--hue) 90% 65% / .85)', 'hsl(var(--hue) 95% 75%)'][level(d.count)]}"
          ></div>
        {/each}
      </div>
      <div class="mt-5 grid gap-3 sm:grid-cols-2">
        <a href="/code" use:link class="group flex items-center gap-3 rounded-xl border border-[var(--border)] bg-black/20 p-4 transition-colors hover:bg-white/[0.04]">
          <div class="grid h-10 w-10 place-items-center rounded-xl bg-cyan-400/10 text-cyan-300"><Code2 size={19} /></div>
          <div class="flex-1"><div class="font-semibold">Code Lab</div><div class="text-xs text-[var(--muted)]">Interview problems, real test runner</div></div>
          <ArrowRight size={15} class="text-[var(--faint)] transition-transform group-hover:translate-x-1" />
        </a>
        <a href="/math" use:link class="group flex items-center gap-3 rounded-xl border border-[var(--border)] bg-black/20 p-4 transition-colors hover:bg-white/[0.04]">
          <div class="grid h-10 w-10 place-items-center rounded-xl bg-fuchsia-400/10 text-fuchsia-300"><Sigma size={19} /></div>
          <div class="flex-1"><div class="font-semibold">Math Lab</div><div class="text-xs text-[var(--muted)]">Problem sets, symbolic answer checking</div></div>
          <ArrowRight size={15} class="text-[var(--faint)] transition-transform group-hover:translate-x-1" />
        </a>
      </div>
    </div>
    <div class="glass p-5">
      <h2 class="mb-4 font-display text-lg font-semibold">Recent</h2>
      <div class="space-y-3">
        {#each dash?.recent ?? [] as a}
          <div class="flex items-start gap-3 text-sm">
            <span class="mt-1.5 h-1.5 w-1.5 shrink-0 rounded-full bg-[var(--accent)]"></span>
            <div class="min-w-0 flex-1">
              <div class="truncate"><span class="text-[var(--muted)]">{activityLabel[a.kind] ?? a.kind}</span> {a.label}</div>
              <div class="text-xs text-[var(--faint)]">{ago(a.createdAt)}</div>
            </div>
          </div>
        {:else}
          <div class="text-sm text-[var(--faint)]">Nothing yet. Your learning history shows up here.</div>
        {/each}
      </div>
    </div>
  </section>
</div>
