<script>
  import { ArrowUp, Square, Sparkles, GraduationCap, LoaderCircle } from '@lucide/svelte';
  import { untrack } from 'svelte';
  import Markdown from './Markdown.svelte';
  import ProviderToggle from './ProviderToggle.svelte';
  import { api, stream } from '../lib/api.js';
  import { app, toast } from '../lib/state.svelte.js';
  import { navigate } from '../lib/router.svelte.js';

  let { threadId = $bindable(null), courseId = null, lessonId = null, compact = false, oncreated, extraContext = $bindable(''), draft = $bindable('') } = $props();

  let messages = $state([]);
  let input = $state('');
  let sending = $state(false);
  let loading = $state(false);
  let controller;
  let scroller;

  $effect(() => {
    if (draft) {
      input = draft;
      draft = '';
    }
  });

  $effect(() => {
    const id = threadId;
    if (!id) {
      messages = [];
      return;
    }
    if (untrack(() => sending)) return;
    loading = true;
    api
      .get(`/api/chat/threads/${id}`)
      .then((d) => (messages = d.messages))
      .catch((e) => toast(e.message, 'error'))
      .finally(() => {
        loading = false;
        scrollDown();
      });
  });

  function scrollDown() {
    requestAnimationFrame(() => scroller && (scroller.scrollTop = scroller.scrollHeight));
  }

  async function send() {
    const text = input.trim();
    if (!text || sending) return;
    sending = true;
    input = '';
    try {
      if (!threadId) {
        const t = await api.post('/api/chat/threads', { provider: app.provider, courseId, lessonId });
        threadId = t.id;
        oncreated?.(t);
      }
      messages.push({ role: 'user', content: text });
      messages.push({ role: 'assistant', content: '', streaming: true });
      const reply = messages[messages.length - 1];
      scrollDown();
      controller = new AbortController();
      const ctx = extraContext;
      extraContext = '';
      await stream(
        `/api/chat/threads/${threadId}/messages`,
        { content: text, provider: app.provider, context: ctx },
        {
          meta: (m) => (reply.model = m.model),
          delta: (d) => {
            reply.content += d.text;
            if (scroller && scroller.scrollHeight - scroller.scrollTop - scroller.clientHeight < 160) scrollDown();
          },
          error: (e) => (reply.error = e.error),
        },
        controller.signal,
      );
      reply.streaming = false;
      oncreated?.();
    } catch (e) {
      if (e.name !== 'AbortError') toast(e.message, 'error');
      const last = messages[messages.length - 1];
      if (last?.streaming) last.streaming = false;
    } finally {
      sending = false;
    }
  }

  function stop() {
    controller?.abort();
  }

  function toCourse() {
    const convo = messages
      .slice(-8)
      .map((m) => `${m.role === 'user' ? 'Me' : 'Tutor'}: ${m.content.slice(0, 1500)}`)
      .join('\n\n');
    try {
      sessionStorage.setItem('lms.newPrompt', `Build a full course based on this conversation with my tutor:\n\n${convo}`);
    } catch {}
    navigate('/new');
  }

  const suggestions = [
    'Explain eigenvectors like I have strong intuition but rusty linear algebra',
    'Quiz me on dynamic programming patterns',
    'What should I learn to go from senior engineer to staff?',
    'Walk me through a proof that there are infinitely many primes',
  ];
</script>

