import { Marked } from 'marked';
import markedKatex from 'marked-katex-extension';
import hljs from 'highlight.js/lib/common';
import DOMPurify from 'dompurify';
import 'katex/dist/katex.min.css';

const marked = new Marked({ gfm: true, breaks: false });
marked.use(markedKatex({ throwOnError: false, nonStandard: true, output: 'htmlAndMathml' }));
marked.use({
  renderer: {
    code({ text, lang }) {
      const language = lang && hljs.getLanguage(lang) ? lang : null;
      const html = language ? hljs.highlight(text, { language }).value : hljs.highlightAuto(text).value;
      return `<pre class="code-block"><div class="code-lang">${language || 'code'}</div><code class="hljs">${html}</code></pre>`;
    },
  },
});

const cache = new Map();

export function md(src) {
  if (!src) return '';
  if (cache.has(src)) return cache.get(src);
  const html = DOMPurify.sanitize(marked.parse(String(src)), {
    USE_PROFILES: { html: true, mathMl: true, svg: true },
    ADD_ATTR: ['target'],
  });
  if (cache.size > 500) cache.clear();
  cache.set(src, html);
  return html;
}
