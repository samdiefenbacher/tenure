<script>
  import { onMount } from 'svelte';
  import { CheckCircle, Info, List, WarningCircle } from 'phosphor-svelte';
  import { api, refreshCourses } from './lib/api.js';
  import { app } from './lib/state.svelte.js';
  import { route } from './lib/router.svelte.js';
  import Sidebar from './components/Sidebar.svelte';
  import TutorDrawer from './components/TutorDrawer.svelte';
  import CommandPalette from './components/CommandPalette.svelte';
  import Login from './pages/Login.svelte';
  import Dashboard from './pages/Dashboard.svelte';
  import NewCourse from './pages/NewCourse.svelte';
  import Course from './pages/Course.svelte';
  import Lesson from './pages/Lesson.svelte';
  import Chat from './pages/Chat.svelte';
  import PracticeLab from './pages/PracticeLab.svelte';
  import Settings from './pages/Settings.svelte';
  import Transcript from './pages/Transcript.svelte';
  import Notes from './pages/Notes.svelte';

  let lessonCourseId = $state(null);
  let palette = $state();

  onMount(async () => {
    try {
      const s = await api.get('/api/session');
      app.authEnabled = s.authEnabled;
      app.authed = s.authenticated;
    } catch {
      app.authed = false;
    }
  });

  $effect(() => {
    if (app.authed) {
      refreshCourses();
      api.get('/api/meta').then((m) => (app.meta = m)).catch(() => {});
    }
  });

  // Close the mobile menu on navigation.
  $effect(() => {
    route.path;
    app.sidebarOpen = false;
  });

  $effect(() => {
    document.documentElement.style.setProperty('--hue', String(app.hue));
  });

  const activeCourseId = $derived(route.name === 'course' ? +route.params.id : route.name === 'lesson' ? lessonCourseId : null);
  const tutorLessonId = $derived(route.name === 'lesson' ? +route.params.id : null);
  const fullBleed = $derived(route.name === 'chat');
</script>

{#if app.authed === null}
  <div class="grid min-h-screen place-items-center"><div class="skeleton h-12 w-12 !rounded-2xl"></div></div>
{:else if !app.authed}
  <Login />
{:else}
  <Sidebar {activeCourseId} onsearch={() => palette?.toggle()} />
  <CommandPalette bind:this={palette} />
  <main class="h-[100dvh] overflow-y-auto lg:pl-[264px]">
    <button class="btn btn-sm fixed left-3 top-3 z-20 lg:hidden" onclick={() => (app.sidebarOpen = true)} aria-label="Open menu"><List size={18} /></button>
    {#key route.name === 'chat' ? 'chat' : route.name + (route.params.id ?? '')}
    <div class="page-in {fullBleed ? '' : 'pt-10 lg:pt-0'}">
      {#if route.name === 'dashboard'}
        <Dashboard />
      {:else if route.name === 'new'}
        <NewCourse />
      {:else if route.name === 'course'}
        <Course id={route.params.id} />
      {:else if route.name === 'lesson'}
        <Lesson id={route.params.id} oncourse={(c) => (lessonCourseId = c.id)} />
      {:else if route.name === 'chat'}
        <Chat id={route.params.id ?? null} />
      {:else if route.name === 'code'}
        <PracticeLab kind="code" id={route.params.id ?? null} />
      {:else if route.name === 'math'}
        <PracticeLab kind="math" id={route.params.id ?? null} />
      {:else if route.name === 'settings'}
        <Settings />
      {:else if route.name === 'transcript'}
        <Transcript />
      {:else if route.name === 'notes'}
        <Notes />
      {/if}
    </div>
    {/key}
  </main>
  {#if route.name !== 'chat'}
    <TutorDrawer courseId={activeCourseId} lessonId={tutorLessonId} />
  {/if}
{/if}

<div class="pointer-events-none fixed bottom-4 right-4 z-[60] flex flex-col items-end gap-2">
  {#each app.toasts as t (t.id)}
    <div class="pointer-events-auto flex max-w-sm items-start gap-2.5 rounded-xl border border-[var(--border)] bg-[var(--elevated)] px-4 py-3 text-sm shadow-lg">
      {#if t.kind === 'success'}<CheckCircle size={17} class="mt-0.5 shrink-0 text-emerald-400" />
      {:else if t.kind === 'error'}<WarningCircle size={17} class="mt-0.5 shrink-0 text-rose-400" />
      {:else}<Info size={17} class="mt-0.5 shrink-0 text-[var(--accent)]" />{/if}
      <span class="break-words">{t.message}</span>
    </div>
  {/each}
</div>
