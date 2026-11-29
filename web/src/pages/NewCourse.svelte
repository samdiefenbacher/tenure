<script>
  import { Sparkles, LoaderCircle, Wand2 } from '@lucide/svelte';
  import { api } from '../lib/api.js';
  import { app, toast } from '../lib/state.svelte.js';
  import { navigate } from '../lib/router.svelte.js';
  import ProviderToggle from '../components/ProviderToggle.svelte';

  let prompt = $state('');
  let level = $state('intermediate');
  let length = $state('standard');
  let generateAll = $state(false);
  let busy = $state(false);

  try {
    const p = sessionStorage.getItem('lms.newPrompt');
    if (p) {
      prompt = p;
      sessionStorage.removeItem('lms.newPrompt');
    }
  } catch {}

  const ideas = [
    ['🧮', 'Linear Algebra', 'Linear algebra at MIT 18.06 depth — vector spaces, eigenvalues, SVD, with lots of computation practice'],
    ['🧠', 'Machine Learning', 'Machine learning from first principles: math foundations through transformers, with coding labs in Python'],
    ['🏗️', 'System Design', 'System design for senior/staff engineering interviews — real architectures, trade-offs, and mock prompts'],
    ['⚡', 'DSA Interview Prep', 'Data structures & algorithms for FAANG interviews: patterns, complexity, 60+ coding problems with tests'],
    ['📈', 'Corporate Finance', 'Corporate finance & valuation like a top MBA program: DCF, capital structure, M&A'],
    ['🔭', 'Quantum Mechanics', 'Intro quantum mechanics (Griffiths level) with full derivations and problem sets'],
    ['🇪🇸', 'Spanish', 'Conversational Spanish from A2 to B2 with grammar, vocab drills and writing practice'],
    ['🧬', 'Molecular Biology', 'Molecular biology of the cell, college level, with exam-style questions'],
  ];

  async function create() {
    busy = true;
    try {
      const c = await api.post('/api/courses/generate', { prompt, level, length, provider: app.provider, generateAll });
      app.courses = [c, ...app.courses];
      navigate(`/courses/${c.id}`);
    } catch (e) {
      toast(e.message, 'error');
    } finally {
      busy = false;
    }
  }
</script>

<div class="mx-auto max-w-4xl px-4 py-10 sm:px-8 sm:py-16">
  <div class="rise text-center">
    <div class="chip chip-accent mx-auto"><Wand2 size={12} /> Course generator</div>
    <h1 class="mt-4 font-display text-4xl font-bold sm:text-6xl"><span class="gradient-text">Learn anything.</span></h1>
    <p class="mx-auto mt-4 max-w-xl text-[var(--muted)]">
      Describe what you want to master. Your AI professor designs a full syllabus — lessons, labs, quizzes, a midterm and a final — then writes each lesson as you reach it.
    </p>
  </div>

  <div class="rise glass glow-border mt-10 p-2" style="animation-delay:80ms">
    <textarea
      class="min-h-[150px] w-full resize-none bg-transparent p-5 text-lg leading-relaxed outline-none placeholder:text-[var(--faint)]"
      placeholder="e.g. Teach me real analysis like a rigorous first-year grad course, with proofs I write myself…"
      bind:value={prompt}
      onkeydown={(e) => e.key === 'Enter' && (e.metaKey || e.ctrlKey) && prompt.trim() && create()}
    ></textarea>
    <div class="flex flex-wrap items-center gap-3 border-t border-[var(--border)] p-3">
      <div class="seg">
        {#each ['beginner', 'intermediate', 'advanced'] as l}<button class:on={level === l} onclick={() => (level = l)} class="capitalize">{l}</button>{/each}
      </div>
      <div class="seg">
        {#each [['short', 'Short'], ['standard', 'Semester'], ['long', 'Deep dive']] as [k, label]}<button class:on={length === k} onclick={() => (length = k)}>{label}</button>{/each}
      </div>
      <ProviderToggle />
      <label class="flex cursor-pointer items-center gap-2 text-sm text-[var(--muted)]">
        <input type="checkbox" bind:checked={generateAll} class="accent-[var(--accent)]" /> Write all lessons now
      </label>
      <button class="btn btn-primary ml-auto px-5" disabled={!prompt.trim() || busy} onclick={create}>
        {#if busy}<LoaderCircle size={16} class="spin" />{:else}<Sparkles size={16} />{/if} Generate course
      </button>
    </div>
  </div>

  <div class="mt-10">
    <div class="label mb-3 text-center">Or start from an idea</div>
    <div class="grid gap-3 sm:grid-cols-2">
      {#each ideas as [emoji, title, p], i}
        <button class="rise glass group flex items-start gap-3 p-4 text-left transition-all hover:-translate-y-0.5 hover:bg-white/[0.06]" style="animation-delay:{120 + i * 30}ms" onclick={() => (prompt = p)}>
          <span class="text-2xl">{emoji}</span>
          <span><span class="block font-semibold">{title}</span><span class="mt-0.5 block text-xs leading-relaxed text-[var(--muted)]">{p}</span></span>
        </button>
      {/each}
    </div>
  </div>
</div>
