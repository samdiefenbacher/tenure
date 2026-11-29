<script>
  import { Lightbulb, TriangleAlert, KeyRound, FlaskConical } from '@lucide/svelte';
  import Markdown from '../Markdown.svelte';
  let { block } = $props();
  const styles = {
    tip: { icon: Lightbulb, color: '#fcd34d', label: 'Tip' },
    warning: { icon: TriangleAlert, color: '#fb7185', label: 'Watch out' },
    key: { icon: KeyRound, color: 'var(--accent)', label: 'Key idea' },
    example: { icon: FlaskConical, color: '#5eead4', label: 'Example' },
  };
  const s = $derived(styles[block.variant] ?? styles.key);
</script>

<aside class="relative overflow-hidden rounded-2xl border border-[var(--border)] bg-white/[0.025] p-5 pl-6" style="--c:{s.color}">
  <div class="absolute inset-y-0 left-0 w-1 bg-[var(--c)] shadow-[0_0_20px_var(--c)]"></div>
  <div class="mb-2 flex items-center gap-2 text-sm font-semibold" style="color:var(--c)">
    <s.icon size={16} />
    {block.title || s.label}
  </div>
  <Markdown src={block.md} class="prose-sm" />
</aside>