<div class="flex h-full min-h-0 flex-col">
  <div bind:this={scroller} class="flex-1 overflow-y-auto {compact ? 'px-4' : 'px-4 sm:px-8'} py-6">
    {#if loading}
      <div class="space-y-4">{#each [1, 2, 3] as _}<div class="skeleton h-16"></div>{/each}</div>
    {:else if !messages.length}
      <div class="mx-auto flex h-full max-w-xl flex-col items-center justify-center text-center">
        <div class="pulse-glow grid h-14 w-14 place-items-center rounded-2xl bg-gradient-to-br from-[var(--accent)] to-[var(--accent-2)]">
          <GraduationCap size={26} class="text-black" />
        </div>
        <h2 class="mt-5 font-display text-2xl font-semibold">{lessonId ? 'Ask about this lesson' : 'What do you want to learn?'}</h2>
        <p class="mt-2 text-sm text-[var(--muted)]">
          {lessonId ? 'Your tutor has the full lesson in context and gives hints, not spoilers.' : 'Ask anything. When a conversation turns into a subject worth mastering, turn it into a full course.'}
        </p>
        {#if !compact}
          <div class="mt-6 grid w-full gap-2 sm:grid-cols-2">
            {#each suggestions as s}
              <button class="glass rounded-xl p-3 text-left text-sm text-[#d4d2e6] transition-colors hover:bg-white/[0.06]" onclick={() => ((input = s), send())}>{s}</button>
            {/each}
          </div>
        {/if}
      </div>
    {:else}
      <div class="mx-auto max-w-3xl space-y-6">
        {#each messages as m}
          {#if m.role === 'user'}
            <div class="flex justify-end">
              <div class="max-w-[85%] whitespace-pre-wrap rounded-2xl rounded-br-md bg-[var(--accent-soft)] px-4 py-3 text-[15px] ring-1 ring-[hsl(var(--hue)_90%_70%/0.2)]">{m.content}</div>
            </div>
          {:else}
            <div class="flex gap-3">
              <div class="mt-1 grid h-7 w-7 shrink-0 place-items-center rounded-lg bg-gradient-to-br from-[var(--accent)] to-[var(--accent-2)]">
                <Sparkles size={14} class="text-black" />
              </div>
              <div class="min-w-0 flex-1">
                {#if m.content}
                  <Markdown src={m.content} class={compact ? 'prose-sm' : ''} />
                {:else if m.streaming}
                  <div class="flex items-center gap-2 pt-1 text-sm text-[var(--muted)]"><LoaderCircle size={14} class="spin" /> Thinking…</div>
                {/if}
                {#if m.error}<div class="mt-2 rounded-lg border border-rose-400/30 bg-rose-400/10 p-2 text-sm text-rose-200">{m.error}</div>{/if}
              </div>
            </div>
          {/if}
        {/each}
      </div>
    {/if}
  </div>

  <div class="border-t border-[var(--border)] bg-black/20 p-3 sm:p-4">
    <div class="mx-auto max-w-3xl">
      <div class="glass flex items-end gap-2 !rounded-2xl p-2 focus-within:shadow-[0_0_0_4px_hsl(var(--hue)_90%_70%/0.1)]">
        <textarea
          class="max-h-48 min-h-[44px] flex-1 resize-none bg-transparent px-3 py-2.5 text-[15px] outline-none placeholder:text-[var(--faint)]"
          rows="1"
          placeholder="Message your tutor…"
          bind:value={input}
          onkeydown={(e) => {
            if (e.key === 'Enter' && !e.shiftKey) {
              e.preventDefault();
              send();
            }
          }}
          oninput={(e) => ((e.target.style.height = 'auto'), (e.target.style.height = e.target.scrollHeight + 'px'))}
        ></textarea>
        {#if sending}
          <button class="btn btn-sm h-10 w-10 !p-0" onclick={stop} aria-label="Stop"><Square size={14} /></button>
        {:else}
          <button class="btn btn-primary h-10 w-10 !p-0" onclick={send} disabled={!input.trim()} aria-label="Send"><ArrowUp size={18} /></button>
        {/if}
      </div>
      <div class="mt-2 flex items-center gap-2">
        <ProviderToggle small />
        {#if messages.length >= 2 && !lessonId}
          <button class="btn btn-ghost btn-sm ml-auto text-[var(--accent)]" onclick={toCourse}><GraduationCap size={14} /> Create course from this chat</button>
        {/if}
      </div>
    </div>
  </div>
</div>
