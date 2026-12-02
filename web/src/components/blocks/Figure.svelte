<script>
  // Frame shared by figure blocks: title above, caption (Markdown + math) below.
  import Markdown from '../Markdown.svelte';
  let { block, children, legend } = $props();
</script>

<figure class="glass p-5 sm:p-6">
  {#if block.title}<div class="mb-3 text-[15px] font-medium text-[var(--text)]">{block.title}</div>{/if}
  {#if legend}{@render legend()}{/if}
  <div class="relative">{@render children()}</div>
  {#if block.caption}<figcaption class="mt-3"><Markdown src={block.caption} class="prose-sm text-[var(--muted)]" /></figcaption>{/if}
</figure>
