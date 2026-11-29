<script>
  import { onDestroy } from 'svelte';
  import {
    BookOpen, Flask, ListChecks, Exam, Check, CircleNotch, MagicWand, Trash, ChatCircle, Plus, ArrowsClockwise, Warning, Clock, ArrowRight, ArrowCounterClockwise,
  } from 'phosphor-svelte';
  import { api, refreshCourses } from '../lib/api.js';
  import { app, toast } from '../lib/state.svelte.js';
  import { link, navigate } from '../lib/router.svelte.js';
  import ProgressTracker from '../components/ProgressTracker.svelte';
  import GradeCard from '../components/GradeCard.svelte';
  import { letterColor, fmtPct } from '../lib/grades.js';

  let { id } = $props();
  let course = $state(null);
  let error = $state('');
  let extendOpen = $state(false);
  let extendPrompt = $state('');
  let timer;

  const KIND = {
    lesson: { icon: BookOpen, label: 'Lesson' },
    lab: { icon: Flask, label: 'Lab' },
    quiz: { icon: ListChecks, label: 'Quiz' },
    exam: { icon: Exam, label: 'Exam' },
    review: { icon: ArrowCounterClockwise, label: 'Review' },
  };

  async function load() {
    try {
      course = await api.get(`/api/courses/${id}`);
      error = '';
      const busy = course.status === 'generating' || course.modules.some((m) => m.lessons.some((l) => l.genStatus === 'generating'));
      clearTimeout(timer);
      if (busy) timer = setTimeout(load, 3000);
      if (!busy && course.status !== 'generating') refreshCourses();
    } catch (e) {
      error = e.message;
    }
  }

  $effect(() => {
    id;
    course = null;
    load();
  });
  onDestroy(() => clearTimeout(timer));

  async function generateAll() {
    await api.post(`/api/courses/${id}/generate-all`, { provider: app.provider });
    toast('Writing every lesson in the background — feel free to start reading.', 'info');
    setTimeout(load, 800);
  }
  async function retry() {
    await api.post(`/api/courses/${id}/retry`);
    load();
  }
  async function extend() {
    try {
      await api.post(`/api/courses/${id}/extend`, { prompt: extendPrompt, provider: app.provider });
      extendOpen = false;
      extendPrompt = '';
      load();
    } catch (e) {
      toast(e.message, 'error');
    }
  }
  async function remove() {
    if (!window.confirm(`Delete "${course.title}" and all its progress?`)) return;
    await api.del(`/api/courses/${id}`);
    await refreshCourses();
    navigate('/');
  }

  const pending = $derived(course ? course.modules.flatMap((m) => m.lessons).filter((l) => l.genStatus !== 'ready').length : 0);
  const nextId = $derived(course?.modules.flatMap((m) => m.lessons).find((l) => l.progress !== 'completed')?.id ?? null);
  const modDone = (m) => m.lessons.length > 0 && m.lessons.every((l) => l.progress === 'completed');
  const modStarted = (m) => m.lessons.some((l) => l.progress);
  // Graded (first-attempt) score per quiz/exam.
  const graded = $derived(Object.fromEntries((course?.grade?.items ?? []).map((it) => [it.lessonId, it.score])));
</script>

