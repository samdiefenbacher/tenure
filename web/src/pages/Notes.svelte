<script>
  // Every note across all courses, grouped by course and lesson, with search and Markdown export.
  import { DownloadSimple, MagnifyingGlass, NotePencil, PencilSimple, Quotes, Trash, ArrowRight } from 'phosphor-svelte';
  import { api } from '../lib/api.js';
  import { toast } from '../lib/state.svelte.js';
  import { link } from '../lib/router.svelte.js';
  import Markdown from '../components/Markdown.svelte';

  let notes = $state(null);
  let q = $state('');
  let editing = $state(null); // { id, body }
  let timer;

  async function load() {
    try {
      notes = await api.get(`/api/notes?q=${encodeURIComponent(q.trim())}`);
    } catch (e) {
      toast(e.message, 'error');
      notes = [];
    }
  }
  $effect(() => {
    q;
    clearTimeout(timer);
    timer = setTimeout(load, notes === null ? 0 : 250);
  });

  // course -> lesson -> notes, keeping the server's order
  const groups = $derived.by(() => {
    const out = [];
    for (const n of notes ?? []) {
      let c = out.at(-1);
      if (!c || c.id !== n.courseId) out.push((c = { id: n.courseId, title: n.courseTitle, emoji: n.courseEmoji, lessons: [] }));
      let l = c.lessons.at(-1);
      if (!l || l.id !== n.lessonId) c.lessons.push((l = { id: n.lessonId, title: n.lessonTitle, notes: [] }));
      l.notes.push(n);
    }
    return out;
  });

  async function saveEdit() {
    try {
      const n = await api.put(`/api/notes/${editing.id}`, { body: editing.body });
      notes = notes.map((x) => (x.id === n.id ? { ...x, body: n.body, updatedAt: n.updatedAt } : x));
      editing = null;
    } catch (e) {
      toast(e.message, 'error');
    }
  }
  async function remove(n) {
    if (!window.confirm('Delete this note?')) return;
    await api.del(`/api/notes/${n.id}`);
    notes = notes.filter((x) => x.id !== n.id);
  }
  const when = (t) => new Date(t).toLocaleDateString(undefined, { month: 'short', day: 'numeric', year: 'numeric' });
</script>

<div class="mx-auto max-w-3xl px-4 py-8 sm:px-8 sm:py-12">
  <div class="flex flex-wrap items-end gap-3">
    <div class="flex-1">
      <h1 class="font-display text-[3rem] leading-tight">Notes</h1>
      <p class="mt-1 text-[var(--muted)]">Everything you've written down, by course and lesson. Add notes from the <span class="text-[var(--text)]">Note</span> button under any lesson section.</p>
    </div>
    <a class="btn btn-sm" href="/api/notes/export" download><DownloadSimple size={15} /> Export Markdown</a>
  </div>

  <label class="mt-8 flex items-center gap-2 rounded-xl border border-[var(--border)] bg-white/[0.02] px-3 focus-within:border-[var(--border-strong)]">
    <MagnifyingGlass size={16} class="text-[var(--faint)]" />
    <input bind:value={q} class="h-11 flex-1 bg-transparent text-sm outline-none placeholder:text-[var(--faint)]" placeholder="Search notes, quotes, lessons and courses…" />
    {#if notes}<span class="text-xs tabular-nums text-[var(--faint)]">{notes.length}</span>{/if}
  </label>

  {#if notes === null}
    <div class="skeleton mt-8 h-40"></div>
  {:else if !notes.length}
    <div class="mt-10 rounded-2xl border border-dashed border-[var(--border-strong)] p-10 text-center">
      <NotePencil size={26} class="mx-auto text-[var(--faint)]" />
      <div class="mt-3 text-sm text-[var(--muted)]">{q ? 'No notes match that search.' : 'No notes yet. Open a lesson and press "Note" under any section.'}</div>
    </div>
  {:else}
    {#each groups as c (c.id)}
      <section class="mt-10">
        <a href="/courses/{c.id}" use:link class="flex items-center gap-2 hover:text-white"><span class="text-xl">{c.emoji}</span><h2 class="font-display text-[1.9rem] leading-tight">{c.title}</h2></a>
        {#each c.lessons as l (l.id)}
          <div class="mt-5">
            <a href="/lessons/{l.id}" use:link class="group flex items-center gap-1.5 text-sm font-medium text-[var(--muted)] hover:text-white">
              {l.title} <ArrowRight size={13} class="opacity-0 transition-opacity group-hover:opacity-100" />
            </a>
            <div class="mt-2 space-y-2">
              {#each l.notes as n (n.id)}
                <article class="group relative rounded-xl border border-[var(--border)] bg-white/[0.02] py-3 pl-5 pr-4">
                  <span class="absolute bottom-3 left-0 top-3 w-[2px] rounded-full bg-[var(--warn)]/50"></span>
                  {#if n.heading}<div class="mb-1 text-xs text-[var(--faint)]">{n.heading}</div>{/if}
                  {#if n.quote}
                    <div class="mb-2 flex gap-2 text-xs italic text-[var(--muted)]"><Quotes size={12} weight="fill" class="mt-0.5 shrink-0 text-[var(--faint)]" /><span>{n.quote}</span></div>
                  {/if}
                  {#if editing?.id === n.id}
                    <textarea bind:value={editing.body} rows="4" class="input w-full text-sm" onkeydown={(e) => (e.key === 'Enter' && (e.metaKey || e.ctrlKey) ? saveEdit() : e.key === 'Escape' && (editing = null))}></textarea>
                    <div class="mt-2 flex justify-end gap-1">
                      <button class="btn btn-ghost btn-sm" onclick={() => (editing = null)}>Cancel</button>
                      <button class="btn btn-sm" onclick={saveEdit}>Save</button>
                    </div>
                  {:else}
                    <Markdown src={n.body} class="prose-sm" />
                    <div class="mt-2 flex items-center text-[11px] text-[var(--faint)]">
                      <span>{when(n.updatedAt)}</span>
                      <span class="ml-auto flex gap-0.5 opacity-0 transition-opacity group-hover:opacity-100 focus-within:opacity-100">
                        <button class="rounded p-1 hover:bg-white/[0.06] hover:text-[var(--muted)]" onclick={() => (editing = { id: n.id, body: n.body })} title="Edit"><PencilSimple size={13} /></button>
                        <button class="rounded p-1 hover:bg-white/[0.06] hover:text-[var(--muted)]" onclick={() => remove(n)} title="Delete"><Trash size={13} /></button>
                      </span>
                    </div>
                  {/if}
                </article>
              {/each}
            </div>
          </div>
        {/each}
      </section>
    {/each}
  {/if}
</div>
