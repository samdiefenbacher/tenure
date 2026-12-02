<script>
  import { onDestroy, onMount } from 'svelte';
  import { ArrowUUpLeft, ArrowsClockwise, CaretLeft, CaretRight, ChatCircle, CheckCircle, CircleNotch, Clock, MagicWand, Warning } from 'phosphor-svelte';
  import { api, refreshCourses } from '../lib/api.js';
  import { app, toast } from '../lib/state.svelte.js';
  import { link, navigate } from '../lib/router.svelte.js';
  import ProgressTracker from '../components/ProgressTracker.svelte';
  import Blocks from '../components/blocks/Blocks.svelte';
  import LessonRail from '../components/LessonRail.svelte';

  let { id, oncourse } = $props();
  let lesson = $state(null);
  let course = $state(null);
  let attempts = $state([]);
  let error = $state('');
  let timer;
  let phase = $state(0);
  let readPct = $state(0);
  let lessonEl = $state();
  let threads = $state(null); // "Ask about this" section threads
  let notes = $state(null); // Sam's section notes

  async function loadThreads() {
    const [t, n] = await Promise.all([api.get(`/api/lessons/${id}/threads`).catch(() => []), api.get(`/api/lessons/${id}/notes`).catch(() => [])]);
    threads = t;
    notes = n;
  }
  function onnotes(anchor, list) {
    notes = [...(notes ?? []).filter((n) => n.anchor !== anchor), ...list];
  }
  function onthread(anchor, t) {
    const rest = (threads ?? []).filter((x) => x.anchor !== anchor);
    threads = t ? [...rest, t] : rest;
  }

  onMount(() => {
    const main = document.querySelector('main');
    const onScroll = () => {
      const max = main.scrollHeight - main.clientHeight;
      readPct = max > 0 ? Math.min(100, (main.scrollTop / max) * 100) : 0;
    };
    main?.addEventListener('scroll', onScroll, { passive: true });
    return () => main?.removeEventListener('scroll', onScroll);
  });

  const KIND_LABEL = { lesson: 'Lesson', lab: 'Lab', quiz: 'Quiz', exam: 'Exam', review: 'Review' };
  const phases = ['Reviewing the syllabus', 'Building intuition', 'Writing worked examples', 'Designing practice problems', 'Checking the answer key', 'Verifying test cases'];
  const assessment = $derived(lesson && (lesson.kind === 'quiz' || lesson.kind === 'exam'));
  const graded = $derived(attempts.length ? attempts[attempts.length - 1] : null); // oldest attempt = the graded one
  const gradedScore = $derived(course?.grade?.items?.find((it) => it.lessonId === lesson?.id)?.score ?? null);

  async function loadCourse(courseId) {
    course = await api.get(`/api/courses/${courseId}`);
    app.hue = course.hue;
    oncourse?.(course);
  }

  async function load(first = false) {
    clearTimeout(timer);
    try {
      const l = await api.get(`/api/lessons/${id}`);
      if (l.id !== +id) return;
      lesson = l;
      error = '';
      if (l.genStatus === 'pending') {
        await api.post(`/api/lessons/${id}/generate`, { provider: app.provider });
        lesson.genStatus = 'generating';
      }
      if (lesson.genStatus === 'generating') {
        timer = setTimeout(() => load(), 2500);
      } else if (lesson.verifying) {
        timer = setTimeout(() => load(), 4000); // questions are being double-checked; pick up the checked version
      } else if (lesson.genStatus === 'ready' && assessment) {
        attempts = await api.get(`/api/lessons/${id}/attempts`);
      }
      if (lesson.genStatus === 'ready' && threads === null) loadThreads();
      if (first || lesson.genStatus === 'ready') loadCourse(l.courseId);
    } catch (e) {
      error = e.message;
    }
  }

  $effect(() => {
    id;
    lesson = null;
    attempts = [];
    threads = null;
    notes = null;
    load(true);
  });
  const phaseTimer = setInterval(() => (phase = (phase + 1) % phases.length), 3500);
  onDestroy(() => {
    clearTimeout(timer);
    clearInterval(phaseTimer);
  });

  const flat = $derived(course ? course.modules.flatMap((m) => m.lessons.map((l) => ({ ...l, module: m }))) : []);
  const idx = $derived(flat.findIndex((l) => l.id === +id));
  const prev = $derived(idx > 0 ? flat[idx - 1] : null);
  const next = $derived(idx >= 0 && idx < flat.length - 1 ? flat[idx + 1] : null);
  const moduleNo = $derived(course && lesson ? course.modules.findIndex((m) => m.id === lesson.moduleId) + 1 : 0);
  const content = $derived.by(() => {
    if (!lesson?.content) return null;
    try {
      return typeof lesson.content === 'string' ? JSON.parse(lesson.content) : lesson.content;
    } catch {
      return null;
    }
  });

  async function setProgress(status) {
    await api.post(`/api/lessons/${id}/progress`, { status });
    lesson.progress = status === 'reset' ? '' : status;
    if (status === 'completed') toast('Nice — lesson complete.', 'success');
    loadCourse(lesson.courseId);
    refreshCourses();
  }

  async function regenerate() {
    if (!window.confirm('Rewrite this lesson from scratch? Your progress is kept.')) return;
    await api.post(`/api/lessons/${id}/generate`, { force: true, provider: app.provider });
    lesson.genStatus = 'generating';
    timer = setTimeout(() => load(), 2500);
  }

  async function retryGen() {
    await api.post(`/api/lessons/${id}/generate`, { provider: app.provider });
    lesson.genStatus = 'generating';
    timer = setTimeout(() => load(), 2500);
  }

  async function submitted(a) {
    try {
      await api.post(`/api/lessons/${id}/attempts`, a);
      attempts = await api.get(`/api/lessons/${id}/attempts`);
      const pct = a.maxScore ? (a.score / a.maxScore) * 100 : 0;
      if (pct >= 70) lesson.progress = 'completed';
      loadCourse(lesson.courseId);
      refreshCourses();
    } catch (e) {
      toast(e.message, 'error');
    }
  }

  async function review() {
    try {
      const r = await api.post(`/api/lessons/${id}/review`, { provider: app.provider });
      refreshCourses();
      navigate(`/lessons/${r.id}`);
    } catch (e) {
      toast(e.message, 'error');
    }
  }

  async function onsolved() {
    if (lesson.kind === 'lab' && lesson.progress !== 'completed') {
      const codeBlocks = content?.blocks?.filter((b) => b.type === 'code').length ?? 0;
      if (codeBlocks === 1) setProgress('completed');
    }
  }
