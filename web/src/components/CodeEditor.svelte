<script>
  import { onMount } from 'svelte';
  import { EditorView, basicSetup } from 'codemirror';
  import { EditorState, Compartment } from '@codemirror/state';
  import { keymap } from '@codemirror/view';
  import { indentWithTab } from '@codemirror/commands';
  import { oneDark } from '@codemirror/theme-one-dark';
  import { python } from '@codemirror/lang-python';
  import { javascript } from '@codemirror/lang-javascript';
  import { cpp } from '@codemirror/lang-cpp';
  import { java } from '@codemirror/lang-java';
  import { go } from '@codemirror/lang-go';

  let { value = $bindable(''), language = 'python', onrun } = $props();
  let host;
  let view;
  const langConf = new Compartment();
  const langs = { python, javascript, cpp, java, go };

  const theme = EditorView.theme({
    '&': { backgroundColor: 'transparent', fontSize: '13.5px', minHeight: '320px' },
    '.cm-scroller': { fontFamily: 'var(--font-mono)', lineHeight: '1.65' },
    '.cm-gutters': { backgroundColor: 'transparent', borderRight: '1px solid rgb(255 255 255 / .06)', color: '#4b4a63' },
    '.cm-activeLine': { backgroundColor: 'rgb(255 255 255 / .035)' },
    '.cm-activeLineGutter': { backgroundColor: 'transparent', color: '#a09fc0' },
    '&.cm-focused': { outline: 'none' },
    '.cm-content': { padding: '12px 0' },
    '.cm-cursor': { borderLeftColor: 'var(--accent)' },
  });

  onMount(() => {
    view = new EditorView({
      parent: host,
      state: EditorState.create({
        doc: value,
        extensions: [
          basicSetup,
          keymap.of([indentWithTab, { key: 'Mod-Enter', run: () => (onrun?.(), true) }]),
          oneDark,
          theme,
          langConf.of((langs[language] ?? python)()),
          EditorView.updateListener.of((u) => {
            if (u.docChanged) value = u.state.doc.toString();
          }),
        ],
      }),
    });
    return () => view.destroy();
  });

  // External value changes (language switch, reset) replace the document.
  $effect(() => {
    const v = value;
    if (view && v !== view.state.doc.toString()) {
      view.dispatch({ changes: { from: 0, to: view.state.doc.length, insert: v } });
    }
  });

  $effect(() => {
    const l = language;
    view?.dispatch({ effects: langConf.reconfigure((langs[l] ?? python)()) });
  });
</script>

<div bind:this={host} class="overflow-hidden rounded-xl border border-[var(--border)] bg-[#0b0a12]/80"></div>
