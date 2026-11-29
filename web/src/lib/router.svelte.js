// Tiny history-API router.
export const route = $state({ path: location.pathname, name: '', params: {} });

const table = [
  ['/', 'dashboard'],
  ['/new', 'new'],
  ['/courses/:id', 'course'],
  ['/lessons/:id', 'lesson'],
  ['/chat', 'chat'],
  ['/chat/:id', 'chat'],
  ['/code', 'code'],
  ['/code/:id', 'code'],
  ['/math', 'math'],
  ['/math/:id', 'math'],
  ['/settings', 'settings'],
  ['/transcript', 'transcript'],
  ['/notes', 'notes'],
];

function match(path) {
  for (const [pattern, name] of table) {
    const pp = pattern.split('/');
    const sp = path.split('/');
    if (pp.length !== sp.length) continue;
    const params = {};
    let ok = true;
    for (let i = 0; i < pp.length; i++) {
      if (pp[i].startsWith(':')) params[pp[i].slice(1)] = decodeURIComponent(sp[i]);
      else if (pp[i] !== sp[i]) {
        ok = false;
        break;
      }
    }
    if (ok) return { name, params };
  }
  return { name: 'dashboard', params: {} };
}

function sync() {
  const m = match(location.pathname.replace(/\/+$/, '') || '/');
  route.path = location.pathname;
  route.name = m.name;
  route.params = m.params;
}

export function navigate(path, { replace = false } = {}) {
  if (path === location.pathname + location.search) return;
  if (replace) history.replaceState({}, '', path);
  else history.pushState({}, '', path);
  sync();
  document.querySelector('main')?.scrollTo({ top: 0 });
}

/** use:link on <a href> elements for client-side navigation */
export function link(node) {
  const onClick = (e) => {
    if (e.defaultPrevented || e.button !== 0 || e.metaKey || e.ctrlKey || e.shiftKey) return;
    const href = node.getAttribute('href');
    if (!href || href.startsWith('http')) return;
    e.preventDefault();
    navigate(href);
  };
  node.addEventListener('click', onClick);
  return { destroy: () => node.removeEventListener('click', onClick) };
}

window.addEventListener('popstate', sync);
sync();