</script>

<div class="fixed left-0 right-0 top-0 z-30 h-[2px] lg:left-[264px]"><div class="h-full bg-[var(--brand)] transition-[width] duration-150" style="width:{readPct}%"></div></div>

<div class="mx-auto max-w-3xl px-4 py-6 sm:px-8 sm:py-8" bind:this={lessonEl}>
  {#if course}<div class="mb-6"><ProgressTracker {course} compact currentLessonId={+id} /></div>{/if}

  {#if error}
    <div class="p-10 text-center text-[var(--bad)]">{error}</div>
  {:else if !lesson}
    <div class="space-y-4"><div class="skeleton h-10 w-3/4"></div><div class="skeleton h-64"></div></div>
  {:else}
    <header class="">
      <div class="flex flex-wrap items-center gap-2 text-xs text-[var(--faint)]">
        {#if course}<a href="/courses/{course.id}" use:link class="hover:text-white">{course.title}</a><span>/</span>{/if}
        <span>Module {moduleNo}</span>
      </div>
      <div class="mt-3 flex flex-wrap items-center gap-2">
        <span class="chip chip-accent">{KIND_LABEL[lesson.kind] ?? 'Lesson'}</span>
        <span class="chip"><Clock size={11} /> {lesson.minutes} min</span>
        {#if lesson.progress === 'completed'}<span class="chip text-emerald-300"><CheckCircle size={11} /> Completed</span>{/if}
        {#if lesson.bestScore != null}<span class="chip">Best {Math.round(lesson.bestScore)}%</span>{/if}
      </div>
      <h1 class="mt-3 font-display text-[2.6rem] leading-[1.1]">{lesson.title}</h1>
      <p class="mt-2 text-[var(--muted)]">{lesson.summary}</p>
    </header>

    {#if lesson.genStatus === 'generating' || lesson.genStatus === 'pending'}
      <div class="glass mt-8 overflow-hidden p-8 text-center">
        <div class="mx-auto grid h-16 w-16 place-items-center rounded-2xl bg-[var(--accent)]">
          <MagicWand size={26} class="text-black" />
        </div>
        <div class="mt-5 font-display text-2xl">Writing this {KIND_LABEL[lesson.kind]?.toLowerCase() ?? 'lesson'}…</div>
        {#key phase}<div class="mt-2 text-sm text-[var(--accent)]">{phases[phase]}</div>{/key}
        <div class="mx-auto mt-8 max-w-xl space-y-3 text-left">
          <div class="skeleton h-5 w-2/3"></div>
          <div class="skeleton h-4"></div>
          <div class="skeleton h-4 w-11/12"></div>
          <div class="skeleton h-4 w-4/5"></div>
          <div class="skeleton mt-6 h-28"></div>
        </div>
        <p class="mt-6 text-xs text-[var(--faint)]">{assessment ? 'Any lessons this covers are written first, so every question matches what was actually taught. This can take a while for exams.' : 'Full lessons take 1–3 minutes.'} You can leave — it keeps writing in the background.</p>
      </div>
    {:else if lesson.genStatus === 'error'}
      <div class="glass mt-8 p-8 text-center">
        <Warning size={30} class="mx-auto text-[var(--bad)]" />
        <div class="mt-3 font-semibold">Generation failed</div>
        <div class="mt-1 break-words text-sm text-[var(--muted)]">{lesson.genError}</div>
        <button class="btn btn-primary mt-5" onclick={retryGen}><ArrowsClockwise size={15} /> Try again</button>
        <a href="/settings" use:link class="mt-3 block text-xs text-[var(--faint)] hover:text-[var(--muted)]">Details in Settings → Error log</a>
      </div>
    {:else if content}
      {#if assessment}
        <div class="mt-6 rounded-xl border border-[var(--border)] px-4 py-3 text-sm {attempts.length ? 'text-[var(--muted)]' : ''}">
          {#if graded}
            Submitted {new Date(graded.createdAt).toLocaleString([], { dateStyle: 'medium', timeStyle: 'short' })} · graded
            <span class="tabular-nums text-[var(--text)]">{Math.round(gradedScore ?? (graded.maxScore ? (graded.score / graded.maxScore) * 100 : 0))}%</span>.
            This {lesson.kind} is closed, and your answers are shown below.
          {:else}
            <span class="font-medium">Graded {lesson.kind}.</span> <span class="text-[var(--muted)]">You get one submission, and it counts toward your course grade and GPA. Answer everything before you submit.</span>
          {/if}
        </div>
      {/if}
      {#if lesson.verifying}
        <div class="glass mt-6 flex items-center gap-3 p-4 text-sm">
          <CircleNotch size={16} class="spin shrink-0 text-[var(--brand)]" />
          <span><span class="font-medium">Double-checking this {KIND_LABEL[lesson.kind]?.toLowerCase() ?? 'lesson'}'s questions.</span>
            <span class="text-[var(--muted)]">An independent solver is re-working every answer key{assessment ? '. The questions appear once it finishes.' : ', and anything wrong is fixed in place.'}</span></span>
        </div>
      {/if}
      <article class="mt-8">
        {#key lesson.id}
          {#if lessonEl}<LessonRail root={lessonEl} lessonId={lesson.id} initialRead={lesson.readPct} resume={lesson.resume} completed={lesson.progress === 'completed'} />{/if}
          {#if !(assessment && lesson.verifying)}<Blocks {content} ctx={{ lessonId: lesson.id }} {assessment} submission={graded} onsubmitted={submitted} {onsolved} onreview={review} {threads} {onthread} {notes} {onnotes} />{/if}
        {/key}
      </article>


      <footer class="mt-10 flex flex-wrap items-center gap-3 border-t border-[var(--border)] pt-6">
        {#if !assessment}
          {#if lesson.progress === 'completed'}
            <button class="btn" onclick={() => setProgress('reset')}><ArrowUUpLeft size={15} /> Mark incomplete</button>
          {:else}
            <button class="btn btn-primary" onclick={() => setProgress('completed')}><CheckCircle size={16} /> Mark complete</button>
          {/if}
        {/if}
        <button class="btn btn-ghost btn-sm" onclick={() => (app.tutor.open = true)}><ChatCircle size={14} /> Ask tutor</button>
        {#if !graded}<button class="btn btn-ghost btn-sm text-[var(--muted)]" onclick={regenerate}><ArrowsClockwise size={14} /> Regenerate</button>{/if}
        {#if content.generatedBy}<span class="ml-auto text-[11px] text-[var(--faint)]">written by {content.generatedBy}</span>{/if}
      </footer>
    {/if}

    <nav class="mt-8 grid gap-3 sm:grid-cols-2">
      {#if prev}
        <a href="/lessons/{prev.id}" use:link class="glass group flex items-center gap-3 p-4 transition-colors hover:bg-white/[0.05]">
          <CaretLeft size={18} class="text-[var(--faint)] transition-transform group-hover:-translate-x-1" />
          <div class="min-w-0"><div class="label">Previous</div><div class="truncate text-sm font-medium">{prev.title}</div></div>
        </a>
      {:else}<div></div>{/if}
      {#if next}
        <a href="/lessons/{next.id}" use:link class="glass group flex items-center justify-end gap-3 p-4 text-right transition-colors hover:bg-white/[0.05]">
          <div class="min-w-0"><div class="label">Next</div><div class="truncate text-sm font-medium">{next.title}</div></div>
          <CaretRight size={18} class="text-[var(--accent)] transition-transform group-hover:translate-x-1" />
        </a>
      {/if}
    </nav>
  {/if}
</div>
