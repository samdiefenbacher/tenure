<script>
  import { onMount } from 'svelte';
  import { CheckCircle, Code, Cpu, FloppyDisk, Key, Bug, CaretRight, Copy, Trash } from 'phosphor-svelte';
  import { api } from '../lib/api.js';
  import { app, toast } from '../lib/state.svelte.js';

  let s = $state(null);
  let anthropicKey = $state('');
  let openaiKey = $state('');
  let claudeModel = $state('');
  let openaiModel = $state('');
  let saving = $state(false);
  let errors = $state([]);
  let openErr = $state(null); // { id, detail }

  onMount(async () => {
    app.hue = 265;
    s = await api.get('/api/settings');
    claudeModel = s.claudeModel;
    openaiModel = s.openaiModel;
    errors = await api.get('/api/errors').catch(() => []);
  });

  async function toggleErr(e) {
    if (openErr?.id === e.id) return void (openErr = null);
    openErr = { id: e.id, detail: null };
    const full = await api.get(`/api/errors/${e.id}`);
    if (openErr?.id === e.id) openErr = full;
  }
  async function copyErr(e) {
    const full = openErr?.id === e.id && openErr.detail != null ? openErr : await api.get(`/api/errors/${e.id}`);
    const text = `[${full.createdAt}] ${full.source} ${full.ref}\n${full.provider}:${full.model}\n${full.message}\n\n${full.detail}`;
    await navigator.clipboard.writeText(text);
    toast('Copied error with raw output', 'success');
  }
  async function clearErrors() {
    if (!window.confirm('Clear the whole error log?')) return;
    await api.del('/api/errors');
    errors = [];
    openErr = null;
  }
  const when = (t) => new Date(t).toLocaleString(undefined, { month: 'short', day: 'numeric', hour: 'numeric', minute: '2-digit' });

  async function save() {
    saving = true;
    try {
      const body = { claude_model: claudeModel, openai_model: openaiModel };
      if (anthropicKey) body.anthropic_api_key = anthropicKey;
      if (openaiKey) body.openai_api_key = openaiKey;
      s = await api.put('/api/settings', body);
      anthropicKey = openaiKey = '';
      app.meta = await api.get('/api/meta');
      toast('Settings saved', 'success');
    } catch (e) {
      toast(e.message, 'error');
    } finally {
      saving = false;
    }
  }

  async function clearKey(k) {
    s = await api.put('/api/settings', { [k]: '' });
    app.meta = await api.get('/api/meta');
  }

  const LABELS = { python: 'Python', javascript: 'JavaScript', go: 'Go', cpp: 'C++', java: 'Java' };
</script>

