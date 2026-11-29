<script>
  // Shared page for Code Lab (kind="code") and Math Lab (kind="math"): generate problems on demand, keep a history.
  import { Sparkles, LoaderCircle, CircleCheck, Trash2, Code2, Sigma, ChevronLeft } from '@lucide/svelte';
  import { api } from '../lib/api.js';
  import { app, toast } from '../lib/state.svelte.js';
  import { navigate, link } from '../lib/router.svelte.js';
  import ProviderToggle from '../components/ProviderToggle.svelte';
  import Blocks from '../components/blocks/Blocks.svelte';

  let { kind = 'code', id = null } = $props();

  const CFG = {
    code: {
      title: 'Code Lab',
      icon: Code2,
      hue: 190,
      blurb: 'Interview-grade problems with a real compiler and hidden tests. Python, JavaScript, Go, C++ and Java.',
      topics: ['Arrays & hashing', 'Two pointers', 'Sliding window', 'Binary search', 'Linked lists', 'Trees', 'Graphs (BFS/DFS)', 'Heaps', 'Dynamic programming', 'Backtracking', 'Intervals', 'Tries', 'Union-find', 'Bit manipulation', 'Monotonic stack', 'Shortest paths'],
    },
    math: {
      title: 'Math Lab',
      icon: Sigma,
      hue: 300,
      blurb: 'Problem sets with hints, worked solutions and symbolic answer checking — any equivalent form is accepted.',
      topics: ['Derivatives', 'Integrals', 'Limits', 'Series', 'Linear algebra', 'Eigenvalues', 'Differential equations', 'Probability', 'Combinatorics', 'Number theory', 'Multivariable calculus', 'Statistics', 'Algebra', 'Trigonometry', 'Complex numbers', 'Proof techniques'],
    },
  };
  const cfg = $derived(CFG[kind]);

  let items = $state([]);
  let item = $state(null);
  let topic = $state('');
  let difficulty = $state('medium');
  let busy = $state(false);

  async function loadList() {
    items = await api.get(`/api/practice?kind=${kind}`);
  }
  $effect(() => {
    kind;
    app.hue = CFG[kind].hue;
    loadList();
  });
  $effect(() => {
    if (id) api.get(`/api/practice/${id}`).then((p) => (item = p)).catch((e) => toast(e.message, 'error'));
    else item = null;
  });

  async function generate(t = topic) {
    if (!t.trim()) return;
    busy = true;
    try {
      const p = await api.post('/api/practice/generate', { kind, topic: t, difficulty, provider: app.provider });
      items = [p, ...items];
      navigate(`/${kind}/${p.id}`);
    } catch (e) {
      toast(e.message, 'error');
    } finally {
      busy = false;
    }
  }

  async function remove(p, e) {
    e.preventDefault();
    await api.del(`/api/practice/${p.id}`);
    loadList();
  }

  async function markSolved() {
    if (item && !item.solved) {
      await api.post(`/api/practice/${item.id}/solved`);
      item.solved = true;
      loadList();
    }
  }

  function solvedCode() {
    item.solved = true;
    loadList();
    toast('All tests passed. Solved!', 'success');
  }

  const content = $derived.by(() => {
    if (!item?.content) return null;
    return typeof item.content === 'string' ? JSON.parse(item.content) : item.content;
  });
  const diffColor = { easy: 'text-emerald-300', medium: 'text-amber-300', hard: 'text-rose-300' };
</script>

