<script>
  import { LayoutDashboard, Plus, MessageSquare, Code2, Sigma, Settings, LoaderCircle, LogOut, X } from '@lucide/svelte';
  import { app } from '../lib/state.svelte.js';
  import { route, link, navigate } from '../lib/router.svelte.js';
  import { api } from '../lib/api.js';

  let { activeCourseId = null } = $props();

  const nav = [
    { href: '/', name: 'dashboard', label: 'Dashboard', icon: LayoutDashboard },
    { href: '/chat', name: 'chat', label: 'Tutor Chat', icon: MessageSquare },
    { href: '/code', name: 'code', label: 'Code Lab', icon: Code2 },
    { href: '/math', name: 'math', label: 'Math Lab', icon: Sigma },
    { href: '/settings', name: 'settings', label: 'Settings', icon: Settings },
  ];

  const pct = (c) => (c.lessonCount ? Math.round((c.completedCount / c.lessonCount) * 100) : 0);

  async function logout() {
    await api.post('/api/logout');
    app.authed = false;
    navigate('/');
  }
</script>

<aside
  class="fixed inset-y-0 left-0 z-40 flex w-[280px] flex-col border-r border-[var(--border)] bg-[rgb(9_8_16/0.72)] backdrop-blur-2xl transition-transform duration-300 lg:translate-x-0 {app.sidebarOpen
    ? 'translate-x-0'
    : '-translate-x-full'}"
>
  <div class="flex items-center justify-between px-5 pb-4 pt-6">
    <a href="/" use:link class="group flex items-center gap-3">
      <div class="grid h-10 w-10 place-items-center rounded-xl bg-gradient-to-br from-[var(--accent)] to-[var(--accent-2)] shadow-[0_8px_30px_-6px_hsl(var(--hue)_90%_60%/0.7)] transition-transform group-hover:rotate-6">
        <svg viewBox="0 0 64 64" class="h-6 w-6"><path d="M14 46 32 16l18 30H38l-6-10-6 10z" fill="#0b0716" /></svg>
      </div>
      <div>
        <div class="font-display text-lg font-bold leading-none">Sam's LMS</div>
        <div class="mt-1 text-[11px] text-[var(--faint)]">learn anything</div>
      </div>
    </a>
    <button class="btn btn-ghost btn-sm lg:hidden" onclick={() => (app.sidebarOpen = false)} aria-label="Close menu"><X size={18} /></button>
  </div>

  <div class="px-3">
    <a href="/new" use:link class="btn btn-primary w-full justify-center py-2.5"><Plus size={17} /> New course</a>
  </div>

  <nav class="mt-4 space-y-0.5 px-3">
    {#each nav as n}
      {@const Icon = n.icon}
      <a
        href={n.href}
        use:link
        class="flex items-center gap-3 rounded-xl px-3 py-2 text-sm font-medium transition-colors {route.name === n.name
          ? 'bg-[var(--surface-2)] text-white'
          : 'text-[var(--muted)] hover:bg-[var(--surface)] hover:text-white'}"
      >
        <Icon size={17} />
        {n.label}
      </a>
    {/each}
  </nav>

  <div class="label mt-6 px-6">My courses</div>
  <div class="mt-2 flex-1 space-y-1 overflow-y-auto px-3 pb-4">
    {#each app.courses as c (c.id)}
      <a
        href="/courses/{c.id}"
        use:link
        style="--hue:{c.hue}"
        class="group block rounded-xl px-3 py-2.5 transition-colors {activeCourseId === c.id
          ? 'bg-[var(--surface-2)] ring-1 ring-[var(--border-strong)]'
          : 'hover:bg-[var(--surface)]'}"
      >
        <div class="flex items-center gap-2.5">
          <span class="grid h-8 w-8 shrink-0 place-items-center rounded-lg bg-[var(--accent-soft)] text-base">{c.emoji}</span>
          <div class="min-w-0 flex-1">
            <div class="truncate text-[13px] font-semibold {activeCourseId === c.id ? 'text-white' : 'text-[#d6d4e8]'}">{c.title}</div>
            {#if c.status === 'generating'}
              <div class="mt-0.5 flex items-center gap-1 text-[11px] text-[var(--accent)]"><LoaderCircle size={11} class="spin" /> Designing syllabus…</div>
            {:else if c.status === 'error'}
              <div class="mt-0.5 text-[11px] text-[var(--bad)]">Generation failed</div>
            {:else}
              <div class="mt-1.5 flex items-center gap-2">
                <div class="h-1 flex-1 overflow-hidden rounded-full bg-white/10">
                  <div class="h-full rounded-full bg-gradient-to-r from-[var(--accent)] to-[var(--accent-2)] transition-all duration-700" style="width:{pct(c)}%"></div>
                </div>
                <span class="text-[10px] tabular-nums text-[var(--faint)]">{pct(c)}%</span>
              </div>
            {/if}
          </div>
        </div>
      </a>
    {:else}
      <div class="px-3 py-6 text-center text-xs text-[var(--faint)]">No courses yet — create one.</div>
    {/each}
  </div>

  {#if app.authEnabled}
    <div class="border-t border-[var(--border)] p-3">
      <button class="btn btn-ghost btn-sm w-full justify-start text-[var(--muted)]" onclick={logout}><LogOut size={15} /> Sign out</button>
    </div>
  {/if}
</aside>

{#if app.sidebarOpen}
  <button class="fixed inset-0 z-30 bg-black/50 backdrop-blur-sm lg:hidden" onclick={() => (app.sidebarOpen = false)} aria-label="Close menu"></button>
{/if}
