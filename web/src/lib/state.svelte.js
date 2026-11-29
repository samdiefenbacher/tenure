// Global reactive app state (Svelte 5 runes).
export const app = $state({
  authed: null, // null = unknown yet
  authEnabled: true,
  meta: { providers: {}, models: {}, languages: {} },
  courses: [],
  hue: 265, // accent hue; follows the open course
  provider: loadProvider(),
  sidebarOpen: false,
  tutor: { open: false, context: '', draft: '' }, // the contextual tutor drawer
  toasts: [],
});

function loadProvider() {
  try {
    return localStorage.getItem('lms.provider') || 'claude';
  } catch {
    return 'claude';
  }
}

export function setProvider(p) {
  app.provider = p;
  try {
    localStorage.setItem('lms.provider', p);
  } catch {}
}

let toastId = 0;
export function toast(message, kind = 'info') {
  const id = ++toastId;
  app.toasts.push({ id, message, kind });
  setTimeout(() => {
    const i = app.toasts.findIndex((t) => t.id === id);
    if (i >= 0) app.toasts.splice(i, 1);
  }, 5000);
}
