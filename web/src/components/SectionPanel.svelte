<script>
  // The panel that slides open under a lesson section, with two tabs:
  //   Ask   - a tutor thread about this section (not offered on graded quizzes/exams)
  //   Notes - Sam's own notes on this section
  // Text selected in the section before opening is attached as a quote to the question or note.
  import { slide } from 'svelte/transition';
  import { ArrowUp, ChatCircleDots, CircleNotch, FloppyDisk, NotePencil, PencilSimple, Quotes, Trash, X } from 'phosphor-svelte';
  import { api, stream } from '../lib/api.js';
  import { app, toast } from '../lib/state.svelte.js';
  import Markdown from './Markdown.svelte';

  let { lessonId, anchor, heading, text, sectionEl, thread = null, notes = [], canAsk = true, onthread, onnotes } = $props();

  let tab = $state(null); // null (closed) | 'ask' | 'notes'
  let quote = $state('');
  let input = $state();
  let scroller = $state();

  // ask
  let draft = $state('');
  let sending = $state(false);
  let streamingText = $state('');
  let pending = $state(null);
  const messages = $derived(thread?.messages ?? []);
  const replies = $derived(messages.filter((m) => m.role === 'assistant').length);
  const SUGGESTIONS = ['Explain this more simply', 'Give me another example', 'Why does this work?', 'How does this connect to earlier lessons?'];

  // notes
  let noteDraft = $state('');
  let saving = $state(false);
  let editing = $state(null); // { id, body }

  function selectionInSection() {
    const sel = window.getSelection();
    if (!sel || sel.isCollapsed || !sectionEl) return '';
    const node = sel.anchorNode;
    if (!node || !sectionEl.contains(node.nodeType === 1 ? node : node.parentNode)) return '';
    return sel.toString().trim().slice(0, 600);
  }

  async function show(which) {
    if (tab === which) return void (tab = null);
    const q = selectionInSection();
    if (q) quote = q;
    tab = which;
    await new Promise((r) => setTimeout(r, 230));
    input?.focus();
    scrollDown();
  }

  function scrollDown() {
    requestAnimationFrame(() => scroller && (scroller.scrollTop = scroller.scrollHeight));
  }

  // ----- ask -----
  async function send(textArg) {
    const q = (textArg ?? draft).trim();
    if (!q || sending) return;
    const content = quote ? `> ${quote.replace(/\n+/g, ' ')}\n\n${q}` : q;
    sending = true;
    streamingText = '';
    pending = content;
    draft = '';
    quote = '';
    scrollDown();
    try {
      let t = thread;
      if (!t) {
        t = await api.post('/api/chat/threads', {
          provider: app.provider,
          lessonId,
          anchor,
          title: heading || 'Lesson section',
          section: (heading ? `## ${heading}\n\n` : '') + text,
        });
        t = { ...t, messages: [] };
        onthread?.(t); // keep it even if the reply fails, so a retry doesn't create a second thread
      }
      await stream(
        `/api/chat/threads/${t.id}/messages`,
        { content, provider: app.provider },
        {
          delta: (d) => {
            streamingText += d.text;
            scrollDown();
          },
          error: (e) => toast(e.error, 'error'),
        },
      );
      const fresh = await api.get(`/api/chat/threads/${t.id}`);
      onthread?.({ ...fresh.thread, messages: fresh.messages });
    } catch (e) {
      toast(e.message, 'error');
      draft = q;
    } finally {
      sending = false;
      pending = null;
      streamingText = '';
      scrollDown();
    }
  }

  async function deleteThread() {
    if (!thread || !window.confirm('Delete this thread?')) return;
    await api.del(`/api/chat/threads/${thread.id}`);
    onthread?.(null);
  }

  // ----- notes -----
  async function saveNote() {
    const body = noteDraft.trim();
    if (!body || saving) return;
    saving = true;
    try {
      const n = await api.post('/api/notes', { lessonId, anchor, heading, quote, body });
      onnotes?.([...notes, n]);
      noteDraft = '';
      quote = '';
      scrollDown();
    } catch (e) {
      toast(e.message, 'error');
    } finally {
      saving = false;
    }
  }
  async function saveEdit() {
    if (!editing?.body.trim()) return;
    try {
      const n = await api.put(`/api/notes/${editing.id}`, { body: editing.body });
      onnotes?.(notes.map((x) => (x.id === n.id ? n : x)));
      editing = null;
    } catch (e) {
      toast(e.message, 'error');
    }
  }
  async function deleteNote(n) {
    if (!window.confirm('Delete this note?')) return;
    await api.del(`/api/notes/${n.id}`);
    onnotes?.(notes.filter((x) => x.id !== n.id));
  }

  function keys(e, submit) {
    if (e.key === 'Escape') {
      editing ? (editing = null) : (tab = null);
    } else if (tab === 'ask' && e.key === 'Enter' && !e.shiftKey && !e.isComposing) {
      e.preventDefault();
      submit();
    } else if (e.key === 'Enter' && (e.metaKey || e.ctrlKey)) {
      e.preventDefault();
      submit();
    }
  }

  function autosize(node) {
    const fit = () => ((node.style.height = 'auto'), (node.style.height = Math.min(node.scrollHeight, 240) + 'px'));
    node.addEventListener('input', fit);
    queueMicrotask(fit);
    return { destroy: () => node.removeEventListener('input', fit) };
  }

  const when = (t) => new Date(t).toLocaleDateString(undefined, { month: 'short', day: 'numeric' });
