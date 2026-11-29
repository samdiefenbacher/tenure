<script>
  // Slide-over tutor that knows the current course/lesson. Threads are remembered per lesson/course.
  import { X, Maximize2 } from '@lucide/svelte';
  import ChatPanel from './ChatPanel.svelte';
  import { app } from '../lib/state.svelte.js';
  import { navigate } from '../lib/router.svelte.js';

  let { courseId = null, lessonId = null } = $props();
  const key = $derived(lessonId ? `l${lessonId}` : courseId ? `c${courseId}` : 'general');
  let threadId = $state(null);

  function loadMap() {
    try {
      return JSON.parse(localStorage.getItem('lms.tutorThreads') || '{}');
    } catch {
      return {};
    }
  }
  $effect(() => {
    threadId = loadMap()[key] ?? null;
  });
  function created(t) {
    if (!t?.id) return;
    const m = loadMap();
    m[key] = t.id;
    try {
      localStorage.setItem('lms.tutorThreads', JSON.stringify(m));
    } catch {}
  }
</script>

{#if app.tutor.open}
  <button class="fixed inset-0 z-40 bg-black/40 backdrop-blur-[2px]" onclick={() => (app.tutor.open = false)} aria-label="Close tutor"></button>
{/if}
<aside
  class="fixed inset-y-0 right-0 z-50 flex w-full max-w-[520px] flex-col border-l border-[var(--border)] bg-[rgb(10_9_18/0.92)] shadow-2xl backdrop-blur-2xl transition-transform duration-300 {app.tutor.open
    ? 'translate-x-0'
    : 'translate-x-full'}"
>
  <header class="flex items-center gap-2 border-b border-[var(--border)] px-4 py-3">
    <div class="h-2 w-2 rounded-full bg-emerald-400 shadow-[0_0_10px_#34d399]"></div>
    <div class="font-display font-semibold">Tutor</div>
    <span class="text-xs text-[var(--faint)]">{lessonId ? 'knows this lesson' : courseId ? 'knows this course' : 'general'}</span>
    {#if threadId}
      <button class="btn btn-ghost btn-sm ml-auto" title="Open full screen" onclick={() => ((app.tutor.open = false), navigate(`/chat/${threadId}`))}><Maximize2 size={15} /></button>
    {/if}
    <button class="btn btn-ghost btn-sm {threadId ? '' : 'ml-auto'}" onclick={() => (app.tutor.open = false)} aria-label="Close"><X size={16} /></button>
  </header>
  <div class="min-h-0 flex-1">
    {#key key}
      <ChatPanel bind:threadId {courseId} {lessonId} compact oncreated={created} bind:extraContext={app.tutor.context} bind:draft={app.tutor.draft} />
    {/key}
  </div>
</aside>