<div class="mx-auto max-w-5xl px-4 py-8 sm:px-8 sm:py-10">
  {#if item && content}
    <a href="/{kind}" use:link class="btn btn-ghost btn-sm -ml-2 mb-4 text-[var(--muted)]"><ChevronLeft size={15} /> {cfg.title}</a>
    <div class="flex flex-wrap items-center gap-2">
      <span class="chip chip-accent">{item.topic}</span>
      <span class="chip capitalize {diffColor[item.difficulty] ?? ''}">{item.difficulty}</span>
      {#if item.solved}<span class="chip text-emerald-300"><CircleCheck size={11} /> Solved</span>{/if}
    </div>
    <h1 class="mt-3 font-display text-3xl font-bold">{item.title}</h1>
    <div class="mt-8">
      {#key item.id}
        <Blocks {content} ctx={{ practiceId: item.id }} onsolved={solvedCode} />
      {/key}
    </div>
    <div class="mt-8 flex flex-wrap gap-2 border-t border-[var(--border)] pt-6">
      {#if kind === 'math' && !item.solved}<button class="btn btn-primary" onclick={markSolved}><CircleCheck size={15} /> Mark set complete</button>{/if}
      <button class="btn" disabled={busy} onclick={() => ((difficulty = item.difficulty), generate(item.topic))}>
        {#if busy}<LoaderCircle size={15} class="spin" />{:else}<Sparkles size={15} />{/if} Another {item.topic} problem
      </button>
    </div>
  {:else}
    <header class="rise">
      <div class="flex items-center gap-3">
        <div class="grid h-12 w-12 place-items-center rounded-2xl bg-[var(--accent-soft)] text-[var(--accent)]"><cfg.icon size={24} /></div>
        <h1 class="font-display text-4xl font-bold">{cfg.title}</h1>
      </div>
      <p class="mt-3 max-w-2xl text-[var(--muted)]">{cfg.blurb}</p>
    </header>

    <div class="rise glass glow-border mt-8 p-5" style="animation-delay:60ms">
      <div class="flex flex-col gap-3 sm:flex-row">
        <input class="input text-base" placeholder={kind === 'code' ? 'Topic — e.g. "graph cycle detection" or "LRU cache design"' : 'Topic — e.g. "integration by parts" or "Bayes theorem"'} bind:value={topic} onkeydown={(e) => e.key === 'Enter' && generate()} />
        <button class="btn btn-primary px-5" disabled={busy || !topic.trim()} onclick={() => generate()}>
          {#if busy}<LoaderCircle size={16} class="spin" /> Generating…{:else}<Sparkles size={16} /> Generate{/if}
        </button>
      </div>
      <div class="mt-3 flex flex-wrap items-center gap-3">
        <div class="seg">
          {#each ['easy', 'medium', 'hard'] as d}<button class:on={difficulty === d} class="capitalize" onclick={() => (difficulty = d)}>{d}</button>{/each}
        </div>
        <ProviderToggle />
      </div>
      <div class="mt-4 flex flex-wrap gap-2">
        {#each cfg.topics as t}
          <button class="chip cursor-pointer transition-colors hover:border-[var(--border-strong)] hover:text-white" disabled={busy} onclick={() => ((topic = t), generate(t))}>{t}</button>
        {/each}
      </div>
      {#if busy}<p class="mt-4 text-xs text-[var(--accent)]">Writing the problem{kind === 'code' ? ', reference solutions and tests, then verifying them' : ' set and worked solutions'}… (30–90s)</p>{/if}
    </div>

    <section class="mt-10">
      <div class="mb-3 flex items-baseline justify-between">
        <h2 class="font-display text-xl font-semibold">History</h2>
        <span class="text-xs text-[var(--faint)]">{items.filter((i) => i.solved).length} / {items.length} solved</span>
      </div>
      <div class="glass divide-y divide-[var(--border)] overflow-hidden">
        {#each items as p (p.id)}
          <a href="/{kind}/{p.id}" use:link class="group flex items-center gap-3 px-5 py-3.5 transition-colors hover:bg-white/[0.035]">
            {#if p.solved}<CircleCheck size={18} class="text-emerald-400" />{:else}<span class="h-[18px] w-[18px] rounded-full border-2 border-white/15"></span>{/if}
            <span class="min-w-0 flex-1">
              <span class="block truncate font-medium">{p.title}</span>
              <span class="text-xs text-[var(--faint)]">{p.topic} · {new Date(p.createdAt).toLocaleDateString()}</span>
            </span>
            <span class="chip capitalize {diffColor[p.difficulty] ?? ''}">{p.difficulty}</span>
            <button class="text-[var(--faint)] opacity-0 transition-opacity hover:text-[var(--bad)] group-hover:opacity-100" onclick={(e) => remove(p, e)} aria-label="Delete"><Trash2 size={14} /></button>
          </a>
        {:else}
          <div class="p-8 text-center text-sm text-[var(--faint)]">No problems yet — pick a topic above.</div>
        {/each}
      </div>
    </section>
  {/if}
</div>