{#if error}
  <div class="p-10 text-center text-[var(--bad)]">{error}</div>
{:else if !course}
  <div class="mx-auto max-w-4xl space-y-4 px-4 py-10 sm:px-8">
    <div class="skeleton h-12 w-2/3"></div>
    <div class="skeleton h-40"></div>
    <div class="skeleton h-72"></div>
  </div>
{:else if course.status === 'generating' && !course.modules.length}
  <div class="grid min-h-[80vh] place-items-center p-8 text-center">
    <div class="max-w-md">
      <CircleNotch size={32} class="spin mx-auto text-[var(--muted)]" />
      <h1 class="mt-6 font-display text-[2.6rem] leading-tight">Designing your syllabus</h1>
      <p class="mt-3 text-[var(--muted)]">Structuring modules, labs, quizzes and exams for:</p>
      <p class="mt-4 rounded-xl border border-[var(--border)] bg-white/[0.03] p-4 text-sm italic text-[#d4d4d4]">"{course.prompt}"</p>
      <p class="mt-4 text-xs text-[var(--faint)]">Usually 30–90 seconds.</p>
    </div>
  </div>
{:else if course.status === 'error' && !course.modules.length}
  <div class="grid min-h-[70vh] place-items-center p-8 text-center">
    <div class="max-w-md">
      <Warning size={32} class="mx-auto text-[var(--bad)]" />
      <h1 class="mt-4 font-display text-[2.2rem]">Couldn't generate this course</h1>
      <p class="mt-2 break-words text-sm text-[var(--muted)]">{course.error}</p>
      <div class="mt-6 flex justify-center gap-2">
        <button class="btn btn-primary" onclick={retry}><ArrowsClockwise size={15} /> Try again</button>
        <button class="btn" onclick={remove}><Trash size={15} /> Delete</button>
      </div>
    </div>
  </div>
{:else}
  <div class="mx-auto max-w-4xl px-4 py-8 sm:px-8 sm:py-12">
    <header>
      <div class="flex flex-wrap items-center gap-2 text-xs text-[var(--faint)]">
        <span class="text-base">{course.emoji}</span>
        {#if course.subject}<span>{course.subject}</span><span>·</span>{/if}
        <span class="capitalize">{course.level}</span><span>·</span>
        <span>{course.modules.length} modules</span><span>·</span>
        <span>{course.provider === 'openai' ? 'Codex / GPT' : 'Claude'}</span>
      </div>
      <h1 class="mt-3 font-display text-[3rem] leading-[1.05] sm:text-[3.4rem]">{course.title}</h1>
      <p class="mt-3 max-w-2xl text-[15px] leading-relaxed text-[var(--muted)]">{course.description}</p>
    </header>

    <div class="mt-8"><ProgressTracker {course} /></div>
    {#if course.grade?.total}<div class="mt-3"><GradeCard grade={course.grade} /></div>{/if}

    <div class="mt-3 flex flex-wrap gap-1">
      {#if pending > 0}
        <button class="btn btn-ghost btn-sm text-[var(--muted)]" onclick={generateAll}><MagicWand size={15} /> Write all {pending} remaining</button>
      {/if}
      <button class="btn btn-ghost btn-sm text-[var(--muted)]" onclick={() => (extendOpen = !extendOpen)}><Plus size={15} /> Extend</button>
      <button class="btn btn-ghost btn-sm text-[var(--muted)]" onclick={() => (app.tutor.open = true)}><ChatCircle size={15} /> Ask tutor</button>
      <button class="btn btn-ghost btn-sm ml-auto text-[var(--faint)]" onclick={remove}><Trash size={15} /> Delete</button>
    </div>
    {#if course.status === 'generating'}
      <div class="mt-3 flex items-center gap-2 text-sm text-[var(--muted)]"><CircleNotch size={14} class="spin" /> Adding modules…</div>
    {/if}
    {#if course.error}<div class="mt-3 text-sm text-[var(--warn)]">{course.error}</div>{/if}
    {#if extendOpen}
      <div class="page-in mt-3 flex flex-col gap-2 sm:flex-row">
        <input class="input" placeholder="What should come next? e.g. 'three modules on advanced topics and a capstone'" bind:value={extendPrompt} />
        <button class="btn btn-primary" disabled={!extendPrompt.trim()} onclick={extend}><MagicWand size={15} /> Extend</button>
      </div>
    {/if}

    <!-- Syllabus timeline -->
    <ol class="relative mt-12">
      {#each course.modules as m, mi}
        {@const done = modDone(m)}
        {@const doneCount = m.lessons.filter((l) => l.progress === 'completed').length}
        <li class="relative pb-10 pl-12 last:pb-0">
          {#if mi < course.modules.length - 1}
            <span class="absolute left-[15px] top-9 bottom-0 w-px {done ? 'bg-[var(--brand)]/50' : 'bg-[var(--border-strong)]'}"></span>
          {/if}
          <span
            class="absolute left-0 top-0 grid h-8 w-8 place-items-center rounded-full border text-xs font-medium tabular-nums
            {done ? 'border-transparent bg-[var(--brand)] text-[#0d0d0d]' : modStarted(m) ? 'border-[var(--brand)] text-[var(--brand)]' : 'border-[var(--border-strong)] text-[var(--faint)]'}"
          >
            {#if done}<Check size={15} weight="bold" />{:else}{mi + 1}{/if}
          </span>

          <div class="flex items-baseline gap-3 pt-0.5">
            <h2 class="font-display text-[1.75rem] leading-tight">{m.title}</h2>
            <span class="ml-auto shrink-0 text-xs tabular-nums text-[var(--faint)]">{doneCount}/{m.lessons.length}</span>
          </div>
          {#if m.summary}<p class="mt-1 text-sm text-[var(--muted)]">{m.summary}</p>{/if}

          <div class="mt-4 overflow-hidden rounded-xl border border-[var(--border)]">
            {#each m.lessons as l, li}
              {@const k = KIND[l.kind] ?? KIND.lesson}
              {@const isNext = l.id === nextId}
              <a
                href="/lessons/{l.id}"
                use:link
                class="group flex items-center gap-3.5 px-4 py-3 transition-colors hover:bg-white/[0.04] {li ? 'border-t border-[var(--border)]' : ''} {isNext ? 'bg-white/[0.03]' : ''}"
              >
                <span
                  class="grid h-5 w-5 shrink-0 place-items-center rounded-full border
                  {l.progress === 'completed' ? 'border-transparent bg-[var(--brand)] text-[#0d0d0d]' : l.progress && !l.readPct ? 'border-[var(--brand)]' : 'border-[var(--border-strong)]'}"
                >
                  {#if l.progress === 'completed'}<Check size={11} weight="bold" />
                  {:else if l.readPct > 0}
                    <svg viewBox="0 0 20 20" class="h-5 w-5 -rotate-90" aria-label="{Math.round(l.readPct)}% read"><circle cx="10" cy="10" r="7" fill="none" stroke="var(--brand)" stroke-width="2.5" pathLength="100" stroke-dasharray="{l.readPct} 100" /></svg>
                  {:else if l.progress}<span class="h-1.5 w-1.5 rounded-full bg-[var(--brand)]"></span>{/if}
                </span>
                <k.icon size={17} class="shrink-0 text-[var(--faint)]" />
                <span class="min-w-0 flex-1">
                  <span class="block truncate text-[15px] {l.progress === 'completed' ? 'text-[var(--muted)]' : ''}">{l.title}</span>
                  <span class="mt-0.5 block truncate text-xs text-[var(--faint)]">{l.summary}</span>
                </span>
                <span class="hidden shrink-0 items-center gap-3 text-xs text-[var(--faint)] sm:flex">
                  {#if l.genStatus === 'generating'}<span class="flex items-center gap-1"><CircleNotch size={12} class="spin" /> writing</span>
                  {:else if l.genStatus === 'error'}<span class="text-[var(--bad)]">failed</span>{/if}
                  {#if l.progress !== 'completed' && l.readPct > 0 && l.readPct < 100 && l.kind !== 'quiz' && l.kind !== 'exam'}<span class="tabular-nums">{Math.round(l.readPct)}% read</span>{/if}
                  {#if graded[l.id] != null}<span class="tabular-nums {graded[l.id] >= 70 ? 'text-[var(--brand)]' : 'text-[var(--warn)]'}" title="Graded (first attempt)">{Math.round(graded[l.id])}%</span>
                  {:else if l.bestScore != null}<span class="tabular-nums {l.bestScore >= 70 ? 'text-[var(--brand)]' : 'text-[var(--warn)]'}">{Math.round(l.bestScore)}%</span>{/if}
                  <span class="w-12">{k.label}</span>
                  <span class="flex w-11 items-center justify-end gap-1 tabular-nums"><Clock size={12} /> {l.minutes}m</span>
                </span>
                {#if isNext}
                  <span class="flex items-center gap-1 rounded-full bg-[var(--text)] px-2.5 py-1 text-xs font-medium text-[#0d0d0d]">Up next <ArrowRight size={12} weight="bold" /></span>
                {/if}
              </a>
            {/each}
          </div>
        </li>
      {/each}
    </ol>

    {#if course.grade?.final}
      <section class="page-in mt-12 rounded-2xl border border-[var(--border)] bg-white/[0.025] p-8 text-center">
        <div class="text-xs font-medium text-[var(--brand)]">Course complete</div>
        <div class="mt-3 font-display text-[5rem] leading-none {letterColor(course.grade.letter)}">{course.grade.letter}</div>
        <div class="mt-3 text-[var(--muted)]">Final grade {fmtPct(course.grade.percent)} · {course.grade.forCredit ? `${course.grade.credits} ${course.grade.credits === 1 ? 'credit' : 'credits'} toward your GPA` : 'not for credit'}</div>
        <a href="/transcript" use:link class="btn mt-6">View transcript <ArrowRight size={14} /></a>
      </section>
    {:else if course.grade?.total}
      <p class="mt-10 text-center text-xs text-[var(--faint)]">
        Final grade is set once every quiz and exam has been taken ({course.grade.taken}/{course.grade.total} so far).
      </p>
    {/if}
  </div>
{/if}
