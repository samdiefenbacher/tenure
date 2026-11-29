<script>
  // Right-hand lesson navigator: a scrollbar-sized minimap of the lesson (sections, questions, where you are,
  // how far you've read, bookmarks) with a section index next to it. It also remembers the reading position and
  // restores it when the lesson is opened again.
  import { onMount } from 'svelte';
  import { ArrowCounterClockwise, ArrowUp, BookmarkSimple, CaretRight, X } from 'phosphor-svelte';
  import { api } from '../lib/api.js';
  import { toast } from '../lib/state.svelte.js';

  let { root, lessonId, initialRead = 0, resume = null, completed = false } = $props();

  const HEADER = 80; // px of the viewport treated as "already passed" when deciding where Sam is
  const QLABEL = { mcq: 'Multiple choice', math: 'Math', short: 'Short answer', code: 'Coding problem' };

  let main;
  let entries = $state([]); // { el, label, kind: 'top'|'h'|'q'|'cards'|'end', level, top, status }
  let scrollTop = $state(0);
  let viewH = $state(1);
  let contentH = $state(1);
  let trackH = $state(1);
  let furthest = $state(0); // px (content coords) of the furthest viewport bottom reached
  let restored = $state(null); // pill shown after jumping back to the saved spot
  let hovering = $state(false);
  let dragging = $state(false);
  let userScrolled = false;
  let lastSaved = '';
  let latest = null; // position at the last scroll, kept so it can still be saved after the DOM is gone
  let saveTimer;
  let bookmarks = $state([]); // { id, block, offset, label, top }

  const text = (el) => {
    const c = el.cloneNode(true);
    c.querySelectorAll('.katex-mathml, .sr-only').forEach((n) => n.remove());
    const t = c.textContent.replace(/\s+/g, ' ').trim();
    return t.length > 64 ? t.slice(0, 62) + '…' : t;
  };
  const yOf = (el) => el.getBoundingClientRect().top - main.getBoundingClientRect().top + main.scrollTop;

  // Build the index from the rendered lesson: headings, questions, flashcards, takeaways.
  function scan() {
    if (!root || !main) return;
    const list = [{ el: root, label: 'Overview', kind: 'top', level: 0 }];
    let q = 0;
    root.querySelectorAll('[data-block]').forEach((wrap) => {
      const type = wrap.dataset.type;
      if (type === 'markdown') {
        wrap.querySelectorAll('h1, h2, h3').forEach((h) => {
          const label = text(h);
          if (label) list.push({ el: h, label, kind: 'h', level: h.tagName === 'H3' ? 1 : 0 });
        });
      } else if (QLABEL[type]) {
        q++;
        list.push({ el: wrap, label: `Q${q} · ${QLABEL[type]}`, kind: 'q', level: 1, qel: wrap.querySelector('[data-qstatus]') });
      } else if (type === 'flashcards') {
        list.push({ el: wrap, label: 'Flashcards', kind: 'cards', level: 1 });
      } else if (type === 'takeaways') {
        list.push({ el: wrap, label: 'Key takeaways', kind: 'end', level: 0 });
      }
    });
    entries = list;
    measure();
  }

  function measure() {
    if (!main) return;
    viewH = main.clientHeight;
    contentH = main.scrollHeight;
    scrollTop = main.scrollTop;
    entries = entries.map((e) => ({ ...e, top: yOf(e.el), status: e.qel?.dataset.qstatus || '' }));
    bookmarks = bookmarks.map((b) => ({ ...b, top: bookmarkTop(b) }));
    furthest = Math.max(furthest, scrollTop + viewH);
  }

  function bookmarkTop(b) {
    const el = root.querySelector(`[data-block="${b.block}"]`);
    return el ? yOf(el) + b.offset * el.offsetHeight : 0;
  }

  const active = $derived.by(() => {
    let a = 0;
    entries.forEach((e, i) => {
      if (e.top <= scrollTop + viewH * 0.25) a = i;
    });
    return a;
  });
  const scale = $derived(trackH / Math.max(contentH, 1));
  const thumb = $derived({ top: scrollTop * scale, h: Math.max(24, viewH * scale) });
  const readPct = $derived(Math.min(100, (furthest / Math.max(contentH, 1)) * 100));

  function go(e) {
    main.scrollTo({ top: Math.max(0, e.top - 24), behavior: 'smooth' });
  }

  // Dragging / clicking the track scrubs the lesson.
  let trackEl;
  function scrubTo(clientY) {
    const r = trackEl.getBoundingClientRect();
    const y = Math.max(0, Math.min(r.height, clientY - r.top));
    main.scrollTo({ top: y / scale - viewH / 2 });
  }
  function down(e) {
    dragging = true;
    trackEl.setPointerCapture(e.pointerId);
    scrubTo(e.clientY);
  }
  const move = (e) => dragging && scrubTo(e.clientY);
  const up = () => (dragging = false);

  // ----- reading position -----
  function position() {
    const blocks = [...root.querySelectorAll('[data-block]')];
    const mt = main.getBoundingClientRect().top;
    let block = 0;
    let offset = 0;
    for (const b of blocks) {
      const r = b.getBoundingClientRect();
      if (r.bottom - mt > HEADER) {
        block = +b.dataset.block || 0;
        offset = r.height ? Math.max(0, Math.min(1, (HEADER - (r.top - mt)) / r.height)) : 0;
        break;
      }
    }
    const max = main.scrollHeight - main.clientHeight;
    return { block, offset: Math.round(offset * 1000) / 1000, pct: max > 0 ? Math.round((main.scrollTop / max) * 1000) / 10 : 0 };
  }
  function save(beacon = false) {
    if (!userScrolled || !latest) return;
    const p = { ...latest, read: Math.round(readPct * 10) / 10 };
    const key = JSON.stringify(p);
    if (key === lastSaved) return;
    lastSaved = key;
    const url = `/api/lessons/${lessonId}/position`;
    if (beacon && navigator.sendBeacon) navigator.sendBeacon(url, new Blob([key], { type: 'application/json' }));
    else api.post(url, p).catch(() => {});
  }

  // ----- bookmarks -----
  // Bookmark the spot at the top of the screen; pressing it again on a bookmarked spot removes it.
  async function toggleBookmark() {
    const p = position();
    const here = scrollTop + HEADER;
    const near = bookmarks.find((b) => Math.abs(b.top - here) < 60);
    if (near) return removeBookmark(near);
    const label = entries[active]?.kind === 'top' ? 'Overview' : (entries[active]?.label ?? 'Bookmark');
    try {
      const b = await api.post(`/api/lessons/${lessonId}/bookmarks`, { block: p.block, offset: p.offset, label });
      bookmarks = [...bookmarks, { ...b, top: bookmarkTop(b) }].sort((x, y) => x.top - y.top);
      toast(`Bookmarked · ${label}`, 'success');
    } catch (e) {
      toast(e.message, 'error');
    }
  }
  async function removeBookmark(b) {
    await api.del(`/api/bookmarks/${b.id}`).catch(() => {});
    bookmarks = bookmarks.filter((x) => x.id !== b.id);
  }
  const goBookmark = (b) => main.scrollTo({ top: Math.max(0, b.top - HEADER), behavior: 'smooth' });

  // Pull the "furthest read" mark back to the bottom of the screen (scroll to the top first to reset to zero).
  function resetRead() {
    userScrolled = true;
    furthest = main.scrollTop < 8 ? 0 : scrollTop + viewH;
    latest = position();
    const p = { ...latest, read: Math.round(readPct * 10) / 10, reset: true };
    lastSaved = JSON.stringify({ ...latest, read: p.read });
    api.post(`/api/lessons/${lessonId}/position`, p).catch(() => {});
    toast(furthest ? `Reading progress reset to ${Math.round(readPct)}%` : 'Reading progress reset', 'info');
  }

  function restore() {
    if (!resume || resume.pct < 2 || (completed && resume.pct > 95)) return;
    const el = root.querySelector(`[data-block="${resume.block}"]`);
    const top = el ? yOf(el) + resume.offset * el.offsetHeight - HEADER : (resume.pct / 100) * (main.scrollHeight - main.clientHeight);
    main.scrollTo({ top: Math.max(0, top) });
    const near = [...entries].reverse().find((e) => e.top <= top + viewH * 0.25 && e.kind !== 'top');
    restored = { label: near?.label ?? null };
    setTimeout(() => (restored = null), 9000);
  }

  function onKey(e) {
    const t = e.target;
    if (e.metaKey || e.ctrlKey || e.altKey || t.closest?.('input, textarea, [contenteditable], math-field, .cm-editor')) return;
    if (e.key === ']' && active < entries.length - 1) (e.preventDefault(), go(entries[active + 1]));
    else if (e.key === '[' && active > 0) (e.preventDefault(), go(entries[active - 1]));
    else if (e.key === 'b' || e.key === 'B') (e.preventDefault(), toggleBookmark());
  }

  onMount(() => {
    main = document.querySelector('main');
    main.classList.add('lesson-rail-on');
    furthest = (initialRead / 100) * main.scrollHeight;
    scan();
    api.get(`/api/lessons/${lessonId}/bookmarks`).then((bs) => (bookmarks = bs.map((b) => ({ ...b, top: bookmarkTop(b) })))).catch(() => {});
    // Wait for fonts/KaTeX layout before restoring.
    requestAnimationFrame(() => requestAnimationFrame(() => (measure(), restore())));

    const onScroll = () => {
      scrollTop = main.scrollTop;
      furthest = Math.max(furthest, scrollTop + viewH);
      if (userScrolled) latest = position();
      clearTimeout(saveTimer);
      saveTimer = setTimeout(save, 1200);
    };
    const markUser = () => (userScrolled = true);
    const ro = new ResizeObserver(() => measure());
    ro.observe(root);
    ro.observe(main);
    let scanTimer;
    const mo = new MutationObserver((muts) => {
      clearTimeout(scanTimer);
      scanTimer = setTimeout(muts.some((m) => m.type === 'childList') ? scan : measure, 150);
    });
    mo.observe(root, { childList: true, subtree: true, attributes: true, attributeFilter: ['data-qstatus'] });
    const onHide = () => save(true);

    main.addEventListener('scroll', onScroll, { passive: true });
    ['wheel', 'touchmove', 'keydown', 'pointerdown'].forEach((ev) => main.addEventListener(ev, markUser, { passive: true }));
    window.addEventListener('pagehide', onHide);
    window.addEventListener('keydown', onKey);
    return () => {
      save();
      clearTimeout(saveTimer);
      ro.disconnect();
      mo.disconnect();
      main.classList.remove('lesson-rail-on');
      main.removeEventListener('scroll', onScroll);
      ['wheel', 'touchmove', 'keydown', 'pointerdown'].forEach((ev) => main.removeEventListener(ev, markUser));
      window.removeEventListener('pagehide', onHide);
      window.removeEventListener('keydown', onKey);
    };
  });

  // Mount on <body>: the page-transition wrapper uses a transform, which would break position: fixed.
  function portal(node) {
    document.body.appendChild(node);
    return { destroy: () => node.remove() };
  }

  const qColor = (s) => (s === 'good' ? 'var(--brand)' : s === 'partial' ? 'var(--warn)' : s === 'bad' ? 'var(--bad)' : null);
