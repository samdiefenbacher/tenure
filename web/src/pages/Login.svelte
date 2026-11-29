<script>
  import { ArrowRight, LoaderCircle } from '@lucide/svelte';
  import { api } from '../lib/api.js';
  import { app } from '../lib/state.svelte.js';

  let password = $state('');
  let error = $state('');
  let busy = $state(false);

  async function login(e) {
    e.preventDefault();
    busy = true;
    error = '';
    try {
      await api.post('/api/login', { password });
      app.authed = true;
    } catch (err) {
      error = err.message;
    } finally {
      busy = false;
    }
  }
</script>

<div class="grid min-h-screen place-items-center p-6">
  <form class="glass glow-border rise w-full max-w-sm p-8 text-center" onsubmit={login}>
    <div class="pulse-glow mx-auto grid h-16 w-16 place-items-center rounded-2xl bg-gradient-to-br from-[var(--accent)] to-[var(--accent-2)]">
      <svg viewBox="0 0 64 64" class="h-9 w-9"><path d="M14 46 32 16l18 30H38l-6-10-6 10z" fill="#0b0716" /></svg>
    </div>
    <h1 class="gradient-text mt-6 font-display text-3xl font-bold">Sam's LMS</h1>
    <p class="mt-2 text-sm text-[var(--muted)]">Learn anything. At university depth.</p>
    <input class="input mt-8 text-center" type="password" placeholder="Password" bind:value={password} autofocus />
    {#if error}<div class="mt-3 text-sm text-[var(--bad)]">{error}</div>{/if}
    <button class="btn btn-primary mt-4 w-full py-3" disabled={busy || !password}>
      {#if busy}<LoaderCircle size={16} class="spin" />{:else}Enter <ArrowRight size={16} />{/if}
    </button>
  </form>
</div>
