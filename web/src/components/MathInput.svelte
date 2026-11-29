<script>
  // Rich math entry (MathLive) with a plain-text fallback. `value` is ascii-math / math.js syntax.
  import { onMount } from 'svelte';
  import { Keyboard, TextAa } from 'phosphor-svelte';

  let { value = $bindable(''), disabled = false, onenter } = $props();
  let el = $state();
  let plain = $state(false);
  let ready = $state(false);

  onMount(async () => {
    const { MathfieldElement } = await import('mathlive');
    MathfieldElement.fontsDirectory = 'https://cdn.jsdelivr.net/npm/mathlive@0.111.4/fonts/';
    MathfieldElement.soundsDirectory = null; // no keypress sounds
    ready = true;
  });

  $effect(() => {
    if (!el || plain) return;
    el.mathVirtualKeyboardPolicy = 'manual';
    el.smartFence = true;
    const onInput = () => (value = el.getValue('ascii-math'));
    const onKey = (e) => e.key === 'Enter' && onenter?.();
    el.addEventListener('input', onInput);
    el.addEventListener('keydown', onKey);
    return () => {
      el.removeEventListener('input', onInput);
      el.removeEventListener('keydown', onKey);
    };
  });

  $effect(() => {
    if (el && !plain) el.readOnly = disabled;
  });
</script>

<div class="flex items-stretch gap-2">
  <div class="min-w-0 flex-1">
    {#if plain || !ready}
      <input class="input font-mono" bind:value placeholder="e.g. 3x^2 + 2, sqrt(2)/2, pi/4" {disabled} onkeydown={(e) => e.key === 'Enter' && onenter?.()} />
    {:else}
      <math-field bind:this={el}></math-field>
    {/if}
  </div>
  {#if !plain && ready}
    <button class="btn btn-sm" title="Math keyboard" onclick={() => (el?.focus(), window.mathVirtualKeyboard?.show())} {disabled}><Keyboard size={16} /></button>
  {/if}
  <button class="btn btn-sm" title={plain ? 'Use equation editor' : 'Type plain text'} onclick={() => (plain = !plain)} {disabled}><TextAa size={16} /></button>
</div>
