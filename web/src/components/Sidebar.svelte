<script>
  import { SquaresFour, NotePencil, ChatCircle, Code, Sigma, GearSix, CircleNotch, SignOut, X, MagnifyingGlass, GraduationCap, Notebook } from 'phosphor-svelte';
  import { app } from '../lib/state.svelte.js';
  import { route, link, navigate } from '../lib/router.svelte.js';
  import { api } from '../lib/api.js';

  let { activeCourseId = null, onsearch } = $props();

  const nav = [
    { href: '/', name: 'dashboard', label: 'Dashboard', icon: SquaresFour },
    { href: '/chat', name: 'chat', label: 'Tutor', icon: ChatCircle },
    { href: '/code', name: 'code', label: 'Code Lab', icon: Code },
    { href: '/math', name: 'math', label: 'Math Lab', icon: Sigma },
    { href: '/notes', name: 'notes', label: 'Notes', icon: Notebook },
    { href: '/transcript', name: 'transcript', label: 'Transcript', icon: GraduationCap },
  ];

  const pct = (c) => (c.lessonCount ? Math.round((c.completedCount / c.lessonCount) * 100) : 0);
  const isMac = /Mac|iPhone|iPad/.test(navigator.platform);

  async function logout() {
    await api.post('/api/logout');
    app.authed = false;
    navigate('/');
  }
</script>

<aside
  class="fixed inset-y-0 left-0 z-40 flex w-[264px] flex-col border-r border-[var(--border)] bg-[var(--sidebar)] transition-transform duration-300 lg:translate-x-0 {app.sidebarOpen
    ? 'translate-x-0'
    : '-translate-x-full'}"
>
  <div class="flex items-center gap-2 px-3 pt-3">
    <a href="/" use:link class="flex flex-1 items-center gap-2.5 rounded-lg px-2 py-1.5 hover:bg-white/[0.05]">
      <svg viewBox="0 0 64 64" class="h-6 w-6"><rect width="64" height="64" rx="14" fill="#ececec" /><path d="M14 46 32 16l18 30H38l-6-10-6 10z" fill="#171717" /></svg>
      <span class="font-display text-[1.35rem] leading-none">Tenure</span>
    </a>
    <a href="/new" use:link class="btn btn-ghost btn-sm !p-2" title="New course"><NotePencil size={19} /></a>
    <button class="btn btn-ghost btn-sm !p-2 lg:hidden" onclick={() => (app.sidebarOpen = false)} aria-label="Close menu"><X size={18} /></button>
  </div>

  <div class="mt-3 px-3">
    <button class="flex w-full items-center gap-2.5 rounded-lg border border-[var(--border)] bg-white/[0.03] px-3 py-2 text-sm text-[var(--faint)] transition-colors hover:border-[var(--border-strong)] hover:text-[var(--muted)]" onclick={onsearch}>
      <MagnifyingGlass size={16} />
      <span class="flex-1 text-left">Search</span>
      <kbd>{isMac ? '⌘' : 'Ctrl'} K</kbd>
    </button>
  </div>

  <nav class="mt-3 space-y-px px-3">
    {#each nav as n}
      {@const active = route.name === n.name}
      <a
        href={n.href}
        use:link
        class="flex items-center gap-3 rounded-lg px-3 py-2 text-sm transition-colors {active ? 'bg-white/[0.07] text-white' : 'text-[var(--muted)] hover:bg-white/[0.04] hover:text-white'}"
      >
        <n.icon size={18} weight={active ? 'fill' : 'regular'} />
        {n.label}
      </a>
    {/each}
  </nav>

  <div class="mt-6 flex items-center justify-between px-6">
    <span class="text-xs font-medium text-[var(--faint)]">Courses</span>
    <span class="text-xs tabular-nums text-[var(--faint)]">{app.courses.length}</span>
  </div>
  <div class="mt-1.5 flex-1 space-y-px overflow-y-auto px-3 pb-4">
    {#each app.courses as c (c.id)}
      {@const active = activeCourseId === c.id}
      <a href="/courses/{c.id}" use:link class="group flex items-center gap-2.5 rounded-lg px-3 py-2 transition-colors {active ? 'bg-white/[0.07]' : 'hover:bg-white/[0.04]'}">
        <span class="w-5 shrink-0 text-center text-[15px]">{c.emoji}</span>
        <span class="min-w-0 flex-1 truncate text-sm {active ? 'text-white' : 'text-[#cfcfcf]'}">{c.title}</span>
        {#if c.status === 'generating'}
          <CircleNotch size={14} class="spin shrink-0 text-[var(--faint)]" />
        {:else if c.status === 'error'}
          <span class="h-1.5 w-1.5 shrink-0 rounded-full bg-[var(--bad)]"></span>
        {:else}
          <svg viewBox="0 0 20 20" class="h-4 w-4 shrink-0 -rotate-90" aria-label="{pct(c)}% complete">
            <circle cx="10" cy="10" r="7.5" fill="none" stroke="rgb(255 255 255 / .12)" stroke-width="2.5" />
            <circle cx="10" cy="10" r="7.5" fill="none" stroke="var(--brand)" stroke-width="2.5" stroke-linecap="round" stroke-dasharray={47.1} stroke-dashoffset={47.1 * (1 - pct(c) / 100)} />
          </svg>
        {/if}
      </a>
    {:else}
      <a href="/new" use:link class="block rounded-lg px-3 py-6 text-center text-xs text-[var(--faint)] hover:text-[var(--muted)]">No courses yet — create one</a>
    {/each}
  </div>

  <div class="flex items-center gap-1 border-t border-[var(--border)] p-3">
    <a href="/settings" use:link class="flex flex-1 items-center gap-2.5 rounded-lg px-2 py-1.5 transition-colors hover:bg-white/[0.05] {route.name === 'settings' ? 'bg-white/[0.07]' : ''}">
      <span class="grid h-7 w-7 place-items-center rounded-full bg-[#3a3a3a] text-xs font-medium">S</span>
      <span class="flex-1 text-sm">Sam</span>
      <GearSix size={16} class="text-[var(--faint)]" />
    </a>
    {#if app.authEnabled}
      <button class="btn btn-ghost btn-sm !p-2 text-[var(--faint)]" onclick={logout} title="Sign out"><SignOut size={16} /></button>
    {/if}
  </div>
</aside>

{#if app.sidebarOpen}
  <button class="fixed inset-0 z-30 bg-black/50 lg:hidden" onclick={() => (app.sidebarOpen = false)} aria-label="Close menu"></button>
{/if}
