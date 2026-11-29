<script>
  // "Ask about this": a tutor thread that opens right under one section of a lesson.
  // Select text in the section first to quote it in the question.
  import { slide } from 'svelte/transition';
  import { ArrowUp, ChatCircleDots, CircleNotch, Quotes, Trash, X } from 'phosphor-svelte';
  import { api, stream } from '../lib/api.js';
  import { app, toast } from '../lib/state.svelte.js';
  import Markdown from './Markdown.svelte';

  let { lessonId, anchor, heading, text, sectionEl, thread = null, onchange } = $props();

  let open = $state(false);
  let draft = $state('');
  let quote = $state('');
  let sending = $state(false);
  let streamingText = $state('');
  let pending = $state(null); // the question being answered, shown before the server echoes it back
  let input = $state();
  let scroller = $state();

  const messages = $derived(thread?.messages ?? []);
  const count = $derived(messages.filter((m) => m.role === 'assistant').length);
  const SUGGESTIONS = ['Explain this more simply', 'Give me another example', 'Why does this work?', 'How does this connect to earlier lessons?'];

  function selectionInSection() {
    const sel = window.getSelection();
    if (!sel || sel.isCollapsed || !sectionEl) return '';
    const node = sel.anchorNode;
    if (!node || !sectionEl.contains(node.nodeType === 1 ? node : node.parentNode)) return '';
    return sel.toString().trim().slice(0, 600);
  }

  async function toggle() {
    if (!open) {
      const q = selectionInSection();
      if (q) quote = q;
    }
    open = !open;
    if (open) {
      await new Promise((r) => setTimeout(r, 220));
      input?.focus();
      scrollDown();
    }
  }

  function scrollDown() {
    requestAnimationFrame(() => scroller && (scroller.scrollTop = scroller.scrollHeight));
  }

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
        onchange?.(t); // keep it even if the reply fails, so a retry doesn't create a second thread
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
      onchange?.({ ...fresh.thread, messages: fresh.messages });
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

  async function remove() {
    if (!thread || !window.confirm('Delete this thread?')) return;
    await api.del(`/api/chat/threads/${thread.id}`);
    onchange?.(null);
    open = false;
  }

  function onKey(e) {
    if (e.key === 'Enter' && !e.shiftKey && !e.isComposing) {
      e.preventDefault();
      send();
    } else if (e.key === 'Escape') {
      open = false;
    }
  }

  // Grow the textarea with its content.
  function autosize(node) {
    const fit = () => ((node.style.height = 'auto'), (node.style.height = Math.min(node.scrollHeight, 200) + 'px'));
    node.addEventListener('input', fit);
    return { destroy: () => node.removeEventListener('input', fit) };
  }
</script>

<div class="mt-3 flex justify-end">
  <button
    class="flex items-center gap-1.5 rounded-full px-2.5 py-1 text-xs transition-colors
      {open ? 'bg-white/[0.08] text-white' : count ? 'text-[var(--brand)] hover:bg-white/[0.05]' : 'text-[var(--faint)] hover:bg-white/[0.05] hover:text-[var(--muted)]'}"
    onmousedown={(e) => e.preventDefault()}
    onclick={toggle}
    title="Ask the tutor about this section. Select text first to quote it."
  >
    <ChatCircleDots size={14} weight={count ? 'fill' : 'regular'} />
    {#if open}Close thread{:else if count}{count} {count === 1 ? 'reply' : 'replies'} · continue{:else}Ask about this{/if}
  </button>
</div>

{#if open}
  <div transition:slide={{ duration: 220 }} class="relative mt-2 rounded-xl border border-[var(--border)] bg-white/[0.02]">
    <span class="absolute bottom-3 left-0 top-3 w-[2px] rounded-full bg-[var(--brand)]/50"></span>
    <header class="flex items-center gap-2 border-b border-[var(--border)] px-4 py-2.5 text-xs text-[var(--faint)]">
      <ChatCircleDots size={14} />
      <span class="min-w-0 flex-1 truncate">Thread on <span class="text-[var(--muted)]">{heading || 'this section'}</span></span>
      {#if thread}<button class="rounded p-1 hover:bg-white/[0.06] hover:text-[var(--muted)]" onclick={remove} title="Delete thread"><Trash size={14} /></button>{/if}
      <button class="rounded p-1 hover:bg-white/[0.06] hover:text-[var(--muted)]" onclick={() => (open = false)} title="Close"><X size={14} /></button>
    </header>

    <div bind:this={scroller} class="max-h-[460px] space-y-4 overflow-y-auto px-4 py-4">
      {#each messages as m (m.id)}
        {#if m.role === 'user'}
          <div class="flex justify-end"><div class="max-w-[85%] rounded-2xl rounded-br-md bg-white/[0.07] px-3.5 py-2"><Markdown src={m.content} class="prose-sm" /></div></div>
        {:else}
          <Markdown src={m.content} class="prose-sm" />
        {/if}
      {/each}
      {#if pending}
        <div class="flex justify-end"><div class="max-w-[85%] rounded-2xl rounded-br-md bg-white/[0.07] px-3.5 py-2"><Markdown src={pending} class="prose-sm" /></div></div>
        {#if streamingText}
          <Markdown src={streamingText} class="prose-sm" />
        {:else}
          <div class="flex items-center gap-2 text-sm text-[var(--faint)]"><CircleNotch size={14} class="spin" /> Thinking…</div>
        {/if}
      {:else if !messages.length}
        <div class="text-sm text-[var(--muted)]">What's unclear about this part? Ask anything. The tutor sees this section and the rest of the lesson.</div>
        <div class="flex flex-wrap gap-1.5">
          {#each SUGGESTIONS as s}
            <button class="rounded-full border border-[var(--border)] px-3 py-1 text-xs text-[var(--muted)] transition-colors hover:border-[var(--border-strong)] hover:text-white" onclick={() => send(s)}>{s}</button>
          {/each}
        </div>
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
      <div class="flex items-end gap-2 rounded-xl border border-[var(--border)] bg-[var(--bg)] px-3 py-2 focus-within:border-[var(--border-strong)]">
        <textarea
          bind:this={input}
          bind:value={draft}
          use:autosize
          onkeydown={onKey}
          rows="1"
          placeholder={messages.length ? 'Follow up…' : 'Ask about this section…'}
          class="max-h-[200px] flex-1 resize-none bg-transparent py-1 text-sm outline-none placeholder:text-[var(--faint)]"
        ></textarea>
        <button class="grid h-7 w-7 shrink-0 place-items-center rounded-full bg-white text-black transition-opacity disabled:opacity-30" disabled={!draft.trim() || sending} onclick={() => send()} aria-label="Send">
          {#if sending}<CircleNotch size={14} class="spin" />{:else}<ArrowUp size={14} weight="bold" />{/if}
        </button>
      </div>
      <div class="mt-1.5 px-1 text-[10.5px] text-[var(--faint)]">Enter to send · Shift+Enter for a new line · select text in the section before opening to quote it</div>
    </div>
  </div>
{/if}
