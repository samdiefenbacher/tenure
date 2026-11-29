<script>
  import { app, setProvider } from '../lib/state.svelte.js';
  let { small = false } = $props();
  const opts = [
    { id: 'claude', label: 'Claude' },
    { id: 'openai', label: 'Codex / GPT' },
  ];
</script>

<div class="seg {small ? 'scale-90 origin-left' : ''}">
  {#each opts as o}
    <button class:on={app.provider === o.id} onclick={() => setProvider(o.id)} title={app.meta.models?.[o.id] ?? ''}>
      <span class="mr-1.5 inline-block h-1.5 w-1.5 rounded-full align-middle {app.meta.providers?.[o.id] ? 'bg-emerald-400' : 'bg-white/20'}"></span>{o.label}
    </button>
  {/each}
</div>
