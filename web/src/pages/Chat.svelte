<script>
  import { onMount } from 'svelte';
  import { Plus, Trash2, MessageSquare } from '@lucide/svelte';
  import { api } from '../lib/api.js';
  import { app } from '../lib/state.svelte.js';
  import { navigate } from '../lib/router.svelte.js';
  import ChatPanel from '../components/ChatPanel.svelte';

  let { id = null } = $props();
  let threads = $state([]);
  let threadId = $state(null);

  $effect(() => {
    threadId = id ? +id : null;
  });

  async function loadThreads() {
    threads = await api.get('/api/chat/threads');
  }
  onMount(() => {
    app.hue = 265;
    loadThreads();
  });

  async function remove(t, e) {
    e.stopPropagation();
    await api.del(`/api/chat/threads/${t.id}`);
    if (threadId === t.id) navigate('/chat');
    loadThreads();
  }

  function created(t) {
    loadThreads();
    if (t?.id) navigate(`/chat/${t.id}`, { replace: true });
  }
</script>

<div class="flex h-[100dvh]">
  <div class="hidden w-64 shrink-0 flex-col border-r border-[var(--border)] bg-black/10 md:flex">
    <div class="p-3">
      <button class="btn w-full" onclick={() => navigate('/chat')}><Plus size={15} /> New chat</button>
    </div>
    <div class="flex-1 space-y-0.5 overflow-y-auto px-2 pb-3">
      {#each threads as t (t.id)}
        <div
          role="button"
          tabindex="0"
          class="group flex w-full cursor-pointer items-center gap-2 rounded-lg px-3 py-2 text-left text-sm transition-colors {threadId === t.id ? 'bg-[var(--surface-2)] text-white' : 'text-[var(--muted)] hover:bg-[var(--surface)]'}"
          onclick={() => navigate(`/chat/${t.id}`)}
          onkeydown={(e) => e.key === 'Enter' && navigate(`/chat/${t.id}`)}
        >
          <MessageSquare size={14} class="shrink-0 opacity-60" />
          <span class="flex-1 truncate">{t.title}</span>
          <button class="opacity-0 transition-opacity group-hover:opacity-100" onclick={(e) => remove(t, e)} aria-label="Delete chat"><Trash2 size={13} /></button>
        </div>
      {/each}
    </div>
  </div>
  <div class="min-w-0 flex-1">
    <ChatPanel bind:threadId oncreated={created} />
  </div>
</div>
