<script>
  // Mermaid diagram (graphs, trees, flowcharts, state machines). Mermaid is large, so it's loaded on first use.
  import Figure from './Figure.svelte';
  import { uid } from '../../lib/figures.js';

  let { block } = $props();
  const id = uid('mmd');
  let svg = $state('');
  let failed = $state(false);

  let ready;
  function mermaid() {
    ready ??= import('mermaid').then(({ default: m }) => {
      m.initialize({
        startOnLoad: false,
        securityLevel: 'strict',
        theme: 'base',
        fontFamily: 'Geist, ui-sans-serif, system-ui, sans-serif',
        themeVariables: {
          darkMode: true,
          background: 'transparent',
          primaryColor: '#2f2f2f',
          primaryBorderColor: '#8f8f8f',
          primaryTextColor: '#ececec',
          secondaryColor: '#263547',
          tertiaryColor: '#2a2a2a',
          lineColor: '#b4b4b4',
          textColor: '#ececec',
          mainBkg: '#2f2f2f',
          nodeBorder: '#8f8f8f',
          clusterBkg: 'rgba(255,255,255,0.03)',
          clusterBorder: 'rgba(255,255,255,0.15)',
          edgeLabelBackground: '#212121',
          fontSize: '15px',
        },
      });
      return m;
    });
    return ready;
  }

  $effect(() => {
    const src = block.mermaid;
    svg = '';
    failed = false;
    mermaid()
      .then((m) => m.render(id, src))
      // Mermaid sizes diagrams at 1:1, which reads small in a lesson column; scale up, capped to the column.
      .then((r) => (svg = r.svg.replace(/max-width:\s*([\d.]+)px/, (_, w) => `max-width: ${Math.min(+w * 1.6, 680)}px`)))
      .catch((e) => {
        console.warn('diagram failed to render', e);
        document.getElementById('d' + id)?.remove(); // mermaid leaves an error node behind
        failed = true;
      });
  });
</script>

{#if !failed}
  <Figure {block}>
    {#if svg}
      <div class="fig-diagram flex justify-center overflow-x-auto">{@html svg}</div>
    {:else}
      <div class="h-40 animate-pulse rounded-xl bg-white/[0.03]"></div>
    {/if}
  </Figure>
{/if}
