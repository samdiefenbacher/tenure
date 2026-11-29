<script>
  import { md } from '../lib/markdown.js';
  let { src = '', class: cls = '' } = $props();
</script>

<div class="prose {cls}">{@html md(src)}</div>
