<script>
  import { ArrowCounterClockwise, ChatCircle, CheckCircle, CircleNotch, Clock, Eye, Lock, PaperPlaneRight, Play, XCircle } from 'phosphor-svelte';
  import Markdown from '../Markdown.svelte';
  import CodeEditor from '../CodeEditor.svelte';
  import QuestionShell from './QuestionShell.svelte';
  import { api } from '../../lib/api.js';
  import { app, toast } from '../../lib/state.svelte.js';

  let { block, ctx, assessment = false, locked = false, index = 0, onsolved } = $props();

  const LABELS = { python: 'Python', javascript: 'JavaScript', go: 'Go', cpp: 'C++', java: 'Java' };
  const TEMPLATES = {
    python: 'import sys\n\ndata = sys.stdin.read()\n',
    javascript: "const data = require('fs').readFileSync(0, 'utf8');\n",
    go: 'package main\n\nimport "fmt"\n\nfunc main() {\n\tfmt.Println()\n}\n',
    cpp: '#include <bits/stdc++.h>\nusing namespace std;\n\nint main() {\n}\n',
    java: 'import java.util.*;\n\npublic class Main {\n    public static void main(String[] args) {\n    }\n}\n',
  };

  const languages = $derived.by(() => {
    const list = block.languages?.length ? block.languages : Object.keys(block.starter ?? { python: 1 });
    return list.filter((l) => LABELS[l] && app.meta.languages[l] !== false);
  });
  const storeKey = (l) => `lms.code.${ctx.lessonId ? 'l' + ctx.lessonId : 'p' + ctx.practiceId}.${block.id}.${l}`;
  const starter = (l) => block.starter?.[l] ?? TEMPLATES[l] ?? '';
  const load = (l) => {
    try {
      return localStorage.getItem(storeKey(l)) ?? starter(l);
    } catch {
      return starter(l);
    }
  };

  let lang = $state(localStorage.getItem('lms.lang') || 'python');
  if (!languages.includes(lang)) lang = languages[0] ?? 'python';
  let code = $state(load(lang));
  let stdin = $state(block.tests?.find((t) => !t.hidden)?.input ?? '');
  let busy = $state('');
  let runOut = $state(null);
  let report = $state(null);
  let result = $state(null);
  let tab = $state('tests');
  let showSolution = $state(false);
  const points = $derived(block.points ?? 5);

  $effect(() => {
    try {
      localStorage.setItem(storeKey(lang), code);
    } catch {}
  });

  function switchLang(l) {
    lang = l;
    code = load(l);
    try {
      localStorage.setItem('lms.lang', l);
    } catch {}
  }

  async function run() {
    busy = 'run';
    tab = 'output';
    try {
      runOut = await api.post('/api/run', { language: lang, code, stdin });
    } catch (e) {
      toast(e.message, 'error');
    } finally {
      busy = '';
    }
  }

  export async function grade() {
    busy = 'submit';
    tab = 'tests';
    try {
      report = await api.post('/api/run/tests', { ...ctx, blockId: block.id, language: lang, code });
      const total = report.total || 1;
      const score = (points * report.passed) / total;
      result = { correct: report.passed === report.total, score, points, report: { passed: report.passed, total: report.total, cases: report.cases, compileError: report.compileError } };
      if (result.correct) onsolved?.();
    } catch (e) {
      toast(e.message, 'error');
      result = assessment ? { correct: false, score: 0, points } : null;
    } finally {
      busy = '';
    }
    return result;
  }
  export function getAnswer() {
    return { language: lang, code };
  }
  export function restore(saved) {
    if (saved?.answer?.code != null) {
      if (LABELS[saved.answer.language]) lang = saved.answer.language;
      code = saved.answer.code;
    }
    if (saved?.report) report = saved.report;
    result = { correct: saved.score >= saved.points, score: saved.score, points: saved.points };
  }

  function askTutor() {
    app.tutor.context = `Code problem "${block.title ?? ''}" — Sam's current ${LABELS[lang]} code:\n\`\`\`${lang}\n${code}\n\`\`\`` +
      (report ? `\nLatest test run: ${report.passed}/${report.total} passed.${report.compileError ? ' Compile error:\n' + report.compileError : ''}` : '');
    app.tutor.draft = "I'm stuck on this problem — can you give me a hint without the full solution?";
    app.tutor.open = true;
  }
</script>

