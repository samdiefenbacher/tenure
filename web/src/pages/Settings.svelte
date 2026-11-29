<script>
  import { onMount } from 'svelte';
  import { KeyRound, Save, CircleCheck, Cpu, Code2 } from '@lucide/svelte';
  import { api } from '../lib/api.js';
  import { app, toast } from '../lib/state.svelte.js';

  let s = $state(null);
  let anthropicKey = $state('');
  let openaiKey = $state('');
  let claudeModel = $state('');
  let openaiModel = $state('');
  let saving = $state(false);

  onMount(async () => {
    app.hue = 265;
    s = await api.get('/api/settings');
    claudeModel = s.claudeModel;
    openaiModel = s.openaiModel;
  });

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
  <h1 class="rise font-display text-4xl font-bold">Settings</h1>
  <p class="rise mt-2 text-[var(--muted)]">Connect your AI providers. Keys saved here are stored in your database and override Railway environment variables.</p>

  {#if s}
    <section class="rise glass mt-8 p-6">
      <div class="flex items-center gap-2"><KeyRound size={17} class="text-[var(--accent)]" /><h2 class="font-display text-lg font-semibold">API keys</h2></div>

      {#each [
        { label: 'Anthropic (Claude)', key: 'anthropic_api_key', masked: s.anthropicKey, env: s.anthropicKeyEnv, href: 'https://console.anthropic.com/settings/keys', ph: 'sk-ant-…' },
        { label: 'OpenAI (Codex / GPT)', key: 'openai_api_key', masked: s.openaiKey, env: s.openaiKeyEnv, href: 'https://platform.openai.com/api-keys', ph: 'sk-…' },
      ] as k}
        <div class="mt-6">
          <div class="mb-2 flex items-center gap-2 text-sm font-semibold">
            {k.label}
            {#if k.masked}<span class="chip text-emerald-300"><CircleCheck size={11} /> {k.masked}</span>{/if}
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

    <section class="rise glass mt-4 p-6" style="animation-delay:60ms">
      <div class="flex items-center gap-2"><Cpu size={17} class="text-[var(--accent)]" /><h2 class="font-display text-lg font-semibold">Models</h2></div>
      <div class="mt-4 grid gap-4 sm:grid-cols-2">
        <label class="block"><span class="mb-1.5 block text-sm text-[var(--muted)]">Claude model</span><input class="input font-mono text-sm" bind:value={claudeModel} /></label>
        <label class="block"><span class="mb-1.5 block text-sm text-[var(--muted)]">OpenAI model</span><input class="input font-mono text-sm" bind:value={openaiModel} /></label>
      </div>
      <p class="mt-3 text-xs text-[var(--faint)]">Defaults: claude-opus-5-5 and gpt-5. Use any model id your key can access (e.g. a Codex model).</p>
    </section>

    <div class="mt-4 flex justify-end"><button class="btn btn-primary px-6" onclick={save} disabled={saving}><Save size={15} /> Save</button></div>

    <section class="rise glass mt-8 p-6" style="animation-delay:120ms">
      <div class="flex items-center gap-2"><Code2 size={17} class="text-[var(--accent)]" /><h2 class="font-display text-lg font-semibold">Code runner</h2></div>
      <div class="mt-4 flex flex-wrap gap-2">
        {#each Object.entries(app.meta.languages ?? {}) as [l, ok]}
          <span class="chip {ok ? 'text-emerald-300' : 'text-[var(--faint)] line-through'}">{LABELS[l] ?? l}</span>
        {/each}
      </div>
      <p class="mt-3 text-xs text-[var(--faint)]">Toolchains installed on the server. The Railway image ships all five.</p>
    </section>
  {/if}
</div>
