import { Moon, Sun } from '../../vendor/lucide.js';
import { icon } from './dom.js';
import { applyPrefs, effectiveTheme, setPrefs } from './prefs.js';

export const getTheme = () => effectiveTheme();
/** @param {'dark'|'light'} [t] */
export function applyTheme(t) {
  if (t) setPrefs({ theme: t });
  else applyPrefs();
}
/** Botão que alterna claro/escuro (S01 CA3). */
export function themeButton() {
  const b = document.createElement('button');
  b.className = 'btn-icon';
  b.type = 'button';
  b.dataset.testid = 'theme-toggle';
  const render = () => {
    const t = getTheme();
    b.replaceChildren(icon(t === 'dark' ? Sun : Moon));
    b.title = t === 'dark' ? 'Tema claro' : 'Tema escuro';
    b.setAttribute('aria-label', b.title);
  };
  b.onclick = () => applyTheme(getTheme() === 'dark' ? 'light' : 'dark');
  const onPrefs = () => (b.isConnected ? render() : window.removeEventListener('overtex:prefs', onPrefs));
  window.addEventListener('overtex:prefs', onPrefs);
  render();
  return b;
}