<QuestionShell {block} {index} {result} kind="Coding problem">
  {#if block.title}<h3 class="mb-2 text-xl font-semibold text-white">{block.title}</h3>{/if}
  <Markdown src={block.prompt} />

  <div class="mt-5 flex flex-wrap items-center gap-2">
    <div class="seg">
      {#each languages as l}
        <button class:on={lang === l} onclick={() => switchLang(l)}>{LABELS[l]}</button>
      {/each}
    </div>
    <div class="ml-auto flex gap-1">
      <button class="btn btn-ghost btn-sm" title="Reset to starter code" onclick={() => (code = starter(lang))}><ArrowCounterClockwise size={14} /></button>
      <button class="btn btn-ghost btn-sm" onclick={askTutor}><ChatCircle size={14} /> Ask tutor</button>
    </div>
  </div>

  <div class="mt-3"><CodeEditor bind:value={code} language={lang} onrun={run} /></div>

  <div class="mt-3 overflow-hidden rounded-xl border border-[var(--border)] bg-black/25">
    <div class="flex border-b border-[var(--border)] text-xs font-semibold">
      {#each [['tests', `Tests${report ? ` · ${report.passed}/${report.total}` : ''}`], ['input', 'Custom input'], ['output', 'Output']] as [k, label]}
        <button class="px-4 py-2.5 transition-colors {tab === k ? 'border-b-2 border-[var(--accent)] text-white' : 'text-[var(--muted)] hover:text-white'}" onclick={() => (tab = k)}>{label}</button>
      {/each}
    </div>
    <div class="max-h-[340px] overflow-auto p-3 font-mono text-[12.5px]">
      {#if tab === 'input'}
        <textarea class="input min-h-[90px] font-mono text-[12.5px]" bind:value={stdin} placeholder="stdin for Run"></textarea>
      {:else if tab === 'output'}
        {#if busy === 'run'}
          <div class="flex items-center gap-2 text-[var(--muted)]"><CircleNotch size={14} class="spin" /> Running…</div>
        {:else if runOut}
          {#if runOut.compileError}
            <pre class="whitespace-pre-wrap text-rose-300">{runOut.compileError}</pre>
          {:else}
            <div class="mb-2 flex gap-3 text-[11px] text-[var(--faint)]">
              <span>exit {runOut.run.exitCode}</span><span>{runOut.run.timeMs} ms</span>{#if runOut.run.timedOut}<span class="text-amber-300">timed out</span>{/if}
            </div>
            <pre class="whitespace-pre-wrap text-[#e7e5f7]">{runOut.run.stdout || '(no output)'}</pre>
            {#if runOut.run.stderr}<pre class="mt-2 whitespace-pre-wrap text-rose-300">{runOut.run.stderr}</pre>{/if}
          {/if}
        {:else}
          <div class="text-[var(--faint)]">Press Run (Ctrl/⌘+Enter) to execute with your custom input.</div>
        {/if}
      {:else}
        {#if busy === 'submit'}
          <div class="flex items-center gap-2 text-[var(--muted)]"><CircleNotch size={14} class="spin" /> Running all tests…</div>
        {:else if report?.compileError}
          <pre class="whitespace-pre-wrap text-rose-300">{report.compileError}</pre>
        {:else if report}
          <div class="space-y-2">
            {#each report.cases as c}
              <div class="rounded-lg border p-2.5 {c.passed ? 'border-emerald-400/25 bg-emerald-400/[0.04]' : 'border-rose-400/25 bg-rose-400/[0.04]'}">
                <div class="flex items-center gap-2 font-sans text-xs font-semibold">
                  {#if c.passed}<CheckCircle size={14} class="text-emerald-400" />{:else}<XCircle size={14} class="text-rose-400" />{/if}
                  Test {c.index + 1}
                  {#if c.hidden}<span class="chip !py-0"><Lock size={10} /> hidden</span>{/if}
                  {#if c.timedOut}<span class="chip !py-0 text-amber-300"><Clock size={10} /> timeout</span>{/if}
                  <span class="ml-auto font-normal text-[var(--faint)]">{c.timeMs} ms</span>
                </div>
                {#if !c.hidden && !c.passed}
                  <div class="mt-2 grid gap-2 sm:grid-cols-3">
                    <div><div class="label mb-1">input</div><pre class="whitespace-pre-wrap text-[#cfcde3]">{c.input}</pre></div>
                    <div><div class="label mb-1">expected</div><pre class="whitespace-pre-wrap text-emerald-200">{c.expected}</pre></div>
                    <div><div class="label mb-1">got</div><pre class="whitespace-pre-wrap text-rose-200">{c.actual}</pre></div>
                  </div>
                {/if}
                {#if c.stderr && !c.passed}<pre class="mt-2 whitespace-pre-wrap text-rose-300">{c.stderr}</pre>{/if}
              </div>
            {/each}
          </div>
        {:else}
          <div class="space-y-2">
            {#each (block.tests ?? []).filter((t) => !t.hidden) as t, i}
              <div class="grid gap-2 rounded-lg border border-[var(--border)] p-2.5 sm:grid-cols-2">
                <div><div class="label mb-1">example {i + 1} input</div><pre class="whitespace-pre-wrap text-[#cfcde3]">{t.input}</pre></div>
                <div><div class="label mb-1">expected output</div><pre class="whitespace-pre-wrap text-[#cfcde3]">{t.output}</pre></div>
              </div>
            {/each}
            <div class="font-sans text-xs text-[var(--faint)]">
              {(block.tests ?? []).filter((t) => t.hidden).length} hidden tests run on submit.
              {#if block.verified}Expected outputs verified against a reference solution.{/if}
            </div>
          </div>
        {/if}
      {/if}
    </div>
  </div>

  {#snippet actions()}
    <button class="btn btn-sm" onclick={run} disabled={!!busy || locked}><Play size={14} /> Run</button>
    {#if !assessment}
      <button class="btn btn-primary btn-sm" onclick={grade} disabled={!!busy || locked}><PaperPlaneRight size={14} /> Submit</button>
      {#if block.solution && Object.keys(block.solution).length}
        <button class="btn btn-ghost btn-sm" onclick={() => (showSolution = !showSolution)}><Eye size={14} /> {showSolution ? 'Hide' : 'Reveal'} solution</button>
      {/if}
    {/if}
  {/snippet}

  {#snippet feedback()}
    <div class="text-sm text-[var(--muted)]">{report?.passed ?? 0} of {report?.total ?? 0} tests passed.</div>
  {/snippet}
</QuestionShell>

{#if showSolution && block.solution}
  {@const solLang = block.solution[lang] ? lang : Object.keys(block.solution)[0]}
  <div class="glass mt-2 p-5">
    <div class="label mb-2">Reference solution · {LABELS[solLang] ?? solLang}</div>
    <Markdown src={'```' + solLang + '\n' + block.solution[solLang] + '\n```'} />
  </div>
{/if}
