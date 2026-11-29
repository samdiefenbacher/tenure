<script>
  // ⌘K / Ctrl+K: jump to any page, course or lesson.
  import { tick } from 'svelte';
  import { MagnifyingGlass, SquaresFour, Plus, ChatCircle, Code, Sigma, GearSix, BookOpen, Flask, ListChecks, Exam, ArrowElbowDownLeft, ArrowCounterClockwise, GraduationCap, Notebook } from 'phosphor-svelte';
  import { api } from '../lib/api.js';
  import { app } from '../lib/state.svelte.js';
  import { navigate } from '../lib/router.svelte.js';

  let open = $state(false);
  let q = $state('');
  let sel = $state(0);
  let lessons = $state([]);
  let input = $state();

  const pages = [
    { label: 'Dashboard', href: '/', icon: SquaresFour, group: 'Go to' },
    { label: 'New course', href: '/new', icon: Plus, group: 'Go to' },
    { label: 'Tutor chat', href: '/chat', icon: ChatCircle, group: 'Go to' },
    { label: 'Code Lab', href: '/code', icon: Code, group: 'Go to' },
    { label: 'Math Lab', href: '/math', icon: Sigma, group: 'Go to' },
    { label: 'Notes', href: '/notes', icon: Notebook, group: 'Go to' },
    { label: 'Transcript & GPA', href: '/transcript', icon: GraduationCap, group: 'Go to' },
    { label: 'Settings', href: '/settings', icon: GearSix, group: 'Go to' },
  ];
  const KIND_ICON = { lesson: BookOpen, lab: Flask, quiz: ListChecks, exam: Exam, review: ArrowCounterClockwise };

  async function show() {
    open = true;
    q = '';
    sel = 0;
    await tick();
    input?.focus();
    // Lessons are loaded lazily, once per open.
    const courses = app.courses.filter((c) => c.status === 'ready');
    const details = await Promise.all(courses.map((c) => api.get(`/api/courses/${c.id}`).catch(() => null)));
    lessons = details.filter(Boolean).flatMap((c) =>
      c.modules.flatMap((m) => m.lessons.map((l) => ({ label: l.title, sub: c.title, href: `/lessons/${l.id}`, icon: KIND_ICON[l.kind] ?? BookOpen, group: 'Lessons', done: l.progress === 'completed' }))),
    );
  }

  const items = $derived.by(() => {
    const courses = app.courses.map((c) => ({ label: c.title, sub: c.subject, href: `/courses/${c.id}`, emoji: c.emoji, group: 'Courses' }));
    const all = [...pages, ...courses, ...lessons];
    const needle = q.trim().toLowerCase();
    if (!needle) return [...pages, ...courses.slice(0, 6)];
    const score = (it) => {
      const t = it.label.toLowerCase();
      if (t.startsWith(needle)) return 0;
      if (t.includes(needle)) return 1;
      if ((it.sub ?? '').toLowerCase().includes(needle)) return 2;
      return 9;
    };
    return all
      .map((it) => ({ it, s: score(it) }))
      .filter((x) => x.s < 9)
      .sort((a, b) => a.s - b.s)
      .slice(0, 40)
      .map((x) => x.it);
  });

  $effect(() => {
    q;
    sel = 0;
  });

  function go(it) {
    open = false;
    navigate(it.href);
  }

  function onKey(e) {
    if ((e.metaKey || e.ctrlKey) && e.key.toLowerCase() === 'k') {
      e.preventDefault();
      open ? (open = false) : show();
      return;
    }
    if (!open) return;
    if (e.key === 'Escape') open = false;
    else if (e.key === 'ArrowDown') (e.preventDefault(), (sel = Math.min(sel + 1, items.length - 1)), scrollSel());
    else if (e.key === 'ArrowUp') (e.preventDefault(), (sel = Math.max(sel - 1, 0)), scrollSel());
    else if (e.key === 'Enter' && items[sel]) (e.preventDefault(), go(items[sel]));
  }
  function scrollSel() {
    tick().then(() => document.querySelector(`[data-cmd="${sel}"]`)?.scrollIntoView({ block: 'nearest' }));
  }

  export function toggle() {
    open ? (open = false) : show();
  }
</script>

<svelte:window onkeydown={onKey} />

{#if open}
  <div class="fixed inset-0 z-[70] flex items-start justify-center bg-black/50 px-4 pt-[12vh]" role="presentation" onclick={(e) => e.target === e.currentTarget && (open = false)}>
    <div class="page-in w-full max-w-xl overflow-hidden rounded-2xl border border-[var(--border-strong)] bg-[var(--elevated)] shadow-2xl">
      <div class="flex items-center gap-3 border-b border-[var(--border)] px-4">
        <MagnifyingGlass size={18} class="text-[var(--faint)]" />
        <input bind:this={input} bind:value={q} class="h-14 flex-1 bg-transparent text-[15px] outline-none placeholder:text-[var(--faint)]" placeholder="Search courses, lessons, pages…" />
        <kbd>esc</kbd>
      </div>
      <div class="max-h-[50vh] overflow-y-auto p-2">
        {#each items as it, i}
          {#if i === 0 || items[i - 1].group !== it.group}
            <div class="px-3 pb-1 pt-3 text-[11px] font-medium text-[var(--faint)]">{it.group}</div>
          {/if}
          <button
            data-cmd={i}
            class="flex w-full items-center gap-3 rounded-lg px-3 py-2 text-left text-sm {sel === i ? 'bg-white/[0.08]' : ''}"
            onmouseenter={() => (sel = i)}
            onclick={() => go(it)}
          >
            {#if it.emoji}<span class="w-[18px] text-center">{it.emoji}</span>{:else}<it.icon size={18} class="shrink-0 text-[var(--muted)]" />{/if}
            <span class="min-w-0 flex-1 truncate">{it.label}</span>
            {#if it.done}<span class="h-1.5 w-1.5 rounded-full bg-[var(--brand)]"></span>{/if}
            {#if it.sub}<span class="max-w-[40%] truncate text-xs text-[var(--faint)]">{it.sub}</span>{/if}
            {#if sel === i}<ArrowElbowDownLeft size={14} class="text-[var(--faint)]" />{/if}
          </button>
        {:else}
          <div class="px-3 py-8 text-center text-sm text-[var(--faint)]">No matches</div>
        {/each}
      </div>
    </div>
  </div>
{/if}
