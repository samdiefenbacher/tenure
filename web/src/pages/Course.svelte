<script>
  import { onDestroy } from 'svelte';
  import {
    BookOpen, FlaskConical, ClipboardCheck, GraduationCap, CircleCheck, Circle, CircleDashed, LoaderCircle,
    Wand2, Trash2, MessageSquare, Plus, RefreshCw, TriangleAlert, Clock,
  } from '@lucide/svelte';
  import { api, refreshCourses } from '../lib/api.js';
  import { app, toast } from '../lib/state.svelte.js';
  import { link, navigate } from '../lib/router.svelte.js';
  import ProgressTracker from '../components/ProgressTracker.svelte';

  let { id } = $props();
  let course = $state(null);
  let error = $state('');
  let extendOpen = $state(false);
  let extendPrompt = $state('');
  let timer;

  const KIND = {
    lesson: { icon: BookOpen, label: 'Lesson', color: 'var(--accent)' },
    lab: { icon: FlaskConical, label: 'Lab', color: '#5eead4' },
    quiz: { icon: ClipboardCheck, label: 'Quiz', color: '#fcd34d' },
    exam: { icon: GraduationCap, label: 'Exam', color: '#fb7185' },
  };

  async function load() {
    try {
      course = await api.get(`/api/courses/${id}`);
      app.hue = course.hue;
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
  function tutor() {
    app.tutor.open = true;
  }

  const pending = $derived(course ? course.modules.flatMap((m) => m.lessons).filter((l) => l.genStatus !== 'ready').length : 0);
</script>

{#if error}
  <div class="p-10 text-center text-[var(--bad)]">{error}</div>
{:else if !course}
  <div class="mx-auto max-w-5xl space-y-4 px-4 py-10 sm:px-8">
    <div class="skeleton h-12 w-2/3"></div>
    <div class="skeleton h-48"></div>
    <div class="skeleton h-72"></div>
  </div>
{:else if course.status === 'generating' && !course.modules.length}
  <div class="grid min-h-[80vh] place-items-center p-8 text-center">
    <div class="rise max-w-md">
      <div class="relative mx-auto h-28 w-28">
        <div class="absolute inset-0 animate-ping rounded-full bg-[var(--accent)] opacity-20"></div>
        <div class="pulse-glow relative grid h-28 w-28 place-items-center rounded-full bg-gradient-to-br from-[var(--accent)] to-[var(--accent-2)]">
          <Wand2 size={40} class="text-black" />
        </div>
      </div>
      <h1 class="mt-8 font-display text-3xl font-bold">Designing your syllabus</h1>
      <p class="mt-3 text-[var(--muted)]">Your professor is structuring modules, labs, quizzes and exams for:</p>
      <p class="mt-3 rounded-xl border border-[var(--border)] bg-black/20 p-3 text-sm italic text-[#d4d2e6]">"{course.prompt}"</p>
      <p class="mt-4 text-xs text-[var(--faint)]">This usually takes 30–90 seconds.</p>
    </div>
  </div>
{:else if course.status === 'error' && !course.modules.length}
  <div class="grid min-h-[70vh] place-items-center p-8 text-center">
    <div class="max-w-md">
      <TriangleAlert size={36} class="mx-auto text-[var(--bad)]" />
      <h1 class="mt-4 font-display text-2xl font-bold">Couldn't generate this course</h1>
      <p class="mt-2 break-words text-sm text-[var(--muted)]">{course.error}</p>
      <div class="mt-6 flex justify-center gap-2">
        <button class="btn btn-primary" onclick={retry}><RefreshCw size={15} /> Try again</button>
        <button class="btn" onclick={remove}><Trash2 size={15} /> Delete</button>
      </div>
    </div>
  </div>
{:else}
  <div class="mx-auto max-w-5xl px-4 py-8 sm:px-8 sm:py-10">
    <header class="rise flex flex-col gap-5 sm:flex-row sm:items-start">
      <div class="grid h-20 w-20 shrink-0 place-items-center rounded-3xl bg-[var(--accent-soft)] text-5xl ring-1 ring-[hsl(var(--hue)_90%_70%/0.25)]">{course.emoji}</div>
      <div class="min-w-0 flex-1">
        <div class="flex flex-wrap gap-2">
          {#if course.subject}<span class="chip chip-accent">{course.subject}</span>{/if}
          <span class="chip capitalize">{course.level}</span>
          <span class="chip">{course.modules.length} modules</span>
          <span class="chip">via {course.provider === 'openai' ? 'Codex / GPT' : 'Claude'}</span>
        </div>
        <h1 class="mt-3 font-display text-3xl font-bold leading-tight sm:text-4xl">{course.title}</h1>
        <p class="mt-2 max-w-3xl text-[var(--muted)]">{course.description}</p>
      </div>
    </header>

    <div class="rise mt-8" style="animation-delay:60ms"><ProgressTracker {course} /></div>

    <div class="rise mt-4 flex flex-wrap gap-2" style="animation-delay:100ms">
      {#if pending > 0}
        <button class="btn btn-sm" onclick={generateAll}><Wand2 size={14} /> Write all {pending} remaining lessons</button>
      {/if}
      <button class="btn btn-sm" onclick={() => (extendOpen = !extendOpen)}><Plus size={14} /> Extend course</button>
      <button class="btn btn-sm" onclick={tutor}><MessageSquare size={14} /> Ask tutor</button>
      <button class="btn btn-ghost btn-sm ml-auto text-[var(--muted)]" onclick={remove}><Trash2 size={14} /> Delete</button>
    </div>
    {#if course.status === 'generating'}
      <div class="mt-3 flex items-center gap-2 text-sm text-[var(--accent)]"><LoaderCircle size={14} class="spin" /> Adding modules…</div>
    {/if}
    {#if course.error}<div class="mt-3 text-sm text-[var(--warn)]">{course.error}</div>{/if}

    {#if extendOpen}
      <div class="rise glass mt-3 flex flex-col gap-2 p-3 sm:flex-row">
        <input class="input" placeholder="What should come next? e.g. 'add 3 modules on advanced topics and a capstone project'" bind:value={extendPrompt} />
        <button class="btn btn-primary" disabled={!extendPrompt.trim()} onclick={extend}><Wand2 size={15} /> Extend</button>
      </div>
    {/if}

    <div class="mt-10 space-y-8">
      {#each course.modules as m, mi}
        {@const doneCount = m.lessons.filter((l) => l.progress === 'completed').length}
        <section class="rise" style="animation-delay:{140 + mi * 40}ms">
          <div class="mb-3 flex items-baseline gap-3">
            <span class="font-display text-sm font-semibold text-[var(--accent)]">MODULE {String(mi + 1).padStart(2, '0')}</span>
            <h2 class="font-display text-xl font-semibold">{m.title}</h2>
            <span class="ml-auto text-xs tabular-nums text-[var(--faint)]">{doneCount}/{m.lessons.length}</span>
          </div>
          {#if m.summary}<p class="-mt-1 mb-3 text-sm text-[var(--muted)]">{m.summary}</p>{/if}
          <div class="glass divide-y divide-[var(--border)] overflow-hidden">
            {#each m.lessons as l}
              {@const k = KIND[l.kind] ?? KIND.lesson}
              <a href="/lessons/{l.id}" use:link class="group flex items-center gap-4 px-4 py-3.5 transition-colors hover:bg-white/[0.035] sm:px-5">
                <span class="shrink-0">
                  {#if l.progress === 'completed'}<CircleCheck size={20} class="text-emerald-400" />
                  {:else if l.progress === 'in_progress'}<CircleDashed size={20} class="text-[var(--accent)]" />
                  {:else}<Circle size={20} class="text-white/20" />{/if}
                </span>
                <span class="grid h-9 w-9 shrink-0 place-items-center rounded-xl bg-white/[0.04]" style="color:{k.color}"><k.icon size={17} /></span>
                <span class="min-w-0 flex-1">
                  <span class="block truncate font-medium group-hover:text-white">{l.title}</span>
                  <span class="block truncate text-xs text-[var(--faint)]">{l.summary}</span>
                </span>
                <span class="hidden shrink-0 items-center gap-3 text-xs text-[var(--faint)] sm:flex">
                  {#if l.genStatus === 'generating'}<span class="flex items-center gap-1 text-[var(--accent)]"><LoaderCircle size={12} class="spin" /> writing</span>
                  {:else if l.genStatus === 'error'}<span class="text-[var(--bad)]">failed</span>{/if}
                  {#if l.bestScore != null}<span class="chip {l.bestScore >= 70 ? 'text-emerald-300' : 'text-amber-300'}">{Math.round(l.bestScore)}%</span>{/if}
                  <span class="chip" style="color:{k.color}">{k.label}</span>
                  <span class="flex w-12 items-center justify-end gap-1"><Clock size={11} /> {l.minutes}m</span>
                </span>
              </a>
            {/each}
          </div>
        </section>
      {/each}
    </div>
  </div>
{/if}