<div class="mx-auto max-w-3xl px-4 py-10 sm:px-8">
  <h1 class="font-display text-[2.6rem] leading-tight">Settings</h1>
  <p class="mt-2 text-[var(--muted)]">Connect your AI providers. Keys saved here are stored in your database and override Railway environment variables.</p>

  {#if s}
    <section class="glass mt-8 p-6">
      <div class="flex items-center gap-2"><Key size={17} class="text-[var(--accent)]" /><h2 class="font-display text-2xl">API keys</h2></div>

      {#each [
        { label: 'Anthropic (Claude)', key: 'anthropic_api_key', masked: s.anthropicKey, env: s.anthropicKeyEnv, href: 'https://console.anthropic.com/settings/keys', ph: 'sk-ant-…' },
        { label: 'OpenAI (Codex / GPT)', key: 'openai_api_key', masked: s.openaiKey, env: s.openaiKeyEnv, href: 'https://platform.openai.com/api-keys', ph: 'sk-…' },
      ] as k}
        <div class="mt-6">
          <div class="mb-2 flex items-center gap-2 text-sm font-semibold">
            {k.label}
            {#if k.masked}<span class="chip text-emerald-300"><CheckCircle size={11} /> {k.masked}</span>{/if}
            {#if k.env}<span class="chip">env var set</span>{/if}
            <a class="ml-auto text-xs font-normal text-[var(--accent)]" href={k.href} target="_blank" rel="noreferrer">Get a key ↗</a>
          </div>
          <div class="flex gap-2">
            {#if k.key === 'anthropic_api_key'}
              <input class="input font-mono text-sm" type="password" placeholder={k.masked ? 'Replace key…' : k.ph} bind:value={anthropicKey} autocomplete="off" />
            {:else}
              <input class="input font-mono text-sm" type="password" placeholder={k.masked ? 'Replace key…' : k.ph} bind:value={openaiKey} autocomplete="off" />
            {/if}
            {#if k.masked && !k.env}<button class="btn btn-sm" onclick={() => clearKey(k.key)}>Remove</button>{/if}
          </div>
        </div>
      {/each}
    </section>

    <section class="glass mt-4 p-6">
      <div class="flex items-center gap-2"><Cpu size={17} class="text-[var(--accent)]" /><h2 class="font-display text-2xl">Models</h2></div>
      <div class="mt-4 grid gap-4 sm:grid-cols-2">
        <label class="block"><span class="mb-1.5 block text-sm text-[var(--muted)]">Claude model</span><input class="input font-mono text-sm" bind:value={claudeModel} /></label>
        <label class="block"><span class="mb-1.5 block text-sm text-[var(--muted)]">OpenAI model</span><input class="input font-mono text-sm" bind:value={openaiModel} /></label>
      </div>
      <p class="mt-3 text-xs text-[var(--faint)]">Defaults: claude-opus-5-5 and gpt-5. Use any model id your key can access (e.g. a Codex model).</p>
    </section>

    <div class="mt-4 flex justify-end"><button class="btn btn-primary px-6" onclick={save} disabled={saving}><FloppyDisk size={15} /> Save</button></div>

    <section class="glass mt-8 p-6">
      <div class="flex items-center gap-2"><Code size={17} class="text-[var(--accent)]" /><h2 class="font-display text-2xl">Code runner</h2></div>
      <div class="mt-4 flex flex-wrap gap-2">
        {#each Object.entries(app.meta.languages ?? {}) as [l, ok]}
          <span class="chip {ok ? 'text-emerald-300' : 'text-[var(--faint)] line-through'}">{LABELS[l] ?? l}</span>
        {/each}
      </div>
      <p class="mt-3 text-xs text-[var(--faint)]">Toolchains installed on the server. The Railway image ships all five.</p>
    </section>

    <section class="glass mt-4 p-6">
      <div class="flex items-center gap-2">
        <Bug size={17} class="text-[var(--accent)]" /><h2 class="font-display text-2xl">Error log</h2>
        {#if errors.length}<button class="btn btn-ghost btn-sm ml-auto text-[var(--faint)]" onclick={clearErrors}><Trash size={14} /> Clear</button>{/if}
      </div>
      <p class="mt-2 text-xs text-[var(--faint)]">Failed generations, chats and server errors, with the model's raw output attached. Newest first, last 1000 kept.</p>
      <div class="mt-4 overflow-hidden rounded-xl border border-[var(--border)]">
        {#each errors as e, i (e.id)}
          <div class={i ? 'border-t border-[var(--border)]' : ''}>
            <button class="flex w-full items-start gap-3 px-4 py-3 text-left text-sm hover:bg-white/[0.03]" onclick={() => toggleErr(e)}>
              <CaretRight size={13} class="mt-1 shrink-0 text-[var(--faint)] transition-transform {openErr?.id === e.id ? 'rotate-90' : ''}" />
              <span class="min-w-0 flex-1">
                <span class="flex flex-wrap items-center gap-x-2 text-xs text-[var(--faint)]">
                  <span class="tabular-nums">{when(e.createdAt)}</span><span class="chip">{e.source}</span>
                  {#if e.model}<span class="font-mono">{e.model}</span>{/if}
                  {#if e.detailLen}<span>{Math.round(e.detailLen / 1024)} KB raw</span>{/if}
                </span>
                {#if e.ref}<span class="mt-1 block truncate">{e.ref}</span>{/if}
                <span class="mt-0.5 block break-words text-[var(--bad)]">{e.message}</span>
              </span>
            </button>
            {#if openErr?.id === e.id}
              <div class="px-4 pb-4">
                <div class="mb-2 flex justify-end"><button class="btn btn-sm" onclick={() => copyErr(e)}><Copy size={14} /> Copy</button></div>
                {#if openErr.detail == null}
                  <div class="skeleton h-24"></div>
                {:else if openErr.detail}
                  <pre class="max-h-96 overflow-auto whitespace-pre-wrap break-words rounded-lg bg-black/30 p-3 font-mono text-xs text-[var(--muted)]">{openErr.detail}</pre>
                {:else}
                  <div class="text-xs text-[var(--faint)]">No raw output for this error.</div>
                {/if}
              </div>
            {/if}
          </div>
        {:else}
          <div class="px-4 py-6 text-center text-sm text-[var(--faint)]">No errors logged.</div>
        {/each}
      </div>
    </section>
  {/if}
</div>