</script>

<!-- Track (all lg screens) + index panel (always on 2xl, on hover below that) -->
<div
  use:portal
  class="group fixed bottom-6 right-2 top-6 z-20 hidden lg:block"
  role="navigation"
  aria-label="Lesson outline"
  onmouseenter={() => (hovering = true)}
  onmouseleave={() => (hovering = false)}
>
  <div class="absolute inset-y-0 right-0 flex w-5 justify-center">
    <div
      bind:this={trackEl}
      bind:clientHeight={trackH}
      class="relative h-full w-full cursor-pointer touch-none select-none"
      onpointerdown={down}
      onpointermove={move}
      onpointerup={up}
      onpointercancel={up}
      role="scrollbar"
      aria-valuenow={Math.round((scrollTop / Math.max(1, contentH - viewH)) * 100)}
      tabindex="-1"
    >
      <!-- rail, read fill -->
      <div class="absolute inset-y-0 left-1/2 w-[2px] -translate-x-1/2 rounded-full bg-white/[0.07]"></div>
      <div class="absolute left-1/2 top-0 w-[2px] -translate-x-1/2 rounded-full bg-[var(--brand)]/45 transition-[height] duration-300" style="height:{Math.min(trackH, furthest * scale)}px"></div>
      <!-- viewport thumb -->
      <div
        class="absolute left-0 right-0 rounded-md border transition-colors {dragging ? 'border-white/40 bg-white/[0.12]' : 'border-white/15 bg-white/[0.06] group-hover:border-white/25'}"
        style="top:{thumb.top}px;height:{thumb.h}px"
      ></div>
      <!-- markers -->
      {#each entries as e, i}
        {#if e.kind === 'q'}
          <span
            class="absolute left-1/2 h-[7px] w-[7px] -translate-x-1/2 -translate-y-1/2 rounded-full border"
            style="top:{e.top * scale}px;{qColor(e.status) ? `background:${qColor(e.status)};border-color:${qColor(e.status)}` : 'border-color:rgb(255 255 255 / .45);background:var(--bg)'}"
          ></span>
        {:else if e.kind !== 'top'}
          <span
            class="absolute left-1/2 h-[2px] -translate-x-1/2 rounded-full {i === active ? 'bg-white' : i < active ? 'bg-white/55' : 'bg-white/30'}"
            style="top:{e.top * scale}px;width:{e.level ? 6 : 12}px"
          ></span>
        {/if}
      {/each}
      <!-- furthest read -->
      {#if readPct > 3 && readPct < 99}
        <span class="absolute -left-2 -translate-y-1/2 text-[var(--brand)]" style="top:{Math.min(trackH, furthest * scale)}px" title="Furthest you've read">
          <CaretRight size={10} weight="fill" />
        </span>
      {/if}
      <!-- bookmarks -->
      {#each bookmarks as b (b.id)}
        <button
          class="absolute -right-1.5 -translate-y-1/2 text-[var(--warn)] transition-transform hover:scale-125"
          style="top:{b.top * scale}px"
          title="Bookmark: {b.label}"
          onpointerdown={(e) => e.stopPropagation()}
          onclick={() => goBookmark(b)}
        >
          <BookmarkSimple size={11} weight="fill" />
        </button>
      {/each}
    </div>
  </div>

  <!-- Index panel -->
  <div
    class="absolute right-7 top-14 w-[200px] transition-all duration-200
      {hovering || dragging ? 'pointer-events-auto translate-x-0 opacity-100' : 'pointer-events-none translate-x-1 opacity-0 2xl:pointer-events-auto 2xl:translate-x-0 2xl:opacity-100'}"
  >
    <div class="rounded-xl {hovering ? 'border border-[var(--border-strong)] bg-[var(--elevated)] shadow-2xl 2xl:border-transparent 2xl:bg-transparent 2xl:shadow-none' : ''} p-2">
      <div class="mb-2 flex items-center gap-1 px-2 text-[11px] text-[var(--faint)]">
        <span class="flex-1">On this page</span>
        <span class="tabular-nums">{Math.round(readPct)}% read</span>
        <button
          class="rounded p-0.5 hover:bg-white/[0.06] hover:text-white"
          onclick={resetRead}
          title="Reset reading progress to this point (scroll to the top first to reset to zero)"
          aria-label="Reset reading progress"
        ><ArrowCounterClockwise size={12} /></button>
        <button class="rounded p-0.5 hover:bg-white/[0.06] hover:text-white" onclick={toggleBookmark} title="Bookmark this spot (B)" aria-label="Bookmark this spot">
          <BookmarkSimple size={12} />
        </button>
      </div>
      <ol class="max-h-[calc(100dvh-180px)] space-y-px overflow-y-auto">
        {#each entries as e, i}
          <li>
            <button
              class="flex w-full items-center gap-2 rounded-md border-l-2 py-1 pr-2 text-left text-[12.5px] leading-snug transition-colors
                {e.level ? 'pl-5' : 'pl-2.5'}
                {i === active ? 'border-[var(--brand)] bg-white/[0.05] text-white' : i < active ? 'border-transparent text-[var(--muted)] hover:text-white' : 'border-transparent text-[var(--faint)] hover:text-[var(--muted)]'}"
              onclick={() => go(e)}
            >
              {#if e.kind === 'q'}
                <span class="h-1.5 w-1.5 shrink-0 rounded-full border" style={qColor(e.status) ? `background:${qColor(e.status)};border-color:${qColor(e.status)}` : 'border-color:currentColor'}></span>
              {/if}
              <span class="min-w-0 truncate">{e.label}</span>
            </button>
          </li>
        {/each}
      </ol>
      {#if bookmarks.length}
        <div class="mb-1 mt-3 px-2 text-[11px] text-[var(--faint)]">Bookmarks</div>
        <ol class="space-y-px">
          {#each bookmarks as b (b.id)}
            <li class="group/bm flex items-center rounded-md hover:bg-white/[0.04]">
              <button class="flex min-w-0 flex-1 items-center gap-2 py-1 pl-2.5 pr-1 text-left text-[12.5px] text-[var(--muted)] hover:text-white" onclick={() => goBookmark(b)}>
                <BookmarkSimple size={12} weight="fill" class="shrink-0 text-[var(--warn)]" />
                <span class="truncate">{b.label}</span>
              </button>
              <button class="mr-1 rounded p-0.5 text-[var(--faint)] opacity-0 hover:text-white group-hover/bm:opacity-100" onclick={() => removeBookmark(b)} aria-label="Remove bookmark"><X size={11} /></button>
            </li>
          {/each}
        </ol>
      {/if}
      <div class="mt-2 px-2 text-[10.5px] leading-relaxed text-[var(--faint)]"><kbd>[</kbd> <kbd>]</kbd> sections · <kbd>B</kbd> bookmark</div>
    </div>
  </div>
</div>

{#if restored}
  <div use:portal class="page-in fixed bottom-6 left-1/2 z-40 flex -translate-x-1/2 items-center gap-3 rounded-full border border-[var(--border-strong)] bg-[var(--elevated)] py-1.5 pl-4 pr-1.5 text-sm shadow-2xl lg:ml-[132px]">
    <BookmarkSimple size={14} weight="fill" class="text-[var(--brand)]" />
    <span class="max-w-[50vw] truncate">Picked up where you left off{restored.label ? ` · ${restored.label}` : ''}</span>
    <button class="btn btn-ghost btn-sm" onclick={() => (main.scrollTo({ top: 0, behavior: 'smooth' }), (restored = null))}><ArrowUp size={13} /> Top</button>
  </div>
{/if}