</script>

<div class="mt-3 flex justify-end gap-1">
  {#each [canAsk && ['ask', ChatCircleDots, replies ? `${replies} ${replies === 1 ? 'reply' : 'replies'}` : 'Ask about this', replies], ['notes', NotePencil, notes.length ? `${notes.length} ${notes.length === 1 ? 'note' : 'notes'}` : 'Note', notes.length]].filter(Boolean) as [key, Icon, label, n]}
    <button
      class="flex items-center gap-1.5 rounded-full px-2.5 py-1 text-xs transition-colors
        {tab === key ? 'bg-white/[0.08] text-white' : n ? 'text-[var(--brand)] hover:bg-white/[0.05]' : 'text-[var(--faint)] hover:bg-white/[0.05] hover:text-[var(--muted)]'}"
      onmousedown={(e) => e.preventDefault()}
      onclick={() => show(key)}
      title={key === 'ask' ? 'Ask the tutor about this section. Select text first to quote it.' : 'Take a note on this section. Select text first to quote it.'}
    >
      <Icon size={14} weight={n ? 'fill' : 'regular'} />
      {label}
    </button>
  {/each}
</div>

{#if tab}
  <div transition:slide={{ duration: 220 }} class="relative mt-2 rounded-xl border border-[var(--border)] bg-white/[0.02]">
    <span class="absolute bottom-3 left-0 top-3 w-[2px] rounded-full {tab === 'ask' ? 'bg-[var(--brand)]/50' : 'bg-[var(--warn)]/50'}"></span>
    <header class="flex items-center gap-1 border-b border-[var(--border)] px-3 py-2 text-xs">
      {#if canAsk}
        <button class="flex items-center gap-1.5 rounded-md px-2.5 py-1.5 {tab === 'ask' ? 'bg-white/[0.07] text-white' : 'text-[var(--faint)] hover:text-[var(--muted)]'}" onclick={() => (tab = 'ask')}>
          <ChatCircleDots size={14} /> Ask{#if replies}<span class="text-[var(--faint)]">{replies}</span>{/if}
        </button>
      {/if}
      <button class="flex items-center gap-1.5 rounded-md px-2.5 py-1.5 {tab === 'notes' ? 'bg-white/[0.07] text-white' : 'text-[var(--faint)] hover:text-[var(--muted)]'}" onclick={() => (tab = 'notes')}>
        <NotePencil size={14} /> Notes{#if notes.length}<span class="text-[var(--faint)]">{notes.length}</span>{/if}
      </button>
      <span class="ml-2 min-w-0 flex-1 truncate text-[var(--faint)]">{heading || 'This section'}</span>
      {#if tab === 'ask' && thread}<button class="rounded p-1 text-[var(--faint)] hover:bg-white/[0.06] hover:text-[var(--muted)]" onclick={deleteThread} title="Delete thread"><Trash size={14} /></button>{/if}
      <button class="rounded p-1 text-[var(--faint)] hover:bg-white/[0.06] hover:text-[var(--muted)]" onclick={() => (tab = null)} title="Close"><X size={14} /></button>
    </header>

    <div bind:this={scroller} class="max-h-[460px] space-y-4 overflow-y-auto px-4 py-4">
      {#if tab === 'ask'}
        {#each messages as m (m.id)}
          {#if m.role === 'user'}
            <div class="flex justify-end"><div class="max-w-[85%] rounded-2xl rounded-br-md bg-white/[0.07] px-3.5 py-2"><Markdown src={m.content} class="prose-sm" /></div></div>
          {:else}
            <Markdown src={m.content} class="prose-sm" />
          {/if}
        {/each}
        {#if pending}
          <div class="flex justify-end"><div class="max-w-[85%] rounded-2xl rounded-br-md bg-white/[0.07] px-3.5 py-2"><Markdown src={pending} class="prose-sm" /></div></div>
          {#if streamingText}<Markdown src={streamingText} class="prose-sm" />
          {:else}<div class="flex items-center gap-2 text-sm text-[var(--faint)]"><CircleNotch size={14} class="spin" /> Thinking…</div>{/if}
        {:else if !messages.length}
          <div class="text-sm text-[var(--muted)]">What's unclear about this part? The tutor sees this section and the rest of the lesson.</div>
          <div class="flex flex-wrap gap-1.5">
            {#each SUGGESTIONS as s}
              <button class="rounded-full border border-[var(--border)] px-3 py-1 text-xs text-[var(--muted)] transition-colors hover:border-[var(--border-strong)] hover:text-white" onclick={() => send(s)}>{s}</button>
            {/each}
          </div>
        {/if}
      {:else}
        {#each notes as n (n.id)}
          <article class="group rounded-lg border border-[var(--border)] bg-[var(--bg)]/60 px-3.5 py-3">
            {#if n.quote}
              <div class="mb-2 flex gap-2 text-xs italic text-[var(--muted)]"><Quotes size={12} weight="fill" class="mt-0.5 shrink-0 text-[var(--faint)]" /><span class="line-clamp-3">{n.quote}</span></div>
            {/if}
            {#if editing?.id === n.id}
              <textarea bind:value={editing.body} use:autosize onkeydown={(e) => keys(e, saveEdit)} class="w-full resize-none bg-transparent text-sm outline-none"></textarea>
              <div class="mt-2 flex justify-end gap-1">
                <button class="btn btn-ghost btn-sm" onclick={() => (editing = null)}>Cancel</button>
                <button class="btn btn-sm" onclick={saveEdit}><FloppyDisk size={13} /> Save</button>
              </div>
            {:else}
              <Markdown src={n.body} class="prose-sm" />
              <div class="mt-2 flex items-center gap-1 text-[11px] text-[var(--faint)]">
                <span>{when(n.updatedAt)}</span>
                <span class="ml-auto flex gap-0.5 opacity-0 transition-opacity group-hover:opacity-100 focus-within:opacity-100">
                  <button class="rounded p-1 hover:bg-white/[0.06] hover:text-[var(--muted)]" onclick={() => (editing = { id: n.id, body: n.body })} title="Edit"><PencilSimple size={13} /></button>
                  <button class="rounded p-1 hover:bg-white/[0.06] hover:text-[var(--muted)]" onclick={() => deleteNote(n)} title="Delete"><Trash size={13} /></button>
                </span>
              </div>
            {/if}
          </article>
        {:else}
          <div class="text-sm text-[var(--muted)]">Write down what you want to remember from this section, in your own words. Notes support Markdown and math, and they're collected on the Notes page.</div>
        {/each}
      {/if}
    </div>

    <div class="border-t border-[var(--border)] p-3">
      {#if quote}
        <div class="mb-2 flex items-start gap-2 rounded-lg bg-white/[0.04] px-3 py-2 text-xs text-[var(--muted)]">
          <Quotes size={13} weight="fill" class="mt-px shrink-0 text-[var(--faint)]" />
          <span class="line-clamp-3 flex-1">{quote}</span>
          <button class="text-[var(--faint)] hover:text-white" onclick={() => (quote = '')} aria-label="Remove quote"><X size={12} /></button>
        </div>
      {/if}
      {#if tab === 'ask'}
        <div class="flex items-end gap-2 rounded-xl border border-[var(--border)] bg-[var(--bg)] px-3 py-2 focus-within:border-[var(--border-strong)]">
          <textarea bind:this={input} bind:value={draft} use:autosize onkeydown={(e) => keys(e, () => send())} rows="1"
            placeholder={messages.length ? 'Follow up…' : 'Ask about this section…'}
            class="flex-1 resize-none bg-transparent py-1 text-sm outline-none placeholder:text-[var(--faint)]"></textarea>
          <button class="grid h-7 w-7 shrink-0 place-items-center rounded-full bg-white text-black transition-opacity disabled:opacity-30" disabled={!draft.trim() || sending} onclick={() => send()} aria-label="Send">
            {#if sending}<CircleNotch size={14} class="spin" />{:else}<ArrowUp size={14} weight="bold" />{/if}
          </button>
        </div>
        <div class="mt-1.5 px-1 text-[10.5px] text-[var(--faint)]">Enter to send · Shift+Enter for a new line · select text before opening to quote it</div>
      {:else}
        <div class="rounded-xl border border-[var(--border)] bg-[var(--bg)] px-3 py-2 focus-within:border-[var(--border-strong)]">
          <textarea bind:this={input} bind:value={noteDraft} use:autosize onkeydown={(e) => keys(e, saveNote)} rows="2"
            placeholder="Write a note… (Markdown and $math$ supported)"
            class="w-full resize-none bg-transparent py-1 text-sm outline-none placeholder:text-[var(--faint)]"></textarea>
          <div class="flex items-center justify-between">
            <span class="text-[10.5px] text-[var(--faint)]">Ctrl/⌘ + Enter to save</span>
            <button class="btn btn-sm" disabled={!noteDraft.trim() || saving} onclick={saveNote}>
              {#if saving}<CircleNotch size={13} class="spin" />{:else}<FloppyDisk size={13} />{/if} Save note
            </button>
          </div>
        </div>
      {/if}
    </div>
  </div>
{/if}
